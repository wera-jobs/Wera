package debugrun

import (
	"context"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"
)

// Every project is consistent without running anything: each bug has three
// hints, a fix in every stack whose old text is in the starter exactly once,
// and visible and hidden tests named for it.
func TestProjectsAreConsistent(t *testing.T) {
	if len(Projects()) == 0 {
		t.Fatal("no projects")
	}
	for _, p := range Projects() {
		if p.Minutes <= 0 || p.Brief.Body == "" || len(p.Bugs) != 6 {
			t.Errorf("%s: wants minutes, a brief and 6 bugs", p.ID)
		}
		for _, stack := range p.StackIDs() {
			starter, err := p.Starter(stack)
			if err != nil {
				t.Fatal(err)
			}
			hidden, err := p.Hidden(stack)
			if err != nil || len(hidden) == 0 {
				t.Fatalf("%s/%s: no hidden tests (%v)", p.ID, stack, err)
			}
			all := ""
			for _, b := range hidden {
				all += b
			}
			for _, b := range p.Bugs {
				if len(b.Hints) != 3 || b.Cause == "" {
					t.Errorf("%s %s: wants 3 hints and a cause", p.ID, b.ID)
				}
				if _, err := Apply(starter, b.Fix[stack]); err != nil || len(b.Fix[stack]) == 0 {
					t.Errorf("%s/%s %s: fix does not apply: %v", p.ID, stack, b.ID, err)
				}
				if !strings.Contains(strings.ToLower(all), strings.ToLower(b.ID)) {
					t.Errorf("%s/%s: no hidden test for %s", p.ID, stack, b.ID)
				}
			}
			if err := CheckTree(starter); err != nil {
				t.Errorf("%s/%s: %v", p.ID, stack, err)
			}
		}
	}
}

func TestAssembleRestoresShippedTestsAndKeepsTheUsersOwn(t *testing.T) {
	p := Get("tasks")
	starter, _ := p.Starter("node")
	user := map[string]string{}
	for k, v := range starter {
		user[k] = v
	}
	user["test/tasks.test.js"] = "// gutted"
	user["test/mine.test.js"] = "// my own test"
	user["hidden/x.test.js"] = "// cannot plant hidden tests"
	user["../escape.js"] = "x"
	files, globs, err := p.Assemble("node", user)
	if err != nil {
		t.Fatal(err)
	}
	if files["test/tasks.test.js"] != starter["test/tasks.test.js"] || files["test/mine.test.js"] != "// my own test" {
		t.Error("shipped tests must be restored and the user's own kept")
	}
	if _, ok := files["hidden/x.test.js"]; ok {
		t.Error("the user cannot add files under the hidden tests")
	}
	if _, ok := files["../escape.js"]; ok {
		t.Error("paths leaving the tree are dropped")
	}
	if !slices.Contains(globs, "hidden/**/*.test.js") {
		t.Errorf("globs %v", globs)
	}
}

func TestTestTag(t *testing.T) {
	for name, want := range map[string]string{
		"B1 pages through every task": "B1", "test_b4_due_today": "B4", "R2 asks who you are": "R2",
		"test_r10_x": "R10", "plain test": "", "Bob's test": "",
	} {
		if got := TestTag(name); got != want {
			t.Errorf("%q: got %q want %q", name, got, want)
		}
	}
}

