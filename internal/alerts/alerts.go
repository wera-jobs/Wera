// Package alerts watches the service for the admin (wera-admin#82, #87).
// Every five minutes Check looks for problems; each one stays an open
// row in admin_alerts until it goes away. New urgent and normal problems,
// urgent ones still open after six hours, urgent ones that cleared, and a
// daily summary go to the admins' phones by Web Push and ntfy. Messages
// carry counts and page links only, never a user's name, email or words.
package alerts

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"wera/internal/store"
)

// Levels. Urgent wakes the phone; normal is an ordinary notification;
// info only shows in the console.
const (
	Urgent = "urgent"
	Normal = "normal"
	Info   = "info"
)

// Alert is one problem.
type Alert struct {
	Key    string `json:"key"`
	Level  string `json:"level"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Link   string `json:"link"` // a console page, e.g. "/runs"
}

// Config is what the checks need to know about the deployment.
type Config struct {
	MonthlyCapUSD float64
	EmailOn       bool
	EmbedURL      string                          // the embeddings API base, e.g. http://wera-embed/v1
	PublicHealth  string                          // the public site's health URL, checked from outside
	TypstOK       func() bool                     // PDFs can be made
	NextRun       func(after time.Time) time.Time // when the run after one started at `after` is due
}

// Checker finds the current problems.
type Checker struct {
	Pool *pgxpool.Pool
	Cfg  Config
	HTTP *http.Client
	Log  *slog.Logger

	// Consecutive failed checks: one slow answer is not an outage.
	publicFails, embedFails int
}

// Check returns every current problem. A check that fails to run is
// reported in the error; the others still count.
func (c *Checker) Check(ctx context.Context, now time.Time) ([]Alert, error) {
	var out []Alert
	var errs []error
	add := func(a ...Alert) { out = append(out, a...) }
	for _, check := range []func(context.Context, time.Time) ([]Alert, error){
		c.errorRate, c.overview, c.runs, c.backups, c.liveTest, c.reports,
	} {
		a, err := check(ctx, now)
		add(a...)
		if err != nil {
			errs = append(errs, err)
		}
	}
	add(c.services(ctx)...)
	sort.SliceStable(out, func(i, j int) bool { return rank(out[i].Level) < rank(out[j].Level) })
	return out, errors.Join(errs...)
}

func rank(level string) int {
	switch level {
	case Urgent:
		return 0
	case Normal:
		return 1
	}
	return 2
}

// errorRate: server errors over the last 10 minutes and today.
func (c *Checker) errorRate(ctx context.Context, _ time.Time) ([]Alert, error) {
	var out []Alert
	var reqs, errs int64
	if err := c.Pool.QueryRow(ctx, `SELECT coalesce(sum(requests), 0), coalesce(sum(errors_5xx), 0)
		FROM api_minutes WHERE minute > now() - interval '10 minutes'`).Scan(&reqs, &errs); err != nil {
		return nil, fmt.Errorf("error rate: %w", err)
	}
	if reqs >= 20 && errs*20 > reqs {
		out = append(out, Alert{Key: "api-5xx-burst", Level: Urgent, Title: "The API is failing requests",
			Detail: fmt.Sprintf("%d of %d requests in the last 10 minutes were server errors.", errs, reqs), Link: "/traffic"})
	}
	if err := c.Pool.QueryRow(ctx, `SELECT coalesce(sum(requests), 0), coalesce(sum(errors_5xx), 0)
		FROM api_requests_daily WHERE day = (now() AT TIME ZONE 'UTC')::date`).Scan(&reqs, &errs); err != nil {
		return out, fmt.Errorf("error rate today: %w", err)
	}
	if reqs >= 100 && errs*100 > reqs {
		out = append(out, Alert{Key: "api-5xx-today", Level: Normal, Title: "Server errors above 1% today",
			Detail: fmt.Sprintf("%d of %d requests today (UTC).", errs, reqs), Link: "/traffic"})
	}
	return out, nil
}

// overview: spend, email, companies and community from the admin overview.
func (c *Checker) overview(ctx context.Context, _ time.Time) ([]Alert, error) {
	o, err := store.AdminOverview(ctx, c.Pool)
	if err != nil {
		return nil, fmt.Errorf("overview: %w", err)
	}
	var out []Alert
	if limit := c.Cfg.MonthlyCapUSD; limit > 0 {
		spent := fmt.Sprintf("$%.2f of the $%.0f monthly cap spent.", o.MonthSpendUSD, limit)
		switch {
		case o.MonthSpendUSD >= limit:
			out = append(out, Alert{Key: "spend-cap", Level: Urgent, Title: "AI spend reached the monthly cap",
				Detail: spent + " Scoring and drafting stop until the cap is raised or the month ends.", Link: "/usage"})
		case o.MonthSpendUSD >= 0.8*limit:
			out = append(out, Alert{Key: "spend-80", Level: Normal, Title: "AI spend is at 80% of the cap", Detail: spent, Link: "/usage"})
		}
	}
	if !c.Cfg.EmailOn {
		out = append(out, Alert{Key: "email-off", Level: Normal, Title: "Email is off",
			Detail: "MAIL_PROVIDER is not set: no confirmation, reset or digest emails go out.", Link: "/email"})
	}
	var failed int64
	if err := c.Pool.QueryRow(ctx, `SELECT count(*) FROM email_outbox WHERE status = 'failed' AND created_at > now() - interval '24 hours'`).Scan(&failed); err != nil {
		return out, fmt.Errorf("email failures: %w", err)
	}
	if failed > 0 {
		out = append(out, Alert{Key: "email-failed", Level: Normal, Title: plural(failed, "email") + " failed to send today", Link: "/email"})
	}
	if o.CompaniesFailed > 0 {
		out = append(out, Alert{Key: "companies-failing", Level: Info, Title: plural(o.CompaniesFailed, "company") + " failing their fetch", Link: "/companies"})
	}
	failing, err := store.FailingSources(ctx, c.Pool)
	if err != nil {
		return out, err
	}
	for _, s := range failing {
		out = append(out, Alert{Key: "source-failing:" + s.ATS, Level: Normal, Title: fmt.Sprintf("Most %s boards are failing", s.ATS),
			Detail: fmt.Sprintf("%d of %d failed their last fetch: the job system may be refusing us or down.", s.Failed, s.Boards), Link: "/companies"})
	}
	if o.ContentHidden > 0 {
		out = append(out, Alert{Key: "content-hidden", Level: Info, Title: plural(o.ContentHidden, "community item") + " hidden for review", Link: "/content"})
	}
	return out, nil
}

// runs: the pipeline failing, or not running.
func (c *Checker) runs(ctx context.Context, now time.Time) ([]Alert, error) {
	rows, err := c.Pool.Query(ctx, `SELECT status FROM runs WHERE status <> 'running' ORDER BY id DESC LIMIT 2`)
	if err != nil {
		return nil, fmt.Errorf("runs: %w", err)
	}
	statuses, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("runs: %w", err)
	}
	var out []Alert
	switch {
	case len(statuses) == 2 && statuses[0] == "failed" && statuses[1] == "failed":
		out = append(out, Alert{Key: "runs-failed", Level: Urgent, Title: "The pipeline failed twice in a row",
			Detail: "No new jobs or scores until it runs again.", Link: "/runs"})
	case len(statuses) > 0 && statuses[0] == "failed":
		out = append(out, Alert{Key: "run-failed", Level: Info, Title: "The last pipeline run failed", Link: "/runs"})
	}
	var last *time.Time
	if err := c.Pool.QueryRow(ctx, `SELECT max(started_at) FROM runs WHERE status IN ('ok', 'partial')`).Scan(&last); err != nil {
		return out, fmt.Errorf("last run: %w", err)
	}
	if last != nil && c.Cfg.NextRun != nil {
		if due := c.Cfg.NextRun(*last); now.After(due.Add(2 * time.Hour)) {
			out = append(out, Alert{Key: "runs-stale", Level: Normal, Title: "The pipeline has not run on time",
				Detail: "The last good run started " + ago(now, *last) + ". Is the worker up?", Link: "/runs"})
		}
	}
	return out, nil
}

// backups: the newest database backup's age, and whether it left this PC.
func (c *Checker) backups(ctx context.Context, now time.Time) ([]Alert, error) {
	var at time.Time
	var offsite bool
	err := c.Pool.QueryRow(ctx, `SELECT at, offsite FROM backup_runs ORDER BY at DESC LIMIT 1`).Scan(&at, &offsite)
	if errors.Is(err, pgx.ErrNoRows) {
		return []Alert{{Key: "backup-none", Level: Normal, Title: "No database backup recorded",
			Detail: "deploy/home/backup.sh records each backup; the daily one runs at 03:30."}}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("backups: %w", err)
	}
	var out []Alert
	age := now.Sub(at)
	switch {
	case age > 36*time.Hour:
		out = append(out, Alert{Key: "backup-missing", Level: Urgent, Title: "No database backup for " + hours(age),
			Detail: "The daily backup has not run. Check ~/wera-backups/backup.log."})
	case age > 26*time.Hour:
		out = append(out, Alert{Key: "backup-late", Level: Normal, Title: "Last night's database backup is missing",
			Detail: "The newest backup is " + hours(age) + " old. Check ~/wera-backups/backup.log."})
	}
	if !offsite {
		out = append(out, Alert{Key: "backup-offsite", Level: Normal, Title: "Backups are only on this PC",
			Detail: "Set BACKUP_S3_URI so a disk failure does not lose the data."})
	}
	return out, nil
}

// liveTest: the extension's nightly Autofill test on real postings.
func (c *Checker) liveTest(ctx context.Context, now time.Time) ([]Alert, error) {
	rows, err := c.Pool.Query(ctx, `SELECT ran_on, system, postings, failed, required, required_filled
		FROM live_test_results WHERE ran_on > current_date - 10 ORDER BY ran_on DESC`)
	if err != nil {
		return nil, fmt.Errorf("live test: %w", err)
	}
	type night struct {
		day                               time.Time
		system                            string
		postings, failed, required, reqOK int
	}
	nights, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (night, error) {
		var n night
		err := r.Scan(&n.day, &n.system, &n.postings, &n.failed, &n.required, &n.reqOK)
		return n, err
	})
	if err != nil {
		return nil, fmt.Errorf("live test: %w", err)
	}
	var out []Alert
	if len(nights) == 0 {
		return nil, nil
	}
	latest := nights[0].day
	if now.Sub(latest) > 60*time.Hour {
		out = append(out, Alert{Key: "livetest-stale", Level: Normal, Title: "The nightly live test has not run",
			Detail: "The last night recorded is " + latest.Format("Jan 2") + ". Check ~/wera-live-test/nightly.log.", Link: "/quality"})
	}
	history := map[string][]float64{}
	for _, n := range nights[1:] {
		if !n.day.Equal(latest) && n.required > 0 && len(history[n.system]) < 7 {
			history[n.system] = append(history[n.system], float64(n.reqOK)/float64(n.required))
		}
	}
	for _, n := range nights {
		if !n.day.Equal(latest) {
			break
		}
		if n.postings > 0 && n.failed*4 >= n.postings {
			out = append(out, Alert{Key: "livetest-failed:" + n.system, Level: Normal,
				Title:  fmt.Sprintf("Live test: %d of %d %s postings failed", n.failed, n.postings, n.system),
				Detail: "Autofill did not run on them on " + n.day.Format("Jan 2") + ".", Link: "/quality"})
		}
		if h := history[n.system]; len(h) >= 3 && n.required > 0 {
			share, med := float64(n.reqOK)/float64(n.required), median(h)
			if med-share > 0.10 {
				out = append(out, Alert{Key: "livetest-drop:" + n.system, Level: Normal,
					Title:  fmt.Sprintf("Live test: %s required fields filled fell to %.0f%%", n.system, share*100),
					Detail: fmt.Sprintf("The usual is %.0f%% (median of the nights before).", med*100), Link: "/quality"})
			}
		}
	}
	return out, nil
}

// reports: each problem report from the last week, until resolved.
func (c *Checker) reports(ctx context.Context, _ time.Time) ([]Alert, error) {
	rows, err := c.Pool.Query(ctx, `SELECT id FROM problem_reports WHERE resolved_at IS NULL AND created_at > now() - interval '7 days' ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("reports: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, fmt.Errorf("reports: %w", err)
	}
	var out []Alert
	for _, id := range ids {
		out = append(out, Alert{Key: fmt.Sprintf("report:%d", id), Level: Normal, Title: fmt.Sprintf("New problem report #%d", id), Link: "/reports"})
	}
	return out, nil
}

