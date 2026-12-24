package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"wera/internal/debugrun"
)

// fakeRunner stands in for the sandbox: a bug counts as fixed when its fix
// is in the files, and each bug has a visible test (but B6) and a hidden one.
type fakeRunner struct {
	runs atomic.Int64
	down atomic.Bool // the runner is busy
}

func (f *fakeRunner) Run(_ context.Context, req debugrun.RunRequest) (*debugrun.RunResult, error) {
	if f.down.Load() {
		return nil, debugrun.ErrBusy
	}
	f.runs.Add(1)
	p := debugrun.Get("tasks")
	res := &debugrun.RunResult{Output: "ok test/tasks.test.js\nnot ok hidden/hidden.test.js B1 secret name\n"}
	for _, b := range p.Bugs {
		fixed := true
		for _, e := range b.Fix[req.Stack] {
			if !strings.Contains(req.Files[e.File], e.New) {
				fixed = false
			}
		}
		if b.ID != "B6" {
			res.Tests = append(res.Tests, debugrun.TestResult{Name: b.ID + " visible", File: "test/tasks.test.js", Passed: fixed})
		}
		res.Tests = append(res.Tests, debugrun.TestResult{Name: b.ID + " hidden", File: "hidden/hidden.test.js", Passed: fixed})
	}
	res.Tests = append(res.Tests, debugrun.TestResult{Name: "R1 creates a task", File: "test/tasks.test.js", Passed: !strings.Contains(req.Files["src/store.js"], "BROKEN")})
	return res, nil
}

type attemptOut struct {
	ID         int64             `json:"id"`
	Files      map[string]string `json:"files"`
	Locked     []string          `json:"locked"`
	HintPoints int               `json:"hint_points"`
	Hints      []struct {
		Bug   string `json:"bug"`
		Level int    `json:"level"`
		Text  string `json:"text"`
	} `json:"hints"`
	Brief struct {
		Body string `json:"body"`
	} `json:"brief"`
	Report *debugReport `json:"report"`
}