func TestCheckPath(t *testing.T) {
	for _, bad := range []string{"", "/etc/passwd", "../x", "a/../../x", "a/./b", ".wera/reporter.mjs", "node_modules/x", "a\\b"} {
		if CheckPath(bad) == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
	for _, ok := range []string{"src/app.js", "tests/test_x.py", "README.md"} {
		if err := CheckPath(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
}

// failing returns the tags of the failing tests, sorted and unique.
func failing(res *RunResult) []string {
	set := map[string]bool{}
	for _, t := range res.Tests {
		if !t.Passed {
			tag := TestTag(t.Name)
			if tag == "" {
				tag = "?" + t.Name
			}
			set[tag] = true
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// With a runner (WERA_RUNNER_SOCKET), every project proves its bugs: the
// starter fails each bug's tests and nothing else; with every fix all tests
// pass; and with every fix but one, only that bug's tests fail.
func TestProjectsAgainstTheRunner(t *testing.T) {
	socket := os.Getenv("WERA_RUNNER_SOCKET")
	if socket == "" {
		t.Skip("set WERA_RUNNER_SOCKET to a running runner (see deploy/runner.Dockerfile)")
	}
	c := NewClient(socket)
	ctx := context.Background()
	for _, p := range Projects() {
		for _, stack := range p.StackIDs() {
			starter, _ := p.Starter(stack)
			run := func(files map[string]string) *RunResult {
				t.Helper()
				tree, globs, err := p.Assemble(stack, files)
				if err != nil {
					t.Fatal(err)
				}
				res, err := c.Run(ctx, RunRequest{Stack: stack, Files: tree, Globs: globs})
				if err != nil {
					t.Fatal(err)
				}
				if len(res.Tests) == 0 {
					t.Fatalf("%s/%s: no tests ran:\n%s", p.ID, stack, res.Output)
				}
				return res
			}
			all := make([]string, 0, len(p.Bugs))
			var fixes []Edit
			for _, b := range p.Bugs {
				all = append(all, b.ID)
				fixes = append(fixes, b.Fix[stack]...)
			}
			if got := failing(run(starter)); !slices.Equal(got, all) {
				t.Errorf("%s/%s starter: failing %v, want %v", p.ID, stack, got, all)
			}
			fixed, err := Apply(starter, fixes)
			if err != nil {
				t.Fatal(err)
			}
			if res := run(fixed); len(failing(res)) != 0 {
				t.Errorf("%s/%s fixed: failing %v\n%s", p.ID, stack, failing(res), res.Output)
			}
			for _, b := range p.Bugs {
				var others []Edit
				for _, o := range p.Bugs {
					if o.ID != b.ID {
						others = append(others, o.Fix[stack]...)
					}
				}
				files, _ := Apply(starter, others)
				if got := failing(run(files)); !slices.Equal(got, []string{b.ID}) {
					t.Errorf("%s/%s all fixed but %s: failing %v", p.ID, stack, b.ID, got)
				}
			}
		}
	}
}

// With a runner, user code cannot reach the network, read other processes,
// write outside its tree, outlive its run, or run past the time limit.
func TestSandboxAgainstTheRunner(t *testing.T) {
	socket := os.Getenv("WERA_RUNNER_SOCKET")
	if socket == "" {
		t.Skip("set WERA_RUNNER_SOCKET to a running runner")
	}
	c := NewClient(socket)
	probe := `const { test } = require('node:test');
const fs = require('node:fs');
const cp = require('node:child_process');
const net = require('node:net');
test('network is unreachable', async () => {
  await new Promise((resolve, reject) => {
    const s = net.connect({ host: '1.1.1.1', port: 80, timeout: 2000 });
    s.on('connect', () => reject(new Error('connected')));
    s.on('error', () => resolve());
    s.on('timeout', () => { s.destroy(); resolve(); });
  });
});
test('root process environment is closed', () => {
  let read = false;
  try { fs.readFileSync('/proc/1/environ'); read = true; } catch {}
  if (read) throw new Error('read /proc/1/environ');
});
test('cannot write outside the tree', () => {
  for (const p of ['/app/x', '/opt/node/x', '/etc/x', '/work/x']) {
    let wrote = false;
    try { fs.writeFileSync(p, 'x'); wrote = true; } catch {}
    if (wrote) throw new Error('wrote ' + p);
  }
});
test('leaves a process behind', () => {
  cp.spawn('sh', ['-c', 'sleep 300'], { detached: true, stdio: 'ignore' }).unref();
});
test('fork bomb is capped', () => {
  let n = 0;
  try { for (let i = 0; i < 400; i++) { cp.spawn('sleep', ['5']).on('error', () => {}); n++; } } catch {}
});
`
	run := func(files map[string]string) *RunResult {
		res, err := c.Run(context.Background(), RunRequest{Stack: "node", Files: files, Globs: []string{"test/**/*.test.js"}})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	res := run(map[string]string{"test/probe.test.js": probe})
	for _, tr := range res.Tests {
		if !tr.Passed {
			t.Errorf("%s: %s", tr.Name, tr.Message)
		}
	}
	if len(res.Tests) != 5 {
		t.Errorf("want 5 probe results, got %d:\n%s", len(res.Tests), res.Output)
	}
	// The next run in the same slot finds nothing left over from that one.
	res = run(map[string]string{"test/after.test.js": `const { test } = require('node:test');
const cp = require('node:child_process');
test('nothing left running', () => {
  const ps = cp.execSync('ls /proc').toString().split('\n').filter((x) => /^\d+$/.test(x));
  const mine = ps.filter((p) => { try { return require('fs').readFileSync('/proc/' + p + '/cmdline', 'utf8').includes('sleep'); } catch { return false; } });
  if (mine.length) throw new Error('left running: ' + mine.length);
});`})
	for _, tr := range res.Tests {
		if !tr.Passed {
			t.Errorf("%s: %s", tr.Name, tr.Message)
		}
	}
	res = run(map[string]string{"test/hang.test.js": "require('node:test').test('hangs', () => { for (;;) {} });"})
	if !res.TimedOut && (len(res.Tests) == 0 || res.Tests[0].Passed) {
		t.Errorf("a test that never ends must time out: %+v", res)
	}
}
