package debugrun

import "testing"

func TestLinesChanged(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{
		{"a\nb\nc", "a\nb\nc", 0},
		{"a\nb\nc", "a\nB\nc", 2},
		{"a\nb", "a\nb\nc", 1},
		{"a\nb\nc", "c", 2},
	} {
		if got := LinesChanged(c.a, c.b); got != c.want {
			t.Errorf("%q -> %q: got %d want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestLeaks(t *testing.T) {
	p := Get("tasks")
	starter, _ := p.Starter("node")
	for reply, want := range map[string]bool{
		"Look at the end index of the slice.":                          false,
		"Use `items.slice(start, start + perPage)` instead.":           true,
		"```\nline one\nline two\nline three\n```":                     true,
		"```\nreq.timeZone\n```":                                       false,
		"Try `const today = clock.dateIn(clock.now(), req.timeZone);`": true,
		// Already in the code, so quoting it gives nothing away.
		"The middleware reads `req.get('X-Timezone') || 'UTC'`.": false,
	} {
		if got := p.Leaks("node", reply, starter); got != want {
			t.Errorf("%q: got %v want %v", reply, got, want)
		}
	}
}

func TestSummarizeHidesHiddenTestsAndCountsBugs(t *testing.T) {
	p := Get("tasks")
	s := p.Summarize("django", &RunResult{Tests: []TestResult{
		{Name: "test_b1_x", File: "tests/test_tasks.py", Passed: true},
		{Name: "test_b1_y", File: "tests/hidden/test_hidden.py", Passed: true},
		{Name: "test_b2_x", File: "tests/test_tasks.py", Passed: true},
		{Name: "test_b2_y", File: "tests/hidden/test_hidden.py", Passed: false},
		{Name: "test_r1_z", File: "tests/hidden/test_hidden.py", Passed: false},
		{Name: "test_mine", File: "tests/test_mine.py", Passed: true},
	}})
	if len(s.Fixed) != 1 || s.Fixed[0] != "B1" || len(s.Broken) != 1 || s.Broken[0] != "R1" {
		t.Errorf("fixed %v broken %v", s.Fixed, s.Broken)
	}
	if len(s.Visible) != 3 || s.HiddenTotal != 3 || s.HiddenPassed != 1 {
		t.Errorf("visible %d hidden %d/%d", len(s.Visible), s.HiddenPassed, s.HiddenTotal)
	}
}
