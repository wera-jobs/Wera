package debugrun

import (
	"sort"
	"strings"
)

// Summary is what one run says about the bugs: which are fixed, which
// regression tests broke, and the tests the user may see.
type Summary struct {
	Fixed  []string `json:"fixed"`
	Broken []string `json:"broken"`
	// Visible is the shipped tests and the user's own; hidden ones are left out.
	Visible       []TestResult `json:"visible"`
	VisiblePassed int          `json:"visible_passed"`
	HiddenPassed  int          `json:"hidden_passed"`
	HiddenTotal   int          `json:"hidden_total"`
}

// Summarize reads a run. A bug is fixed when it has tests and all of them,
// visible and hidden, passed.
func (p *Project) Summarize(stack string, res *RunResult) Summary {
	s := Summary{Fixed: []string{}, Broken: []string{}, Visible: []TestResult{}}
	pass := map[string]bool{}
	seen := map[string]bool{}
	broken := map[string]bool{}
	for _, t := range res.Tests {
		hidden := p.IsHidden(stack, t)
		if hidden {
			s.HiddenTotal++
			if t.Passed {
				s.HiddenPassed++
			}
		} else {
			s.Visible = append(s.Visible, t)
			if t.Passed {
				s.VisiblePassed++
			}
		}
		tag := TestTag(t.Name)
		if tag == "" {
			continue
		}
		if strings.HasPrefix(tag, "R") {
			if !t.Passed {
				broken[tag] = true
			}
			continue
		}
		if !seen[tag] {
			seen[tag], pass[tag] = true, true
		}
		pass[tag] = pass[tag] && t.Passed
	}
	for _, b := range p.Bugs {
		if seen[b.ID] && pass[b.ID] {
			s.Fixed = append(s.Fixed, b.ID)
		}
	}
	for tag := range broken {
		s.Broken = append(s.Broken, tag)
	}
	sort.Strings(s.Broken)
	return s
}

// LinesChanged counts the lines added and removed between two versions of a
// file (from their longest common run of lines).
func LinesChanged(before, after string) int {
	a, b := strings.Split(before, "\n"), strings.Split(after, "\n")
	if len(a)*len(b) > 4_000_000 {
		// Too large to compare line by line: count the difference in length.
		if len(a) > len(b) {
			return len(a) - len(b)
		}
		return len(b) - len(a)
	}
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			switch {
			case a[i-1] == b[j-1]:
				cur[j] = prev[j-1] + 1
			case prev[j] >= cur[j-1]:
				cur[j] = prev[j]
			default:
				cur[j] = cur[j-1]
			}
		}
		prev, cur = cur, prev
	}
	return len(a) + len(b) - 2*prev[len(b)]
}

// FileChange is how much one file changed.
type FileChange struct {
	File    string `json:"file"`
	Changed int    `json:"changed"`
	Added   bool   `json:"added,omitempty"`
}

// Changes compares the user's tree with the starter, skipping the shipped
// tests (they are restored on every run anyway).
func (p *Project) Changes(stack string, starter, final map[string]string) []FileChange {
	out := []FileChange{}
	for name, body := range final {
		if p.Locked(stack, name, starter) {
			continue
		}
		orig, ok := starter[name]
		if !ok {
			out = append(out, FileChange{File: name, Changed: strings.Count(body, "\n") + 1, Added: true})
			continue
		}
		if n := LinesChanged(orig, body); n > 0 {
			out = append(out, FileChange{File: name, Changed: n})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].File < out[j].File })
	return out
}

// Leaks reports whether a reply gives a bug's fix away: a code block longer
// than two lines, or a line of any fix that is not already in the code.
func (p *Project) Leaks(stack, reply string, starter map[string]string) bool {
	inFence, fenceLines := false, 0
	for _, line := range strings.Split(reply, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			fenceLines = 0
			continue
		}
		if inFence {
			if fenceLines++; fenceLines > 2 {
				return true
			}
		}
	}
	squash := func(s string) string { return strings.Join(strings.Fields(s), "") }
	flat := squash(reply)
	code := ""
	for _, body := range starter {
		code += squash(body) + "\n"
	}
	for _, b := range p.Bugs {
		for _, e := range b.Fix[stack] {
			for _, line := range strings.Split(e.New, "\n") {
				l := squash(line)
				if len(l) >= 12 && !strings.Contains(code, l) && strings.Contains(flat, l) {
					return true
				}
			}
		}
	}
	return false
}
