package alerts

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"wera/internal/testutil"
)

// One problem is one notification: sent when it opens, again only while
// urgent every six hours, and a closing note when an urgent one clears.
func TestSyncOpensRepeatsAndResolves(t *testing.T) {
	pool := testutil.Pool(t)
	ctx := context.Background()
	wipe := func() { pool.Exec(ctx, `DELETE FROM admin_alerts WHERE key LIKE 'test-%'`) }
	wipe()
	t.Cleanup(wipe)
	// Other tests' alerts would be resolved by a sync that does not list them.
	keep := func(found ...Alert) []Alert {
		rows, _ := pool.Query(ctx, `SELECT key, level, title FROM admin_alerts WHERE resolved_at IS NULL AND key NOT LIKE 'test-%'`)
		for rows.Next() {
			var a Alert
			rows.Scan(&a.Key, &a.Level, &a.Title)
			found = append(found, a)
		}
		rows.Close()
		return found
	}
	titles := func(ms []Message) string {
		var s []string
		for _, m := range ms {
			if strings.HasPrefix(m.Tag, "test-") {
				s = append(s, m.Title)
			}
		}
		return strings.Join(s, "|")
	}
	now := time.Now()
	down := Alert{Key: "test-down", Level: Urgent, Title: "Down"}
	late := Alert{Key: "test-late", Level: Normal, Title: "Late"}
	quiet := Alert{Key: "test-quiet", Level: Info, Title: "Quiet"}

	steps := []struct {
		at    time.Duration
		found []Alert
		want  string
	}{
		{0, []Alert{down, late, quiet}, "Down|Late"},
		{5 * time.Minute, []Alert{down, late, quiet}, ""},
		{6*time.Hour + time.Minute, []Alert{down, late}, "Still: Down"},
		{7 * time.Hour, []Alert{late}, "Resolved: Down"},
		{8 * time.Hour, nil, ""},
		{9 * time.Hour, []Alert{late}, "Late"},
	}
	for i, s := range steps {
		msgs, err := Sync(ctx, pool, keep(s.found...), now.Add(s.at))
		if err != nil {
			t.Fatal(err)
		}
		if got := titles(msgs); got != s.want {
			t.Errorf("step %d: sent %q, want %q", i, got, s.want)
		}
	}
	open, recent, err := List(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	var o, r int
	for _, a := range open {
		if strings.HasPrefix(a.Key, "test-") {
			o++
		}
	}
	for _, a := range recent {
		if strings.HasPrefix(a.Key, "test-") {
			r++
		}
	}
	if o != 1 || r != 3 {
		t.Errorf("open %d (want 1), recently closed %d (want 3)", o, r)
	}
}

// The checks run against a real schema, and the outside checks need two
// failures in a row.
func TestCheckRuns(t *testing.T) {
	pool := testutil.Pool(t)
	ctx := context.Background()
	var mu sync.Mutex
	up := true
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if !up {
			w.WriteHeader(http.StatusBadGateway)
		}
	}))
	t.Cleanup(site.Close)
	c := &Checker{Pool: pool, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Cfg: Config{
		MonthlyCapUSD: 0.000001, EmailOn: false, PublicHealth: site.URL + "/healthz",
		TypstOK: func() bool { return false }, NextRun: func(t time.Time) time.Time { return t.Add(30 * time.Minute) },
	}}
	has := func(found []Alert, key string) bool {
		for _, a := range found {
			if a.Key == key {
				return true
			}
		}
		return false
	}
	found, err := c.Check(ctx, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"email-off", "typst-missing"} {
		if !has(found, key) {
			t.Errorf("missing %s in %+v", key, found)
		}
	}
	if has(found, "public-down") {
		t.Error("public-down while the site is up")
	}
	mu.Lock()
	up = false
	mu.Unlock()
	found, _ = c.Check(ctx, time.Now())
	if has(found, "public-down") {
		t.Error("public-down after one failure")
	}
	found, _ = c.Check(ctx, time.Now())
	if !has(found, "public-down") {
		t.Error("public-down missing after two failures")
	}
	if found[0].Level != Urgent {
		t.Errorf("urgent alerts come first: %+v", found[0])
	}
}

func TestMedianAndPlural(t *testing.T) {
	if median([]float64{0.9, 0.1, 0.5}) != 0.5 || median([]float64{1, 3}) != 2 {
		t.Error("median")
	}
	if plural(1, "company") != "1 company" || plural(3, "company") != "3 companies" || plural(2, "email") != "2 emails" {
		t.Error("plural")
	}
}