// services: the public site from outside, embeddings, and typst.
func (c *Checker) services(ctx context.Context) []Alert {
	var out []Alert
	if c.Cfg.PublicHealth != "" {
		if c.get(ctx, c.Cfg.PublicHealth) {
			c.publicFails = 0
		} else {
			c.publicFails++
		}
		if c.publicFails >= 2 {
			out = append(out, Alert{Key: "public-down", Level: Urgent, Title: "The public site is unreachable",
				Detail: c.Cfg.PublicHealth + " failed twice in a row from this server. The tunnel or the Wi-Fi may be down."})
		}
	}
	if c.Cfg.EmbedURL != "" {
		if c.get(ctx, strings.TrimSuffix(strings.TrimRight(c.Cfg.EmbedURL, "/"), "/v1")+"/health") {
			c.embedFails = 0
		} else {
			c.embedFails++
		}
		if c.embedFails >= 2 {
			out = append(out, Alert{Key: "embed-down", Level: Normal, Title: "The embeddings service is not answering",
				Detail: "New users get no matches until wera-embed is back."})
		}
	}
	if c.Cfg.TypstOK != nil && !c.Cfg.TypstOK() {
		out = append(out, Alert{Key: "typst-missing", Level: Normal, Title: "PDFs cannot be made",
			Detail: "typst is not installed on the API server: resume and cover letter PDFs fail."})
	}
	return out
}

func (c *Checker) get(ctx context.Context, url string) bool {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	res.Body.Close()
	return res.StatusCode < 300
}

func median(v []float64) float64 {
	s := slices.Clone(v)
	slices.Sort(s)
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}

func plural(n int64, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	if strings.HasSuffix(noun, "y") {
		return fmt.Sprintf("%d %sies", n, strings.TrimSuffix(noun, "y"))
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

func hours(d time.Duration) string { return fmt.Sprintf("%d hours", int(d.Hours())) }

func ago(now, t time.Time) string {
	d := now.Sub(t)
	if d < 48*time.Hour {
		return hours(d) + " ago"
	}
	return fmt.Sprintf("%d days ago", int(d.Hours()/24))
}
