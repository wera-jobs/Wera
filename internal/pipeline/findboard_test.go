package pipeline

import (
	"context"
	"testing"

	"wera/internal/sources"
)

// fakeBoards is a job system whose boards are a map of token to titles.
type fakeBoards struct {
	name   string
	boards map[string][]string
	asked  *[]string
}

func (f fakeBoards) Name() string { return f.name }

func (f fakeBoards) Fetch(_ context.Context, token string) ([]sources.RawJob, error) {
	*f.asked = append(*f.asked, f.name+"/"+token)
	titles, ok := f.boards[token]
	if !ok {
		return nil, sources.ErrBoardNotFound
	}
	out := make([]sources.RawJob, len(titles))
	for i, t := range titles {
		out[i] = sources.RawJob{Title: t}
	}
	return out, nil
}

func registryOf(asked *[]string, systems map[string]map[string][]string) map[string]sources.Source {
	r := map[string]sources.Source{}
	for name, boards := range systems {
		r[name] = fakeBoards{name: name, boards: boards, asked: asked}
	}
	return r
}

func TestFindBoardTakesTheBoardThatListsTheJob(t *testing.T) {
	var asked []string
	reg := registryOf(&asked, map[string]map[string][]string{
		"greenhouse": {"orbital": {"Account Executive"}},                                   // a namesake: not the job
		"ashby":      {"orbital": {"Senior Software Engineer, Payments", "Data Engineer"}}, // the company
	})
	b, ok := FindBoard(context.Background(), reg, "Orbital", "Senior Software Engineer", nil)
	if !ok || b.ATS != "ashby" || b.Token != "orbital" || b.Jobs != 2 {
		t.Fatalf("got %+v %v, want ashby/orbital with 2 jobs", b, ok)
	}
}

func TestFindBoardTriesTheLinksThePageGaveFirst(t *testing.T) {
	var asked []string
	reg := registryOf(&asked, map[string]map[string][]string{
		"greenhouse": {"orbitalpumps": {"Site Reliability Engineer"}},
	})
	b, ok := FindBoard(context.Background(), reg, "Orbital Pumps, Inc.", "Site Reliability Engineer",
		[]string{"https://job-boards.greenhouse.io/orbitalpumps/jobs/123"})
	if !ok || b.Token != "orbitalpumps" {
		t.Fatalf("got %+v %v", b, ok)
	}
	if len(asked) != 1 {
		t.Fatalf("asked %v, want the hinted board only", asked)
	}
}

func TestFindBoardRefusesNamesakesAndGivesUp(t *testing.T) {
	var asked []string
	reg := registryOf(&asked, map[string]map[string][]string{
		"greenhouse": {"acme": {"Engineering Manager", "Account Executive"}},
		"lever":      {"acme": {"Nurse"}},
	})
	if b, ok := FindBoard(context.Background(), reg, "Acme", "Engineer", nil); ok {
		t.Fatalf("took %+v for a one-word title found only inside another", b)
	}
	if b, ok := FindBoard(context.Background(), reg, "Acme", "Backend Engineer", nil); ok {
		t.Fatalf("took %+v, a board without the job", b)
	}
	if len(asked) > len(findBoardSystems)*maxSlugsPerSystem*2 {
		t.Fatalf("asked %d boards, want a bounded number", len(asked))
	}
}

func TestSameTitle(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"senior software engineer", "senior software engineer", true},
		{"senior software engineer", "senior software engineer payments", true},
		{"engineer", "engineering manager", false},
		{"software engineer", "senior staff software engineer platform infrastructure", false},
		{"data engineer", "data engineer ii", true},
	} {
		if got := sameTitle(c.a, c.b); got != c.want {
			t.Errorf("sameTitle(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
