package store_test

import (
	"context"
	"testing"

	"wera/internal/store"
	"wera/internal/testutil"
)

// Hiding a company stops its matches; an application there stays in the
// tracker, and its untracked jobs are not waited for (#434).
func TestHiddenCompanyKeepsApplications(t *testing.T) {
	ctx := context.Background()
	pool := testutil.Pool(t)
	user := testutil.User(t, pool, false)
	companyID, _ := testutil.Company(t, pool, "other")
	ids := testutil.Jobs(t, pool, companyID, testutil.Job{Title: "Applied To"}, testutil.Job{Title: "New Match"}, testutil.Job{Title: "Saved One"})
	for _, id := range ids {
		if _, err := pool.Exec(ctx, `INSERT INTO user_jobs (user_id, job_id, content_hash, stage) VALUES ($1, $2, 'h', 'pending_score')`, user.ID, id); err != nil {
			t.Fatal(err)
		}
	}
	for id, status := range map[int64]string{ids[0]: "applied", ids[2]: "saved"} {
		if err := store.PutApplication(ctx, pool, user.ID, id, store.ApplicationInput{Status: status}); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.SetCompanyHidden(ctx, pool, user.ID, companyID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetJob(ctx, pool, user.ID, ids[0]); err != nil {
		t.Errorf("the applied job is gone: %v", err)
	}
	if _, err := store.GetJob(ctx, pool, user.ID, ids[1]); err == nil {
		t.Error("a hidden company's match is still shown")
	}
	if jobs, err := store.ListJobs(ctx, pool, user.ID, store.JobQuery{Status: "applied"}); err != nil || len(jobs) != 1 {
		t.Errorf("tracker: %d jobs, %v", len(jobs), err)
	}
	if jobs, err := store.ListJobs(ctx, pool, user.ID, store.JobQuery{}); err != nil || len(jobs) != 0 {
		t.Errorf("matches: %d jobs, %v", len(jobs), err)
	}
	jobs, pending, err := store.TodayJobs(ctx, pool, user.ID, 0, false)
	if err != nil || len(jobs) != 0 || pending != 0 {
		t.Errorf("Today: %d jobs, %d pending, %v", len(jobs), pending, err)
	}
	if n, err := store.Ungraded(ctx, pool, user.ID); err != nil || n != 0 {
		t.Errorf("ungraded: %d, %v", n, err)
	}
	if n, err := store.UngradedReady(ctx, pool, user.ID); err != nil || n != 0 {
		t.Errorf("ungraded and ready: %d, %v", n, err)
	}
	st, err := store.Stats(ctx, pool, user.ID, "")
	if err != nil || st.ByStage["pending_score"] != 0 || st.ByStatus["applied"] != 1 || st.ByStatus["none"] != 0 {
		t.Errorf("stats: %+v %v", st, err)
	}
}
