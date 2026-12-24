// Package pipeline implements the fetch-filter-score steps shared by the
// `wera fetch`, `wera pipeline`, and `wera worker` commands.
package pipeline

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"

	"wera/internal/config"
	"wera/internal/metrics"
	"wera/internal/normalize"
	"wera/internal/sources"
	"wera/internal/store"
)

// FetchStats summarizes one fetch pass.
type FetchStats struct {
	CompaniesOK        int
	CompaniesFailed    int
	CompaniesDeferred  int // board down for maintenance; retried later
	CompaniesUnchanged int // answered 304 Not Modified (counted in CompaniesOK)
	JobsSeen           int
	JobsNew            int
	// RetryAt is when deferred companies can be fetched again (zero when
	// nothing was deferred).
	RetryAt time.Time
	// Deferred names the deferred companies.
	Deferred []string
}

// unscheduledRetry is when to retry a board that redirected to a
// maintenance page outside any known window.
const unscheduledRetry = time.Hour

// maintenanceGrace is how long a board can answer with a maintenance page
// before that is a failure like any other. It spans a weekend between
// weekday runs; a board that never comes back is no longer deferred run
// after run (#430).
const maintenanceGrace = 4 * 24 * time.Hour

// unseenAfter closes a posting on a board too large to list whole (see
// sources.ErrTruncatedList) once no listing has shown it for this long:
// it is not known to be closed, but nothing says it is open either.
const unseenAfter = 30 * 24 * time.Hour

// A job system that refuses (sources.ErrRefused) this share of at least
// this many requests is not asked again in the run.
const (
	refusedAfter = 20
	refusedShare = 0.8
)

// answers counts how one job system's boards answered in a run.
type answers struct {
	asked, refused int
	down           bool
}

// noteAnswer counts one board's answer; it logs once when the job system
// is refusing nearly everything.
func (f *Fetcher) noteAnswer(ats string, err error) {
	f.answersMu.Lock()
	defer f.answersMu.Unlock()
	if f.answers == nil {
		f.answers = map[string]*answers{}
	}
	a := f.answers[ats]
	if a == nil {
		a = &answers{}
		f.answers[ats] = a
	}
	a.asked++
	if errors.Is(err, sources.ErrRefused) {
		a.refused++
	}
	if !a.down && a.asked >= refusedAfter && float64(a.refused) >= refusedShare*float64(a.asked) {
		a.down = true
		f.Log.Warn("job system refuses our requests; not asking it again this run", "ats", ats, "asked", a.asked, "refused", a.refused)
	}
}

// refusing reports whether the job system was given up on for this run.
func (f *Fetcher) refusing(ats string) bool {
	f.answersMu.Lock()
	defer f.answersMu.Unlock()
	a := f.answers[ats]
	return a != nil && a.down
}

// skipRefused records a company not asked because its job system is
// refusing everyone: failed like the rest, without a request or a log line.
func (f *Fetcher) skipRefused(ctx context.Context, c config.Company, companyID int64, stats *FetchStats, mu *sync.Mutex) {
	if err := store.UpdateFetchStatus(ctx, f.Pool, companyID, false, "not asked: "+c.ATS+" refused most requests this run"); err != nil {
		f.Log.Error("recording fetch failure failed", "company", c.Name, "err", err.Error())
	}
	mu.Lock()
	stats.CompaniesFailed++
	mu.Unlock()
}

// deferUntil records a company skipped for maintenance until retryAt.
func (s *FetchStats) deferUntil(name string, retryAt time.Time) {
	s.CompaniesDeferred++
	s.Deferred = append(s.Deferred, name)
	if s.RetryAt.IsZero() || retryAt.After(s.RetryAt) {
		s.RetryAt = retryAt
	}
}

