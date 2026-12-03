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
	"strings"
	"time"
)

// Assemble builds the tree that runs from the user's files: their code and
// any tests they added, the shipped test files as shipped, and the hidden
// tests. It returns the tree and the test paths to run.
func (p *Project) Assemble(stack string, user map[string]string) (map[string]string, []string, error) {
	starter, err := p.Starter(stack)
	if err != nil {
		return nil, nil, err
	}
	hidden, err := p.Hidden(stack)
	if err != nil {
		return nil, nil, err
	}
	st := p.Stacks[stack]
	files := map[string]string{}
	for name, body := range user {
		if CheckPath(name) != nil || strings.HasPrefix(name, st.HiddenDir+"/") {
			continue
		}
		files[name] = body
	}
	for name, body := range starter {
		if p.Locked(stack, name, starter) {
			files[name] = body
		}
	}
	for name, body := range hidden {
		files[name] = body
	}
	var globs []string
	switch stack {
	case "node":
		for _, d := range st.TestDirs {
			globs = append(globs, d+"/**/*.test.js")
		}
		globs = append(globs, st.HiddenDir+"/**/*.test.js")
	default:
		globs = append(globs, st.TestDirs...)
	}
	return files, globs, CheckTree(files)
}

// IsHidden reports whether a test result came from the hidden tests.
func (p *Project) IsHidden(stack string, t TestResult) bool {
	dir := p.Stacks[stack].HiddenDir + "/"
	return strings.HasPrefix(t.File, dir) || strings.Contains(t.File, "/"+dir)
}

// Client calls the runner over its Unix socket.
type Client struct {
	http *http.Client
}

// NewClient talks to the runner listening on socket.
func NewClient(socket string) *Client {
	return &Client{http: &http.Client{
		Timeout: 2 * time.Minute,
		Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", socket)
		}},
	}}
}

// Run sends one run and waits for its result.
func (c *Client) Run(ctx context.Context, req RunRequest) (*RunResult, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://runner/run", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	r.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(r)
	if err != nil {
		return nil, fmt.Errorf("the test runner is not reachable: %w", err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(b, &e)
		if res.StatusCode == http.StatusServiceUnavailable {
			return nil, ErrBusy
		}
		if e.Error == "" {
			e.Error = res.Status
		}
		return nil, errors.New(e.Error)
	}
	var out RunResult
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