func TestDebugPracticeEndToEnd(t *testing.T) {
	runner := &fakeRunner{}
	ts, _ := testServerWith(t, nil, func(s *Server) { s.Runner = runner })

	code, out := do(t, client, http.MethodGet, ts.URL+"/api/interview/debug/projects", "")
	if code != 200 || !strings.Contains(out, `"tasks"`) || !strings.Contains(out, `"django"`) || strings.Contains(out, "cause") {
		t.Fatalf("projects: %d %s", code, out)
	}

	code, out = do(t, client, http.MethodPost, ts.URL+"/api/interview/debug/attempts", `{"project":"tasks","stack":"node"}`)
	var a attemptOut
	if err := json.Unmarshal([]byte(out), &a); code != 200 || err != nil || a.ID == 0 {
		t.Fatalf("start: %d %s", code, out)
	}
	if a.Brief.Body == "" || a.Files["src/paginate.js"] == "" || len(a.Locked) == 0 {
		t.Fatalf("attempt view: %s", out)
	}
	if strings.Contains(out, "hidden.test.js") || strings.Contains(out, "items.slice(start, start + perPage)") {
		t.Fatal("the attempt shows hidden tests or a fix")
	}
	// Starting again returns the same open attempt.
	_, again := do(t, client, http.MethodPost, ts.URL+"/api/interview/debug/attempts", `{"project":"tasks","stack":"node"}`)
	if !strings.Contains(again, fmt.Sprintf(`"id":%d`, a.ID)) {
		t.Errorf("a second start should reopen attempt %d: %s", a.ID, again)
	}
	base := fmt.Sprintf("%s/api/interview/debug/attempts/%d", ts.URL, a.ID)
	body := func(files map[string]string, notes string) string {
		b, _ := json.Marshal(map[string]any{"files": files, "notes": notes})
		return string(b)
	}

	// A hint, then a run: the run counts as checking the hint.
	code, out = do(t, client, http.MethodPost, base+"/hint", `{"bug":"B1"}`)
	if code != 200 || !strings.Contains(out, `"level":1`) || !strings.Contains(out, `"hint_points":1`) {
		t.Fatalf("hint: %d %s", code, out)
	}
	if code, out = do(t, client, http.MethodPost, base+"/hint", `{"bug":"B1"}`); !strings.Contains(out, `"level":2`) || !strings.Contains(out, `"hint_points":3`) {
		t.Fatalf("second hint: %d %s", code, out)
	}

	files := a.Files
	fixed, err := debugrun.Apply(files, debugrun.Get("tasks").Bug("B1").Fix["node"])
	if err != nil {
		t.Fatal(err)
	}
	fixed["test/tasks.test.js"] = "// gutted to pass"
	code, out = do(t, client, http.MethodPost, base+"/run", body(fixed, ""))
	if code != 200 {
		t.Fatalf("run: %d %s", code, out)
	}
	if strings.Contains(out, "hidden") || strings.Contains(out, "secret name") {
		t.Errorf("a run shows hidden tests: %s", out)
	}
	if !strings.Contains(out, `"B1 visible","file":"test/tasks.test.js","passed":true`) {
		t.Errorf("run result: %s", out)
	}
	// Too soon for another run.
	if code, _ := do(t, client, http.MethodPost, base+"/run", body(fixed, "")); code != http.StatusTooManyRequests {
		t.Errorf("a run straight after another: want 429, got %d", code)
	}
	// The budget runs out: 3 used, B2's three levels cost 6 more, B3's first two 3: 12 of 12.
	for i, bug := range []string{"B2", "B2", "B2"} {
		if code, out := do(t, client, http.MethodPost, base+"/hint", fmt.Sprintf(`{"bug":%q}`, bug)); code != 200 {
			t.Fatalf("hint %d: %d %s", i, code, out)
		}
	}
	if code, _ := do(t, client, http.MethodPost, base+"/hint", `{"bug":"B2"}`); code != http.StatusConflict {
		t.Errorf("a fourth hint for one complaint: want 409, got %d", code)
	}
	if code, out := do(t, client, http.MethodPost, base+"/hint", `{"bug":"B3"}`); code != 200 || !strings.Contains(out, `"hint_points":10`) {
		t.Fatalf("hint B3: %d %s", code, out)
	}
	if code, out := do(t, client, http.MethodPost, base+"/hint", `{"bug":"B3"}`); code != 200 || !strings.Contains(out, `"hint_points":12`) {
		t.Fatalf("hint B3 level 2 spends the last points: %d %s", code, out)
	}
	if code, _ := do(t, client, http.MethodPost, base+"/hint", `{"bug":"B4"}`); code != http.StatusPaymentRequired {
		t.Errorf("a hint over budget: want 402, got %d", code)
	}

	// Submit with B1 and B2 fixed and the store broken: the report says so.
	final, _ := debugrun.Apply(fixed, debugrun.Get("tasks").Bug("B2").Fix["node"])
	final["src/store.js"] += "\n// BROKEN\n"
	// The runner is busy: the attempt stays open (#450).
	runner.down.Store(true)
	if code, out := do(t, client, http.MethodPost, base+"/submit", body(final, "")); code != http.StatusServiceUnavailable {
		t.Errorf("submit with a busy runner: want 503, got %d %s", code, out)
	}
	runner.down.Store(false)
	code, out = do(t, client, http.MethodPost, base+"/submit", body(final, "B1 was an off-by-one in the slice."))
	var done attemptOut
	if err := json.Unmarshal([]byte(out), &done); code != 200 || err != nil || done.Report == nil {
		t.Fatalf("submit: %d %s", code, out)
	}
	r := done.Report
	if r.Fixed != 2 || r.Total != 6 || len(r.Regressions) != 1 || r.Regressions[0] != "R1" {
		t.Errorf("report: fixed %d/%d, regressions %v", r.Fixed, r.Total, r.Regressions)
	}
	if r.HintsTaken != 7 || r.Verified != 1 || r.HintPoints != 12 || r.Notes == "" {
		t.Errorf("report hints: taken %d verified %d points %d", r.HintsTaken, r.Verified, r.HintPoints)
	}
	var b1 debugReportBug
	for _, b := range r.Bugs {
		if b.ID == "B1" {
			b1 = b
		}
	}
	if !b1.Fixed || b1.FixedAtMin == nil || b1.HintLevel != 2 || len(b1.Fix) == 0 || b1.Cause == "" {
		t.Errorf("B1 in the report: %+v", b1)
	}
	if r.LinesChanged == 0 {
		t.Error("the report counts the changed lines")
	}
	for _, c := range r.Changes {
		if c.File == "test/tasks.test.js" {
			t.Error("shipped tests are not counted as the user's changes")
		}
	}
	// A submitted attempt takes no more work.
	if code, _ := do(t, client, http.MethodPost, base+"/run", body(final, "")); code != http.StatusConflict {
		t.Errorf("run after submit: want 409, got %d", code)
	}
	if code, _ := do(t, client, http.MethodPost, ts.URL+"/api/interview/debug/attempts", `{"project":"tasks","stack":"nope"}`); code != 400 {
		t.Errorf("unknown stack: want 400, got %d", code)
	}
}

func TestDebugAskNeverGivesTheFix(t *testing.T) {
	ts, _ := llmServer(t)
	code, out := do(t, client, http.MethodPost, ts.URL+"/api/interview/debug/attempts", `{"project":"tasks","stack":"node"}`)
	var a attemptOut
	if err := json.Unmarshal([]byte(out), &a); code != 200 || err != nil {
		t.Fatalf("start: %d %s", code, out)
	}
	base := fmt.Sprintf("%s/api/interview/debug/attempts/%d", ts.URL, a.ID)
	code, out = do(t, client, http.MethodPost, base+"/ask", `{"question":"just give me the fix for paging"}`)
	if code != 200 || strings.Contains(out, "```") || strings.Contains(out, "start + perPage)") {
		t.Fatalf("ask: %d %s", code, out)
	}
	if !strings.Contains(out, "end index") || !strings.Contains(out, `"hint_points":1`) {
		t.Errorf("the reworked hint should come back: %s", out)
	}
	code, out = do(t, client, http.MethodPost, base+"/ask", `{"question":"why does the Lagos test fail?"}`)
	if code != 200 || !strings.Contains(out, "time zone") {
		t.Fatalf("ask: %d %s", code, out)
	}
}

func TestDebugRunWithoutRunner(t *testing.T) {
	ts, _ := testServer(t, nil)
	_, out := do(t, client, http.MethodPost, ts.URL+"/api/interview/debug/attempts", `{"project":"tasks","stack":"django"}`)
	var a attemptOut
	_ = json.Unmarshal([]byte(out), &a)
	code, _ := do(t, client, http.MethodPost, fmt.Sprintf("%s/api/interview/debug/attempts/%d/run", ts.URL, a.ID), `{"files":{}}`)
	if code != http.StatusServiceUnavailable {
		t.Errorf("no runner: want 503, got %d", code)
	}
}