// Fetcher coordinates fetching all enabled companies concurrently.
// One company failing (404, bad token, timeout) never fails the run.
type Fetcher struct {
	Pool    *pgxpool.Pool
	Env     *config.Env
	Log     *slog.Logger
	Sources map[string]sources.Source
	Metrics *metrics.Registry // optional

	// DetailBudget overrides detailBudget (zero keeps it).
	DetailBudget time.Duration
	// RetryWaits overrides retryWaits (nil keeps it; tests use short ones).
	RetryWaits []time.Duration
	// Names, when not empty, limits the run to these companies (a catch-up).
	Names       map[string]bool
	detailUntil time.Time // when this run stops requesting details

	answersMu sync.Mutex
	answers   map[string]*answers // by job system
}

// Run fetches every company in the list (all enabled ones when only is
// empty, otherwise the company matching only by name or token), upserts
// their jobs, and closes postings that disappeared. Rule filtering is per
// user and happens afterwards (FilterUser).
func (f *Fetcher) Run(ctx context.Context, companies []config.Company, only string) (*FetchStats, error) {
	ids, err := store.SyncCompanies(ctx, f.Pool, companies)
	if err != nil {
		return nil, fmt.Errorf("sync companies: %w", err)
	}

	var dead map[string]bool
	if only == "" {
		dead, _ = store.DeadCompanies(ctx, f.Pool)
	}
	var todo []config.Company
	skippedDead := 0
	for _, c := range companies {
		if len(f.Names) > 0 && !f.Names[c.Name] {
			continue
		}
		if only != "" {
			if strings.EqualFold(c.Name, only) || c.Token == only {
				todo = append(todo, c)
			}
			continue
		}
		if dead[c.Name] {
			skippedDead++
			continue
		}
		if c.IsEnabled() {
			todo = append(todo, c)
		}
	}
	if skippedDead > 0 {
		f.Log.Info("skipping dead 404 boards", "companies", skippedDead)
	}
	if only != "" && len(todo) == 0 {
		return nil, fmt.Errorf("company %q not found in companies.yaml", only)
	}

	stats := &FetchStats{}
	var mu sync.Mutex
	budget := detailBudget
	if f.DetailBudget != 0 {
		budget = f.DetailBudget
	}
	f.detailUntil = time.Now().Add(budget)

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(f.Env.FetchConcurrency)
	now := time.Now()
	var retry []config.Company
	for _, c := range todo {

		// Known maintenance window: skip without a request.
		if ma, ok := f.Sources[c.ATS].(sources.MaintenanceAware); ok {
			if end, in := ma.MaintenanceUntil(now); in {
				mu.Lock()
				stats.deferUntil(c.Name, end)
				mu.Unlock()
				continue
			}
		}
		g.Go(func() error {
			if f.refusing(c.ATS) {
				f.skipRefused(gctx, c, ids[c.Name], stats, &mu)
				return nil
			}
			if f.fetchCompany(gctx, c, ids[c.Name], stats, &mu, false) {
				mu.Lock()
				retry = append(retry, c)
				mu.Unlock()
			}
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return stats, err
	}
	f.retryTransient(ctx, retry, ids, stats, &mu)
	if f.Metrics != nil {
		f.Metrics.JobsNewTotal.Add(float64(stats.JobsNew))
	}
	if stats.CompaniesUnchanged > 0 {
		f.Log.Info("boards unchanged since last fetch (304)", "companies", stats.CompaniesUnchanged)
	}
	if stats.CompaniesDeferred > 0 {
		f.Log.Info("companies deferred for job board maintenance",
			"companies", stats.CompaniesDeferred, "retry_at", stats.RetryAt.Format(time.RFC3339))
	}
	return stats, nil
}

// fullSweepEvery is how often an IncrementalLister board is listed in full.
const fullSweepEvery = 20 * time.Hour

// maxDetailsPerRun bounds how many new postings of one company a
// detail-per-job source fetches in a run; the rest follow next run.
const maxDetailsPerRun = 250

// detailBudget bounds the time a run spends fetching job details. With
// thousands of boards, the first runs after adding many detail-per-job
// boards (Workday, SmartRecruiters) would otherwise take hours; past the
// budget, boards are still listed (so closed postings close) and their new
// postings are detailed on later runs.
const detailBudget = 45 * time.Minute

// detailConcurrency is the parallel detail requests per company.
const detailConcurrency = 4

// retryWaits are the pauses before each pass over boards that failed for
// a passing reason (rate limit, 5xx, network): a Wi-Fi or DNS drop on the
// home server once failed 550 boards in ten minutes, and Workday refuses
// many requests at random. The last pass records what still fails.
var retryWaits = []time.Duration{2 * time.Minute, 8 * time.Minute}

// retryConcurrency is the parallel fetches in a retry pass: few, since
// these boards already struggled.
const retryConcurrency = 2

// retryTransient fetches the companies again after each of retryWaits,
// until none fails transiently or the waits run out.
func (f *Fetcher) retryTransient(ctx context.Context, retry []config.Company, ids map[string]int64, stats *FetchStats, mu *sync.Mutex) {
	waits := retryWaits
	if f.RetryWaits != nil {
		waits = f.RetryWaits
	}
	for i, wait := range waits {
		if len(retry) == 0 {
			return
		}
		final := i == len(waits)-1
		f.Log.Info("retrying boards that failed for a passing reason", "companies", len(retry), "in", wait.String(), "pass", i+1)
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			// Out of time: record them as failed so the run reports them.
			for _, c := range retry {
				f.recordFailure(context.WithoutCancel(ctx), c, ids[c.Name], ctx.Err(), stats, mu)
			}
			return
		}
		var again []config.Company
		g, gctx := errgroup.WithContext(ctx)
		g.SetLimit(retryConcurrency)
		for _, c := range retry {
			g.Go(func() error {
				if f.fetchCompany(gctx, c, ids[c.Name], stats, mu, final) {
					mu.Lock()
					again = append(again, c)
					mu.Unlock()
				}
				return nil
			})
		}
		_ = g.Wait()
		retry = again
	}
}

// fetchCompany fetches one company end to end and updates stats/log lines.
// Unless final, a failure that may pass (sources.ErrTransient) is neither
// recorded nor counted: it returns true and the caller tries again later.
func (f *Fetcher) fetchCompany(ctx context.Context, c config.Company, companyID int64, stats *FetchStats, mu *sync.Mutex, final bool) (retry bool) {
	src, err := sources.Get(f.Sources, c.ATS)
	if err == nil {
		var listed int
		var seen, newly int
		start := time.Now()
		if cs, ok := src.(sources.ConditionalSource); ok {
			var unchanged bool
			listed, seen, newly, unchanged, err = f.fetchConditional(ctx, c, cs, companyID)
			if err == nil && unchanged {
				if uerr := store.UpdateFetchStatus(ctx, f.Pool, companyID, true, ""); uerr != nil {
					f.Log.Error("recording fetch status failed", "company", c.Name, "err", uerr.Error())
				}
				mu.Lock()
				stats.CompaniesOK++
				stats.CompaniesUnchanged++
				mu.Unlock()
				return
			}
		} else if ds, ok := src.(sources.DetailSource); ok {
			listed, seen, newly, err = f.fetchIncremental(ctx, c, ds, companyID)
		} else {
			var raw []sources.RawJob
			raw, err = src.Fetch(ctx, c.Token)
			listed = len(raw)
			truncated := errors.Is(err, sources.ErrTruncatedList)
			if err == nil || truncated {
				seen, newly, err = f.saveCompanyJobs(ctx, src, companyID, raw, nil, !truncated)
			}
			if err == nil && truncated {
				f.closeLongUnseen(ctx, c, companyID)
			}
		}
		if f.Metrics != nil {
			f.Metrics.FetchDuration.Observe(time.Since(start).Seconds())
		}
		f.noteAnswer(c.ATS, err)
		if err == nil {
			f.Log.Info("company fetched", "company", c.Name, "ats", c.ATS,
				"jobs", listed, "new", newly, "ms", time.Since(start).Milliseconds())
			if f.Metrics != nil {
				f.Metrics.FetchTotal.WithLabelValues(c.Name, "ok").Inc()
			}
			mu.Lock()
			stats.CompaniesOK++
			stats.JobsSeen += seen
			stats.JobsNew += newly
			mu.Unlock()
			return
		}
	}

	// A board down for maintenance is retried later, not a failure.
	if errors.Is(err, sources.ErrUnavailable) && !f.downTooLong(ctx, companyID) {
		f.Log.Info("board down for maintenance; deferred", "company", c.Name, "ats", c.ATS)
		mu.Lock()
		stats.deferUntil(c.Name, time.Now().Add(unscheduledRetry))
		mu.Unlock()
		return
	}

	if !final && errors.Is(err, sources.ErrTransient) && ctx.Err() == nil {
		f.Log.Info("fetch failed for now; retrying later", "company", c.Name, "ats", c.ATS, "err", err.Error())
		return true
	}
	f.recordFailure(ctx, c, companyID, err, stats, mu)
	return false
}

// downTooLong reports whether a board on a maintenance page has not been
// read for maintenanceGrace: down for good, more likely than for repairs.
func (f *Fetcher) downTooLong(ctx context.Context, companyID int64) bool {
	last, err := store.LastReadAt(ctx, f.Pool, companyID)
	return err == nil && !last.IsZero() && time.Since(last) > maintenanceGrace
}

// closeLongUnseen closes a truncated board's postings no listing has shown
// for unseenAfter.
func (f *Fetcher) closeLongUnseen(ctx context.Context, c config.Company, companyID int64) {
	n, err := store.CloseUnseenJobs(ctx, f.Pool, companyID, time.Now().Add(-unseenAfter))
	if err != nil {
		f.Log.Warn("closing long unseen postings failed", "company", c.Name, "err", err)
	} else if n > 0 {
		f.Log.Info("closed postings unseen for a month", "company", c.Name, "jobs", n)
	}
}

const deadBoard404Threshold = 3

// recordFailure logs, counts and stores a failed fetch. Any failure here is
// recorded and never fails the run. Repeated 404s mark the board dead after
// deadBoard404Threshold runs so known-dead tokens stop keeping runs 'partial' (#398).
func (f *Fetcher) recordFailure(ctx context.Context, c config.Company, companyID int64, err error, stats *FetchStats, mu *sync.Mutex) {
	if errors.Is(err, sources.ErrBoardNotFound) {
		dead, closed, rerr := store.RecordBoard404(ctx, f.Pool, companyID, err.Error(), deadBoard404Threshold)
		if rerr != nil {
			f.Log.Error("recording board 404 failed", "company", c.Name, "err", rerr.Error())
		} else if dead {
			f.Log.Warn("board marked dead after repeated 404s", "company", c.Name, "ats", c.ATS, "closed_jobs", closed)
			return
		}
	}
	f.Log.Warn("fetch failed", "company", c.Name, "ats", c.ATS, "err", err.Error())
	if f.Metrics != nil {
		f.Metrics.FetchTotal.WithLabelValues(c.Name, "error").Inc()
	}
	if !errors.Is(err, sources.ErrBoardNotFound) {
		if uerr := store.UpdateFetchStatus(ctx, f.Pool, companyID, false, err.Error()); uerr != nil {
			f.Log.Error("recording fetch failure failed", "company", c.Name, "err", uerr.Error())
		}
	}
	mu.Lock()
	stats.CompaniesFailed++
	mu.Unlock()
}

// fetchConditional fetches a board with the ETag of its last successful
// fetch. A 304 means nothing changed: no download, no writes (unchanged =
// true). Otherwise the jobs are saved and only then the new ETag stored,
// so a failed save never hides changes from the next run.
func (f *Fetcher) fetchConditional(ctx context.Context, c config.Company, src sources.ConditionalSource, companyID int64) (listed, seen, newly int, unchanged bool, err error) {
	etag, err := store.CompanyETag(ctx, f.Pool, companyID)
	if err != nil {
		return 0, 0, 0, false, err
	}
	raw, newETag, err := src.FetchIfChanged(ctx, c.Token, etag)
	if errors.Is(err, sources.ErrNotModified) {
		return 0, 0, 0, true, nil
	}
	if err != nil {
		return 0, 0, 0, false, err
	}
	seen, newly, err = f.saveCompanyJobs(ctx, src, companyID, raw, nil, true)
	if err != nil {
		return len(raw), seen, newly, false, err
	}
	if err := store.SetCompanyETag(ctx, f.Pool, companyID, newETag); err != nil {
		f.Log.Warn("storing etag failed", "company", c.Name, "err", err)
	}
	return len(raw), seen, newly, false, nil
}

// fetchIncremental lists a detail-per-job board, fetches details for up to
// maxDetailsPerRun postings it has not stored yet, saves those, and marks
// the already-stored ones as still listed. A posting whose detail request
// fails is skipped this run (and retried next run) without failing the
// company.
func (f *Fetcher) fetchIncremental(ctx context.Context, c config.Company, src sources.DetailSource, companyID int64) (listed, seen, newly int, err error) {
	known, err := store.KnownExtIDs(ctx, f.Pool, companyID)
	if err != nil {
		return 0, 0, 0, err
	}
	// Boards that can list just their new postings do so on most runs;
	// a full sweep (which detects closed postings) runs once a day.
	var jobs []sources.RawJob
	complete := true
	closeMissing := true // false after a sweep that could not see the whole board
	il, incremental := src.(sources.IncrementalLister)
	if incremental {
		last, lerr := store.LastFullFetch(ctx, f.Pool, companyID)
		if lerr != nil {
			return 0, 0, 0, lerr
		}
		incremental = time.Since(last) < fullSweepEvery
	}
	if incremental {
		jobs, complete, err = il.ListNew(ctx, c.Token, known)
	} else {
		jobs, err = src.List(ctx, c.Token)
		if errors.Is(err, sources.ErrPartialList) {
			// Save what was listed, but close nothing on a sweep with
			// pages missing, and sweep again next run.
			f.Log.Warn("full sweep missed pages; not closing postings", "company", c.Name, "listed", len(jobs), "err", err)
			complete, err = false, nil
		}
		if errors.Is(err, sources.ErrTruncatedList) {
			// The newest postings were all listed; older ones past the
			// cap may still be open, so close nothing.
			f.Log.Info("board larger than a sweep lists; not closing postings", "company", c.Name, "listed", len(jobs))
			closeMissing, err = false, nil
		}
	}
	if err != nil {
		return 0, 0, 0, err
	}
	limit := maxDetailsPerRun
	if dl, ok := src.(sources.DetailLimiter); ok {
		limit = dl.MaxDetailsPerRun()
	}
	if !f.detailUntil.IsZero() && time.Now().After(f.detailUntil) {
		limit = 0
	}
	var fresh []sources.RawJob
	var stillListed, allIDs []string
	capped := false // new postings left for a later run
	for _, j := range jobs {
		allIDs = append(allIDs, j.ExtID)
		switch {
		case known[j.ExtID]:
			stillListed = append(stillListed, j.ExtID)
		case len(fresh) < limit:
			fresh = append(fresh, j)
		default:
			capped = true
		}
	}

	var mu sync.Mutex
	var detailed []sources.RawJob
	failed, gone := 0, 0 // gone: of the failed, the postings that answer 404
	var firstErr error   // of the failed, one that is not a 404 where there is one
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(detailConcurrency)
	for i := range fresh {
		j := fresh[i]
		g.Go(func() error {
			if derr := src.Detail(gctx, c.Token, &j); derr != nil {
				mu.Lock()
				failed++
				missing := errors.Is(derr, sources.ErrBoardNotFound)
				if missing {
					gone++
				}
				if firstErr == nil || (!missing && errors.Is(firstErr, sources.ErrBoardNotFound)) {
					firstErr = fmt.Errorf("%s: %w", j.ExtID, derr)
				}
				mu.Unlock()
				return nil // skipped and retried next run, not fatal
			}
			mu.Lock()
			detailed = append(detailed, j)
			mu.Unlock()
			return nil
		})
	}
	_ = g.Wait()
	if ctx.Err() != nil {
		return len(jobs), 0, 0, ctx.Err()
	}
	if failed > 0 {
		f.Log.Warn("some job details failed; retrying next run", "company", c.Name, "failed", failed, "first_err", firstErr)
	}
	// The listing was read: the postings it shows are open, whatever became
	// of the new ones' own pages.
	if err := store.TouchJobs(ctx, f.Pool, companyID, stillListed); err != nil {
		return len(jobs), 0, 0, err
	}
	// New postings that are all gone already (404) say nothing about the
	// board: only an error of another kind fails it.
	if len(fresh) > 0 && len(detailed) == 0 && gone < failed {
		return len(jobs), 0, 0, fmt.Errorf("all %d job detail requests failed: %w", len(fresh), firstErr)
	}

	if !complete || !closeMissing {
		allIDs = nil // a partial or truncated listing must not close anything
	}
	seen, newly, err = f.saveCompanyJobs(ctx, src, companyID, detailed, allIDs, complete && closeMissing)
	if err == nil && !closeMissing {
		f.closeLongUnseen(ctx, c, companyID)
	}
	// A sweep that left new postings for later is not recorded: the next
	// run's incremental listing stops at the first page it already knows,
	// so the rest would wait for the next full sweep, 20 hours away.
	if err == nil && complete && !capped {
		if merr := store.MarkFullFetch(ctx, f.Pool, companyID); merr != nil {
			f.Log.Warn("recording full sweep failed", "company", c.Name, "err", merr)
		}
	}
	return len(jobs), seen + len(stillListed), newly, err
}

// saveCompanyJobs upserts the fetched postings, closes postings that
// disappeared (when closeMissing; only after a complete listing), and
// marks the fetch as successful. openIDs lists every posting still on the
// board (nil = exactly the saved ones). It returns
// the number of jobs seen and newly inserted.
func (f *Fetcher) saveCompanyJobs(ctx context.Context, src sources.Source, companyID int64, raw []sources.RawJob, openIDs []string, closeMissing bool) (seen, newly int, err error) {
	inputs := make([]store.JobInput, 0, len(raw))
	collectIDs := openIDs == nil
	for _, rj := range raw {
		if collectIDs {
			openIDs = append(openIDs, rj.ExtID)
		}
		// One posting Postgres refuses would fail the company's whole batch.
		title, location, desc := normalize.Text(rj.Title), normalize.Text(rj.LocationRaw), normalize.Text(rj.DescriptionText)
		inputs = append(inputs, store.JobInput{
			CompanyID:   companyID,
			Source:      src.Name(),
			ExtID:       rj.ExtID,
			Title:       title,
			LocationRaw: location,
			IsRemote:    rj.IsRemote,
			URL:         normalize.Text(rj.URL),
			Department:  normalize.Text(rj.Department),
			Description: desc,
			ContentHash: normalize.ContentHash(title, location, desc),
			PostedAt:    rj.PostedAt,
		})
	}
	seen, newly, err = store.SaveJobs(ctx, f.Pool, inputs)
	if err != nil {
		return seen, newly, fmt.Errorf("save jobs: %w", err)
	}
	// After a partial listing, postings not listed may still be open.
	if closeMissing {
		if _, err := store.CloseMissingJobs(ctx, f.Pool, companyID, openIDs); err != nil {
			return seen, newly, fmt.Errorf("close missing: %w", err)
		}
	}
	if err := store.UpdateFetchStatus(ctx, f.Pool, companyID, true, ""); err != nil {
		return seen, newly, fmt.Errorf("update status: %w", err)
	}
	return seen, newly, nil
}
