package debugrun

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// RunRequest is one test run: every file of the tree, hidden tests included.
type RunRequest struct {
	Stack string            `json:"stack"`
	Files map[string]string `json:"files"`
	// Globs are the test files to run (relative to the tree).
	Globs []string `json:"globs"`
}

// TestResult is one test's outcome.
type TestResult struct {
	Name    string `json:"name"`
	File    string `json:"file"`
	Passed  bool   `json:"passed"`
	Message string `json:"message,omitempty"`
}

// RunResult is what a run produced.
type RunResult struct {
	Tests []TestResult `json:"tests"`
	// Output is what the program printed (cut to the last 16 KB).
	Output   string `json:"output"`
	TimedOut bool   `json:"timed_out"`
	MS       int64  `json:"ms"`
}

// Limits on what one run may send and use.
const (
	maxFiles     = 300
	maxTreeBytes = 2 << 20
	maxOutput    = 16 << 10
	runTimeout   = 30 * time.Second
)

// CheckPath refuses a file path that could leave the tree or overwrite the
// runner's own files.
func CheckPath(p string) error {
	if p == "" || len(p) > 200 || strings.ContainsAny(p, "\\\x00") || path.IsAbs(p) || path.Clean(p) != p {
		return fmt.Errorf("bad file path %q", p)
	}
	for _, part := range strings.Split(p, "/") {
		if part == ".." || part == "." || part == ".wera" || part == "node_modules" || part == "__pycache__" {
			return fmt.Errorf("bad file path %q", p)
		}
	}
	return nil
}

// CheckTree checks a tree's paths and size.
func CheckTree(files map[string]string) error {
	if len(files) > maxFiles {
		return fmt.Errorf("at most %d files", maxFiles)
	}
	total := 0
	for p, body := range files {
		if err := CheckPath(p); err != nil {
			return err
		}
		total += len(body)
	}
	if total > maxTreeBytes {
		return errors.New("the files are too large")
	}
	return nil
}

// Runner executes test runs in this container, a few at a time, each as its
// own unprivileged user in its own directory.
type Runner struct {
	// WorkDir holds the run directories (a tmpfs in the container).
	WorkDir string
	// Self is this program, started as "runner-exec" to set limits before the tests start.
	Self string
	// NodeModules is the shared, read-only node_modules for Node runs.
	NodeModules string
	// Python is the interpreter with Django and pytest installed.
	Python string
	slots  chan int
}

// NewRunner makes a runner with n slots (concurrent runs).
func NewRunner(n int) *Runner {
	r := &Runner{WorkDir: "/work", NodeModules: "/opt/node/node_modules", Python: "/opt/py/bin/python", slots: make(chan int, n)}
	for i := 1; i <= n; i++ {
		r.slots <- i
	}
	r.Self, _ = os.Executable()
	return r
}

// ErrBusy means every slot stayed taken for the whole wait.
var ErrBusy = errors.New("the test runner is busy; try again in a moment")

func (r *Runner) command(stack, dir string, globs []string) ([]string, []string, error) {
	env := []string{"PATH=/usr/local/bin:/usr/bin:/bin", "HOME=" + dir, "TZ=UTC", "LANG=C.UTF-8",
		"WERA_RESULT=" + filepath.Join(dir, ".wera", "result.json")}
	switch stack {
	case "node":
		args := make([]string, 0, 5+len(globs))
		args = append(args, "node", "--test", "--test-reporter=./.wera/reporter.mjs", "--test-concurrency=1", "--test-timeout=10000")
		return append(args, globs...), env, nil
	case "django":
		env = append(env, "PYTHONPATH="+filepath.Join(dir, ".wera")+":"+dir, "PYTHONDONTWRITEBYTECODE=1")
		args := make([]string, 0, 11+len(globs))
		args = append(args, r.Python, "-m", "pytest", "-p", "no:cacheprovider", "-p", "wera_pytest", "-q", "--no-header", "--rootdir", dir)
		return append(args, globs...), env, nil
	}
	return nil, nil, fmt.Errorf("no stack %q", stack)
}

// Run runs one tree's tests.
func (r *Runner) Run(ctx context.Context, req RunRequest) (*RunResult, error) {
	if err := CheckTree(req.Files); err != nil {
		return nil, err
	}
	for _, g := range req.Globs {
		if strings.HasPrefix(g, "-") || strings.Contains(g, "..") || path.IsAbs(g) {
			return nil, fmt.Errorf("bad test path %q", g)
		}
	}
	var slot int
	wait, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	select {
	case slot = <-r.slots:
	case <-wait.Done():
		return nil, ErrBusy
	}
	defer func() { r.slots <- slot }()
	uid := 20000 + slot
	defer killUID(uid)

	dir, err := os.MkdirTemp(r.WorkDir, "run-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	if err := r.writeTree(dir, req, uid); err != nil {
		return nil, err
	}
	args, env, err := r.command(req.Stack, dir, req.Globs)
	if err != nil {
		return nil, err
	}

	start := time.Now()
	var out tailBuffer
	// The command is fixed per stack; only the checked test globs vary.
	cmd := exec.Command(r.Self, append([]string{"runner-exec", "--"}, args...)...) //nolint:gosec,noctx // see command(); the whole process group is killed below, not just this process
	cmd.Dir, cmd.Env, cmd.Stdout, cmd.Stderr = dir, env, &out, &out
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Credential: &syscall.Credential{Uid: uint32(uid), Gid: uint32(uid)}}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	res := &RunResult{}
	select {
	case <-done:
	case <-time.After(runTimeout):
		res.TimedOut = true
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-done
	case <-ctx.Done():
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-done
		return nil, ctx.Err()
	}
	res.MS = time.Since(start).Milliseconds()
	res.Output = out.String()
	if b, err := readLimited(filepath.Join(dir, ".wera", "result.json"), 1<<20); err == nil {
		var parsed struct {
			Tests []TestResult `json:"tests"`
		}
		if json.Unmarshal(b, &parsed) == nil {
			res.Tests = parsed.Tests
		}
	}
	for i := range res.Tests {
		res.Tests[i].File = strings.TrimPrefix(strings.TrimPrefix(res.Tests[i].File, "file://"), dir+"/")
	}
	if res.Tests == nil {
		res.Tests = []TestResult{}
	}
	return res, nil
}

