package store_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"wera/internal/config"
	"wera/internal/store"
	"wera/internal/testutil"
)

// A board companies.yaml starts listing under another name than the
// database has it (renamed, or first found through an added job) moves to
// the YAML entry instead of failing the sync on the unique board.
func TestSyncCompaniesHandsOverBoards(t *testing.T) {
	ctx := context.Background()
	pool := testutil.Pool(t)
	oldID, oldName := testutil.Company(t, pool, "other")
	newName := testutil.Unique("Renamed")
	t.Cleanup(func() { pool.Exec(ctx, `DELETE FROM companies WHERE name = $1`, newName) })

	ids, err := store.SyncCompanies(ctx, pool, []config.Company{{Name: newName, ATS: "greenhouse", Token: oldName, Industry: "other"}})
	if err != nil {
		t.Fatal(err)
	}
	if ids[newName] != oldID {
		t.Errorf("renamed entry got company %d, want the old row %d", ids[newName], oldID)
	}

	// Both names exist: the jobs follow the board to the YAML entry.
	heldID, held := testutil.Company(t, pool, "other")
	takerID, taker := testutil.Company(t, pool, "other")
	jobs := testutil.Jobs(t, pool, heldID, testutil.Job{Title: "Charge Nurse"})
	ids, err = store.SyncCompanies(ctx, pool, []config.Company{{Name: taker, ATS: "greenhouse", Token: held, Industry: "other"}})
	if err != nil {
		t.Fatal(err)
	}
	if ids[taker] != takerID {
		t.Fatalf("got company %d, want %d", ids[taker], takerID)
	}
	var owner int64
	var ats string
	pool.QueryRow(ctx, `SELECT company_id FROM jobs WHERE id = $1`, jobs[0]).Scan(&owner)
	pool.QueryRow(ctx, `SELECT ats FROM companies WHERE id = $1`, heldID).Scan(&ats)
	if owner != takerID || ats != "manual" {
		t.Errorf("job owner %d (want %d), old row ats %q (want manual)", owner, takerID, ats)
	}
}

// The company of a job added from a page with no board becomes wanted,
// listed for the board search, then watched once a board is found (#369).
func TestWantedCompanies(t *testing.T) {
	ctx := context.Background()
	pool := testutil.Pool(t)
	user := testutil.User(t, pool, false)
	name := testutil.Unique("Wanted Co")
	token := strings.ToLower(strings.ReplaceAll(name, " ", ""))
	t.Cleanup(func() {
		pool.Exec(ctx, `DELETE FROM jobs WHERE company_id IN (SELECT id FROM companies WHERE name = $1)`, name)
		pool.Exec(ctx, `DELETE FROM companies WHERE name = $1`, name)
	})
	jobID, _, err := store.AddManualJob(ctx, pool, user.ID, store.ManualJob{
		URL: "https://www.example.com/careers/" + token, Company: name, Title: "Data Engineer", Description: "Pipelines.",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.MarkWanted(ctx, pool, user.ID, jobID, "https://www.example.com/careers/"+token); err != nil {
		t.Fatal(err)
	}
	find := func(due bool) *store.WantedCompany {
		list, err := store.WantedCompanies(ctx, pool, 10000, due, 7*24*time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		for i := range list {
			if list[i].Name == name {
				return &list[i]
			}
		}
		return nil
	}
	w := find(false)
	if w == nil || w.Title != "Data Engineer" || w.Jobs != 1 || w.CheckedAt == nil {
		t.Fatalf("wanted = %+v, want it listed with its job's title, checked", w)
	}
	if find(true) != nil {
		t.Fatal("a company looked for just now is not due again")
	}
	ok, err := store.WatchWantedBoard(ctx, pool, w.ID, "greenhouse", token)
	if err != nil || !ok {
		t.Fatalf("watch = %v %v", ok, err)
	}
	var ats string
	var enabled bool
	pool.QueryRow(ctx, `SELECT ats, enabled FROM companies WHERE id = $1`, w.ID).Scan(&ats, &enabled)
	if ats != "greenhouse" || !enabled || find(false) != nil {
		t.Fatalf("after watch: ats %q enabled %v, still wanted %v", ats, enabled, find(false) != nil)
	}
}
