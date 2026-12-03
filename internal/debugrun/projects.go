// Package debugrun is the "debug a codebase" interview practice (#351): small
// apps with planted bugs in two stacks, the tests that catch them, and the
// runner that executes a user's code against those tests in a sandbox.
//
// Each project lives under projects/<id>/: project.json (the brief, the bugs
// with their hints and fixes), and per stack a starter/ tree (what the user
// gets, tests included) and a hidden/ tree (tests run but never shown).
package debugrun

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
)

//go:embed all:projects harness
var content embed.FS

// Edit is one exact change to one file: a bug's fix.
type Edit struct {
	File string `json:"file"`
	Old  string `json:"old"`
	New  string `json:"new"`
}

// Bug is one planted bug.
type Bug struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Difficulty string `json:"difficulty"`
	// Cause is what was wrong, shown after Submit.
	Cause string `json:"cause"`
	// Hints get more specific: a nudge, then the place, then the line.
	Hints []string          `json:"hints"`
	Fix   map[string][]Edit `json:"fix"`
}

// Brief is the situation the user reads first: an email from a colleague.
type Brief struct {
	From    string `json:"from"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// Stack is one language version of a project.
type Stack struct {
	Label string `json:"label"`
	// TestDirs hold the visible tests: their files are restored on every run.
	TestDirs []string `json:"test_dirs"`
	// HiddenDir is where the hidden tests go in the tree that runs.
	HiddenDir string `json:"hidden_dir"`
}

// Project is one practice app.
type Project struct {
	ID      string           `json:"id"`
	Title   string           `json:"title"`
	Summary string           `json:"summary"`
	Minutes int              `json:"minutes"`
	Brief   Brief            `json:"brief"`
	Bugs    []Bug            `json:"bugs"`
	Stacks  map[string]Stack `json:"stacks"`
}

// Bug returns the bug with this id, or nil.
func (p *Project) Bug(id string) *Bug {
	for i := range p.Bugs {
		if p.Bugs[i].ID == id {
			return &p.Bugs[i]
		}
	}
	return nil
}

var projects = mustLoad()

func mustLoad() map[string]*Project {
	out := map[string]*Project{}
	dirs, err := fs.ReadDir(content, "projects")
	if err != nil {
		panic(err)
	}
	for _, d := range dirs {
		b, err := content.ReadFile(path.Join("projects", d.Name(), "project.json"))
		if err != nil {
			panic(err)
		}
		var p Project
		if err := json.Unmarshal(b, &p); err != nil {
			panic(fmt.Sprintf("debugrun: %s/project.json: %v", d.Name(), err))
		}
		out[p.ID] = &p
	}
	return out
}

// Projects returns every project, by id.
func Projects() []*Project {
	out := make([]*Project, 0, len(projects))
	for _, p := range projects {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Get returns a project, or nil.
func Get(id string) *Project { return projects[id] }

// StackIDs returns a project's stacks in a fixed order.
func (p *Project) StackIDs() []string {
	ids := make([]string, 0, len(p.Stacks))
	for id := range p.Stacks {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func tree(root string) (map[string]string, error) {
	out := map[string]string{}
	err := fs.WalkDir(content, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := content.ReadFile(p)
		if err != nil {
			return err
		}
		out[strings.TrimPrefix(p, root+"/")] = string(b)
		return nil
	})
	return out, err
}

// Starter is what the user gets: the app and its visible tests, by path.
func (p *Project) Starter(stack string) (map[string]string, error) {
	if _, ok := p.Stacks[stack]; !ok {
		return nil, fmt.Errorf("debugrun: %s has no %q version", p.ID, stack)
	}
	return tree(path.Join("projects", p.ID, stack, "starter"))
}

// Hidden is the hidden tests, by the path they run at.
func (p *Project) Hidden(stack string) (map[string]string, error) {
	st, ok := p.Stacks[stack]
	if !ok {
		return nil, fmt.Errorf("debugrun: %s has no %q version", p.ID, stack)
	}
	files, err := tree(path.Join("projects", p.ID, stack, "hidden"))
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for name, body := range files {
		out[path.Join(st.HiddenDir, name)] = body
	}
	return out, nil
}

// Locked reports whether a path is a visible test file the user may not
// change: it is put back as shipped on every run. New files next to them
// (the user's own tests) are theirs.
func (p *Project) Locked(stack, file string, starter map[string]string) bool {
	st := p.Stacks[stack]
	for _, dir := range st.TestDirs {
		if strings.HasPrefix(file, dir+"/") {
			_, shipped := starter[file]
			return shipped
		}
	}
	return false
}

// Apply makes the edits in files (a copy), failing when an edit's old text
// is not there exactly once.
func Apply(files map[string]string, edits []Edit) (map[string]string, error) {
	out := make(map[string]string, len(files))
	for k, v := range files {
		out[k] = v
	}
	for _, e := range edits {
		body, ok := out[e.File]
		if !ok {
			return nil, fmt.Errorf("debugrun: no file %s", e.File)
		}
		if n := strings.Count(body, e.Old); n != 1 {
			return nil, fmt.Errorf("debugrun: %s: the fix's old text is there %d times", e.File, n)
		}
		out[e.File] = strings.Replace(body, e.Old, e.New, 1)
	}
	return out, nil
}

var bugName = regexp.MustCompile(`(?i)^(?:test_)?([br]\d+)[\s_:]`)

// TestTag is the bug ("B3") or regression ("R2") a test is named for, or "".
func TestTag(name string) string {
	m := bugName.FindStringSubmatch(name)
	if m == nil {
		return ""
	}
	return strings.ToUpper(m[1])
}

// Harness is a runner helper file (the test reporter for a stack).
func Harness(name string) ([]byte, error) { return content.ReadFile(path.Join("harness", name)) }
