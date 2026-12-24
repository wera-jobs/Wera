package store_test

import (
	"context"
	"testing"
	"time"

	"wera/internal/store"
	"wera/internal/testutil"
)

// The applied date is set by the first status that means applied, and
// moving the card back later keeps it (#437).
func TestAppliedDateIsSetOnceAndKept(t *testing.T) {
	ctx := context.Background()
	pool := testutil.Pool(t)
	me := testutil.User(t, pool, false)
	companyID, _ := testutil.Company(t, pool, "other")
	ids := testutil.Jobs(t, pool, companyID, testutil.Job{Title: "A"}, testutil.Job{Title: "B"})
	for _, id := range ids {
		if _, err := pool.Exec(ctx, `INSERT INTO user_jobs (user_id, job_id, content_hash, stage) VALUES ($1, $2, 'h', 'scored')`, me.ID, id); err != nil {
			t.Fatal(err)
		}
	}
	put := func(id int64, status string) {
		t.Helper()
		if err := store.PutApplication(ctx, pool, me.ID, id, store.ApplicationInput{Status: status}); err != nil {
			t.Fatal(err)
		}
	}
	at := func(id int64) *time.Time {
		t.Helper()
		var v *time.Time
		if err := pool.QueryRow(ctx, `SELECT applied_at FROM applications WHERE user_id = $1 AND job_id = $2`, me.ID, id).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	put(ids[0], "applied")
	was := time.Now().Add(-20 * 24 * time.Hour).Truncate(time.Second)
	if _, err := pool.Exec(ctx, `UPDATE applications SET applied_at = $3 WHERE user_id = $1 AND job_id = $2`, me.ID, ids[0], was); err != nil {
		t.Fatal(err)
	}
	put(ids[0], "interviewing")
	put(ids[0], "applied")
	if got := at(ids[0]); got == nil || !got.Equal(was) {
		t.Errorf("applied date moved from %v to %v", was, got)
	}
	put(ids[1], "saved")
	if got := at(ids[1]); got != nil {
		t.Errorf("a saved job has an applied date: %v", got)
	}
	put(ids[1], "interviewing")
	if at(ids[1]) == nil {
		t.Error("straight to interviewing left no applied date")
	}
}

// Sunday evening in the US is Monday in UTC (#452).
func TestWeeksAreTheUsersOwn(t *testing.T) {
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Skip(err)
	}
	sunday := time.Date(2026, 12, 20, 20, 0, 0, 0, chicago)
	if got := store.MondayOf(sunday, chicago); !got.Equal(time.Date(2026, 12, 14, 0, 0, 0, 0, chicago)) {
		t.Errorf("Monday in Chicago: %v", got)
	}
	if got := store.MondayOf(sunday, time.UTC); !got.Equal(time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("Monday in UTC: %v", got)
	}
	ctx := context.Background()
	pool := testutil.Pool(t)
	me := testutil.User(t, pool, false)
	companyID, _ := testutil.Company(t, pool, "other")
	id := testutil.Jobs(t, pool, companyID, testutil.Job{Title: "A"})[0]
	if _, err := pool.Exec(ctx, `INSERT INTO user_jobs (user_id, job_id, content_hash, stage) VALUES ($1, $2, 'h', 'scored')`, me.ID, id); err != nil {
		t.Fatal(err)
	}
	if err := store.PutApplication(ctx, pool, me.ID, id, store.ApplicationInput{Status: "applied"}); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE application_changes SET at = $2 WHERE user_id = $1`, me.ID, sunday); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		loc  *time.Location
		want int
	}{{chicago, 1}, {time.UTC, 0}} {
		monday := time.Date(2026, 12, 14, 0, 0, 0, 0, c.loc)
		if n, err := store.GoalStreak(ctx, pool, me.ID, monday, 1); err != nil || n != c.want {
			t.Errorf("streak in %v: %d, want %d (%v)", c.loc, n, c.want, err)
		}
		r, err := store.GetWeeklyReview(ctx, pool, me.ID, monday)
		if err != nil || len(r.Applied) != c.want || !r.Week.Equal(time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)) {
			t.Errorf("review in %v: %+v (%v)", c.loc, r, err)
		}
	}
}

func TestSearchTakesPercentAndUnderscoreAsWritten(t *testing.T) {
	ctx := context.Background()
	pool := testutil.Pool(t)
	me := testutil.User(t, pool, false)
	companyID, _ := testutil.Company(t, pool, "other")
	for _, id := range testutil.Jobs(t, pool, companyID, testutil.Job{Title: "100% Remote Role"}, testutil.Job{Title: "1000 Remote Role"}, testutil.Job{Title: "c_plus"}, testutil.Job{Title: "cxplus"}) {
		if _, err := pool.Exec(ctx, `INSERT INTO user_jobs (user_id, job_id, content_hash, stage) VALUES ($1, $2, 'h', 'pending_score')`, me.ID, id); err != nil {
			t.Fatal(err)
		}
	}
	for q, want := range map[string]int{"100%": 1, "c_plus": 1, "remote": 2, `\`: 0} {
		jobs, err := store.ListJobs(ctx, pool, me.ID, store.JobQuery{Q: q})
		if err != nil || len(jobs) != want {
			t.Errorf("%q: %d jobs, want %d (%v)", q, len(jobs), want, err)
		}
	}
}
