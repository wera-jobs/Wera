package store_test

import (
	"context"
	"testing"

	"wera/internal/normalize"
	"wera/internal/store"
	"wera/internal/testutil"
)

// An added posting is cleaned and hashed like a fetched one: a NUL from a
// captured page saves instead of failing, and the hash matches what a
// fetch of the same posting computes, so its facts and scores carry over.
func TestAddManualJobCleansLikeAFetch(t *testing.T) {
	ctx := context.Background()
	pool := testutil.Pool(t)
	user := testutil.User(t, pool, false)
	company := testutil.Unique("Clean Co")
	t.Cleanup(func() { pool.Exec(ctx, `DELETE FROM companies WHERE name = $1`, company) })

	id, created, err := store.AddManualJob(ctx, pool, user.ID, store.ManualJob{
		URL: "https://careers.example.com/" + testutil.Unique("job"), Company: company,
		Title: "Data\x00 Engineer", Location: "Austin, TX\xff", Description: "Build\x00 pipelines.",
	})
	if err != nil || !created {
		t.Fatalf("add: %v (created %v)", err, created)
	}
	var title, location, desc, hash string
	if err := pool.QueryRow(ctx, `SELECT title, location_raw, description, content_hash FROM jobs WHERE id = $1`, id).
		Scan(&title, &location, &desc, &hash); err != nil {
		t.Fatal(err)
	}
	if title != "Data Engineer" || location != "Austin, TX" || desc != "Build pipelines." {
		t.Errorf("stored %q / %q / %q", title, location, desc)
	}
	if want := normalize.ContentHash("Data Engineer", "Austin, TX", "Build pipelines."); hash != want {
		t.Errorf("content_hash %s, want the fetch's %s", hash, want)
	}
}

// Adding again a posting the user added before, now closed and no longer
// on their lists, reopens it instead of failing on the unique key (#363);
// two saves at once both succeed with the same job.
func TestAddManualJobAgainAfterItClosed(t *testing.T) {
	ctx := context.Background()
	pool := testutil.Pool(t)
	user := testutil.User(t, pool, false)
	company := testutil.Unique("Again Co")
	t.Cleanup(func() { pool.Exec(ctx, `DELETE FROM companies WHERE name = $1`, company) })
	in := store.ManualJob{URL: "https://careers.example.com/" + testutil.Unique("job"), Company: company, Title: "Engineer", Description: "Build."}

	id, _, err := store.AddManualJob(ctx, pool, user.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE jobs SET closed_at = now() WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{`DELETE FROM user_jobs WHERE user_id = $1`, `DELETE FROM applications WHERE user_id = $1`} {
		if _, err := pool.Exec(ctx, q, user.ID); err != nil {
			t.Fatal(err)
		}
	}
	again, created, err := store.AddManualJob(ctx, pool, user.ID, in)
	if err != nil || again != id || !created {
		t.Fatalf("re-add: id %d (want %d) created %v err %v", again, id, created, err)
	}
	var open bool
	if err := pool.QueryRow(ctx, `SELECT closed_at IS NULL FROM jobs WHERE id = $1`, id).Scan(&open); err != nil || !open {
		t.Errorf("job still closed (%v)", err)
	}

	// Two saves of a new posting at once.
	in.URL = "https://careers.example.com/" + testutil.Unique("race")
	errs := make(chan error, 2)
	ids := make(chan int64, 2)
	for range 2 {
		go func() {
			id, _, err := store.AddManualJob(ctx, pool, user.ID, in)
			ids <- id
			errs <- err
		}()
	}
	a, b := <-ids, <-ids
	if e1, e2 := <-errs, <-errs; e1 != nil || e2 != nil || a != b {
		t.Errorf("concurrent adds: %d %d, errors %v %v", a, b, e1, e2)
	}
}

// Usage for a user deleted while the call ran is kept without the user,
// so the month's spend stays complete (#362).
func TestRecordLLMUsageAfterUserDeleted(t *testing.T) {
	ctx := context.Background()
	pool := testutil.Pool(t)
	user := testutil.User(t, pool, false)
	model := testutil.Unique("model")
	t.Cleanup(func() { pool.Exec(ctx, `DELETE FROM llm_usage WHERE model = $1`, model) })
	if err := store.DeleteUser(ctx, pool, user.ID); err != nil {
		t.Fatal(err)
	}
	err := store.RecordLLMUsage(ctx, pool, user.ID, "quick", model, 10, 0, 5, 0.25)
	if !store.UserGone(err) {
		t.Fatalf("err %v, want a user-gone error", err)
	}
	var n int
	var cost float64
	if err := pool.QueryRow(ctx, `SELECT count(*), coalesce(sum(cost_usd), 0) FROM llm_usage WHERE model = $1 AND user_id IS NULL`, model).Scan(&n, &cost); err != nil {
		t.Fatal(err)
	}
	if n != 1 || cost != 0.25 {
		t.Errorf("kept %d rows costing %v, want 1 costing 0.25", n, cost)
	}
}
