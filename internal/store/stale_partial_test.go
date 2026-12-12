package store_test

import (
	"context"
	"testing"
	"time"

	"wera/internal/store"
	"wera/internal/testutil"
)

// Postings unseen for a week close on boards listed post by post (here
// Workday) that have had no complete sweep in that week, or never had one.
// A board that lists in full every read keeps its postings: when it is
// unchanged (HTTP 304) nothing marks them seen, yet they are still open.
func TestCloseStalePartialBoards(t *testing.T) {
	pool := testutil.Pool(t)
	ctx := context.Background()
	board := func(ats string, lastFull *time.Time) int64 {
		t.Helper()
		id, _ := testutil.Company(t, pool, "ai_ml")
		if _, err := pool.Exec(ctx, `UPDATE companies SET ats = $2, last_full_fetch_at = $3, etag = 'v1' WHERE id = $1`, id, ats, lastFull); err != nil {
			t.Fatal(err)
		}
		return id
	}
	job := func(company int64, source string, seen time.Duration) int64 {
		t.Helper()
		id := testutil.Jobs(t, pool, company, testutil.Job{Title: testutil.Unique("Engineer")})[0]
		if _, err := pool.Exec(ctx, `UPDATE jobs SET source = $2, last_seen_at = now() - $3::interval WHERE id = $1`, id, source, seen.String()); err != nil {
			t.Fatal(err)
		}
		return id
	}
	ago := func(d time.Duration) *time.Time { t := time.Now().Add(-d); return &t }
	day := 24 * time.Hour

	never := board("workday", nil)
	neverOld, neverFresh, neverAdded := job(never, "workday", 10*day), job(never, "workday", day), job(never, "manual", 10*day)
	sweptLately := board("workday", ago(2*day))
	keptBySweep := job(sweptLately, "workday", 10*day)
	sweptLongAgo := board("workday", ago(9*day))
	closedLongAgo := job(sweptLongAgo, "workday", 10*day)
	unchanged := board("greenhouse", nil)
	stillListed := job(unchanged, "greenhouse", 10*day)

	boards, jobs, err := store.CloseStalePartialBoards(ctx, pool, time.Now().Add(-7*day), []string{"workday"})
	if err != nil {
		t.Fatal(err)
	}
	if boards < 2 || jobs < 2 { // other tests' boards may count too
		t.Errorf("closed %d boards and %d jobs, want at least 2 and 2", boards, jobs)
	}
	for id, wantOpen := range map[int64]bool{
		neverOld: false, neverFresh: true, neverAdded: true, keptBySweep: true, closedLongAgo: false, stillListed: true,
	} {
		var open bool
		if err := pool.QueryRow(ctx, `SELECT closed_at IS NULL FROM jobs WHERE id = $1`, id).Scan(&open); err != nil {
			t.Fatal(err)
		}
		if open != wantOpen {
			t.Errorf("job %d open = %v, want %v", id, open, wantOpen)
		}
	}
}
