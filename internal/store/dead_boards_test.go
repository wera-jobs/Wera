package store_test

import (
	"context"
	"testing"

	"wera/internal/store"
	"wera/internal/testutil"
)

// A board that 404s three runs in a row is marked dead, its postings close,
// and runs skip it; a week later it is tried again, and when it answers
// the mark goes and nothing (no old ETag) keeps its postings closed.
func TestDeadBoardsAreTriedAgainAndRecover(t *testing.T) {
	pool := testutil.Pool(t)
	ctx := context.Background()
	id, name := testutil.Company(t, pool, "ai_ml")
	job := testutil.Jobs(t, pool, id, testutil.Job{Title: "Data Engineer"})[0]
	if _, err := pool.Exec(ctx, `UPDATE companies SET etag = 'v1', last_full_fetch_at = now() WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	var dead bool
	var closed int64
	var err error
	for range 3 {
		if dead, closed, err = store.RecordBoard404(ctx, pool, id, "404 token not found", 3); err != nil {
			t.Fatal(err)
		}
	}
	if !dead || closed != 1 {
		t.Fatalf("after three 404s: dead %v, closed %d; want dead and 1 closed", dead, closed)
	}
	var etag *string
	var full, closedAt any
	if err := pool.QueryRow(ctx, `SELECT c.etag, c.last_full_fetch_at, j.closed_at FROM companies c JOIN jobs j ON j.company_id = c.id WHERE j.id = $1`, job).Scan(&etag, &full, &closedAt); err != nil {
		t.Fatal(err)
	}
	if etag != nil || full != nil || closedAt == nil {
		t.Errorf("dead board kept etag %v / full sweep %v, or its posting stayed open (%v)", etag, full, closedAt)
	}
	isDead := func() bool {
		t.Helper()
		m, err := store.DeadCompanies(ctx, pool)
		if err != nil {
			t.Fatal(err)
		}
		return m[name]
	}
	if !isDead() {
		t.Fatal("a board just marked dead is not skipped")
	}
	if _, err := pool.Exec(ctx, `UPDATE companies SET last_fetch_at = now() - interval '8 days' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if isDead() {
		t.Error("a dead board last tried 8 days ago is still skipped; it is due another try")
	}
	if err := store.UpdateFetchStatus(ctx, pool, id, true, ""); err != nil {
		t.Fatal(err)
	}
	var deadAt any
	var n404 int
	if err := pool.QueryRow(ctx, `SELECT dead_at, consecutive_404s FROM companies WHERE id = $1`, id).Scan(&deadAt, &n404); err != nil {
		t.Fatal(err)
	}
	if deadAt != nil || n404 != 0 || isDead() {
		t.Errorf("after a good fetch: dead_at %v, 404s %d", deadAt, n404)
	}
}
