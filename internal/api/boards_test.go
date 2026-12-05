package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"wera/internal/pipeline"
	"wera/internal/store"
	"wera/internal/testutil"
)

func TestAddedJobBoardIsWatched(t *testing.T) {
	ctx := context.Background()
	slug := strings.ToLower(strings.ReplaceAll(testutil.Unique("board"), "-", ""))
	empty := slug + "empty"
	ts, pool := testServerWith(t, nil, func(s *Server) {
		s.CheckBoard = func(_ context.Context, ats, token string) (int, error) {
			if ats == "greenhouse" && token == slug {
				return 3, nil
			}
			return 0, nil
		}
	})
	ext, email := connectExtension(t, ts.URL)
	t.Cleanup(func() {
		pool.Exec(ctx, `DELETE FROM user_jobs WHERE job_id IN (SELECT j.id FROM jobs j JOIN companies c ON c.id = j.company_id WHERE c.name LIKE 'Board Co %')`)
		pool.Exec(ctx, `DELETE FROM jobs WHERE company_id IN (SELECT id FROM companies WHERE name LIKE 'Board Co %')`)
		pool.Exec(ctx, `DELETE FROM companies WHERE name LIKE 'Board Co %'`)
		pool.Exec(ctx, `DELETE FROM users WHERE email = $1`, email)
	})

	add := func(company, url string) {
		t.Helper()
		body := fmt.Sprintf(`{"url":%q,"company":%q,"title":"Charge Nurse","industry":"hospitals"}`, url, company)
		if code, out := do(t, ext, http.MethodPost, ts.URL+"/api/ext/jobs", body); code != 201 {
			t.Fatalf("add job: %d %s", code, out)
		}
	}
	add("Board Co "+slug, "https://job-boards.greenhouse.io/"+slug+"/jobs/42")
	add("Board Co "+empty, "https://boards.greenhouse.io/"+empty+"/jobs/43")
	add("Board Co "+slug+" site", "https://careers.example.com/"+slug+"/44")

	var ats, token, industry string
	var enabled bool
	deadline := time.Now().Add(10 * time.Second)
	for {
		err := pool.QueryRow(ctx, `SELECT ats, token, industry, enabled FROM companies WHERE name = $1 AND added_at IS NOT NULL`,
			"Board Co "+slug).Scan(&ats, &token, &industry, &enabled)
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the added job's board was never watched: %v", err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if ats != "greenhouse" || token != slug || industry != "hospitals" || !enabled {
		t.Errorf("watched board = %s/%s (%s, enabled %v)", ats, token, industry, enabled)
	}

	added, err := store.AddedCompanies(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(added))
	for _, c := range added {
		names = append(names, c.Name)
	}
	if got := strings.Join(names, ","); !strings.Contains(got, "Board Co "+slug) || strings.Contains(got, empty) || strings.Contains(got, " site") {
		t.Errorf("added boards = %s; want only the board that has jobs", got)
	}

	// A company the YAML list already has is not fetched twice, and the
	// same board added again is not watched again.
	both, err := pipeline.WithAdded(ctx, pool, added[:0])
	if err != nil || len(both) != len(added) {
		t.Errorf("WithAdded = %d companies (%v), want %d", len(both), err, len(added))
	}
	if can, err := store.CanWatchBoard(ctx, pool, 0, "greenhouse", strings.ToUpper(slug)); err != nil || can {
		t.Errorf("a watched board can be watched again: %v %v", can, err)
	}
}

// A job added from a page that is not a job board has its company's board
// looked for by name and the apply link; without one the company stays
// wanted and the admin console lists it (#369).
func TestAddedJobCompanyBoardIsFound(t *testing.T) {
	ctx := context.Background()
	slug := strings.ToLower(strings.ReplaceAll(testutil.Unique("found"), "-", ""))
	var mu sync.Mutex
	var gotHints []string
	ts, pool := testServerWith(t, nil, func(s *Server) {
		s.FindBoard = func(_ context.Context, company, title string, hints []string) (string, string, int, bool) {
			mu.Lock()
			defer mu.Unlock()
			gotHints = hints
			if strings.HasSuffix(company, slug) && title == "Charge Nurse" {
				return "ashby", slug, 7, true
			}
			return "", "", 0, false
		}
	})
	ext, email := connectExtension(t, ts.URL)
	t.Cleanup(func() {
		pool.Exec(ctx, `DELETE FROM user_jobs WHERE job_id IN (SELECT j.id FROM jobs j JOIN companies c ON c.id = j.company_id WHERE c.name LIKE 'Find Co %')`)
		pool.Exec(ctx, `DELETE FROM jobs WHERE company_id IN (SELECT id FROM companies WHERE name LIKE 'Find Co %')`)
		pool.Exec(ctx, `DELETE FROM companies WHERE name LIKE 'Find Co %'`)
		pool.Exec(ctx, `DELETE FROM users WHERE email = $1`, email)
	})
	add := func(company, url, apply string) {
		t.Helper()
		body := fmt.Sprintf(`{"url":%q,"apply_url":%q,"company":%q,"title":"Charge Nurse"}`, url, apply, company)
		if code, out := do(t, ext, http.MethodPost, ts.URL+"/api/ext/jobs", body); code != 201 {
			t.Fatalf("add job: %d %s", code, out)
		}
	}
	waitFor := func(what, q string, args ...any) {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for {
			var n int
			if pool.QueryRow(ctx, q, args...).Scan(&n) == nil && n > 0 {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("%s never happened", what)
			}
			time.Sleep(50 * time.Millisecond)
		}
	}

	add("Find Co "+slug, "https://www.linkedin.com/jobs/view/1"+slug, "https://careers.example.com/apply")
	waitFor("watching the found board", `SELECT count(*) FROM companies WHERE name = $1 AND ats = 'ashby' AND token = $2 AND enabled`, "Find Co "+slug, slug)
	mu.Lock()
	if len(gotHints) != 1 || gotHints[0] != "https://careers.example.com/apply" {
		t.Errorf("hints = %v, want the apply link", gotHints)
	}
	mu.Unlock()

	missing := "Find Co " + slug + " nowhere"
	add(missing, "https://careers.example.com/"+slug+"/2", "")
	waitFor("marking the company wanted", `SELECT count(*) FROM companies WHERE name = $1 AND ats = 'manual' AND wanted_at IS NOT NULL`, missing)
	if code, body := do(t, client, http.MethodGet, ts.URL+"/api/admin/companies/wanted", ""); code != 200 || !strings.Contains(body, missing) || strings.Contains(body, `"Find Co `+slug+`"`) {
		t.Errorf("wanted list = %d %s; want only the company without a board", code, body)
	}
}