func (r *Runner) writeTree(dir string, req RunRequest, uid int) error {
	write := func(rel string, body []byte, mode os.FileMode) error {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			return err
		}
		return os.WriteFile(p, body, mode)
	}
	for rel, body := range req.Files {
		if err := write(rel, []byte(body), 0o644); err != nil {
			return err
		}
	}
	harness := map[string]string{"node": "reporter.mjs", "django": "wera_pytest.py"}[req.Stack]
	if harness == "" {
		return fmt.Errorf("no stack %q", req.Stack)
	}
	b, err := Harness(harness)
	if err != nil {
		return err
	}
	if err := write(path.Join(".wera", harness), b, 0o644); err != nil {
		return err
	}
	if req.Stack == "node" && r.NodeModules != "" {
		if err := os.Symlink(r.NodeModules, filepath.Join(dir, "node_modules")); err != nil {
			return err
		}
	}
	// The tests run as the slot's user: the tree is theirs, nothing else is.
	return filepath.Walk(dir, func(p string, _ os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		// No user code has run yet, so nothing in the tree can be swapped for a symlink.
		return os.Lchown(p, uid, uid) //nolint:gosec // see above
	})
}

// killUID ends every process the slot's user left behind.
func killUID(uid int) {
	entries, _ := os.ReadDir("/proc")
	want := strconv.Itoa(uid)
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		b, err := os.ReadFile(filepath.Join("/proc", e.Name(), "status"))
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(b), "\n") {
			if f := strings.Fields(line); len(f) > 1 && f[0] == "Uid:" && f[1] == want {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
	}
}

func readLimited(p string, n int64) ([]byte, error) {
	f, err := os.Open(p) //nolint:gosec // the run's own result file
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, n))
}

// tailBuffer keeps the last maxOutput bytes written to it.
type tailBuffer struct{ b []byte }

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.b = append(t.b, p...)
	if len(t.b) > maxOutput {
		t.b = t.b[len(t.b)-maxOutput:]
	}
	return len(p), nil
}

func (t *tailBuffer) String() string { return string(bytes.ToValidUTF8(t.b, nil)) }

// ExecWithLimits is the "runner-exec" step: it sets resource limits on
// itself, then becomes the test command.
func ExecWithLimits(args []string) error {
	if len(args) == 0 {
		return errors.New("runner-exec: no command")
	}
	limits := []struct {
		res uint64
		n   int
	}{
		{syscall.RLIMIT_NOFILE, 512},
		{syscall.RLIMIT_FSIZE, 32 << 20},
		{syscall.RLIMIT_CPU, 60},
		{syscall.RLIMIT_CORE, 0},
		{rlimitNproc, 128},
	}
	for _, l := range limits {
		lim := syscall.Rlimit{Cur: uint64(l.n), Max: uint64(l.n)}
		if err := syscall.Setrlimit(int(l.res), &lim); err != nil {
			return fmt.Errorf("runner-exec: limit %d: %w", l.res, err)
		}
	}
	bin, err := exec.LookPath(args[0])
	if err != nil {
		return err
	}
	return syscall.Exec(bin, args, os.Environ()) //nolint:gosec // the runner's fixed test command
}

// rlimitNproc is RLIMIT_NPROC on Linux (the syscall package does not name it).
const rlimitNproc = 6

// Serve answers runs on a Unix socket only the API's user can open.
func (r *Runner) Serve(ctx context.Context, socket string, clientUID int) error {
	_ = os.Remove(socket)
	ln, err := (&net.ListenConfig{}).Listen(ctx, "unix", socket)
	if err != nil {
		return err
	}
	if err := os.Chown(socket, clientUID, clientUID); err != nil {
		return err
	}
	if err := os.Chmod(socket, 0o600); err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	mux.HandleFunc("POST /run", func(w http.ResponseWriter, req *http.Request) {
		var in RunRequest
		if err := json.NewDecoder(io.LimitReader(req.Body, 3<<20)).Decode(&in); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		res, err := r.Run(req.Context(), in)
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			code := http.StatusBadRequest
			if errors.Is(err, ErrBusy) {
				code = http.StatusServiceUnavailable
			}
			w.WriteHeader(code)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(res)
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	err = srv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
