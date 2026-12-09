// Package workday implements a DetailSource for Workday career sites,
// using the same public JSON endpoints ("cxs") the career site itself
// calls. The token is "tenant.wdN/site", e.g. "nvidia.wd5/NVIDIAExternalCareerSite"
// for https://nvidia.wd5.myworkdayjobs.com/NVIDIAExternalCareerSite.
package workday

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"wera/internal/normalize"
	"wera/internal/sources"
)

const (
	name     = "workday"
	pageSize = 20 // the most Workday returns per page
	// maxListed bounds how many postings an incremental run lists per
	// company (Workday sorts newest first, so new ones come first).
	maxListed = 400
	// maxSwept bounds a full sweep, which decides what closed. At 400, a
	// third of boards were cut off and their older postings closed while
	// still open (Wells Fargo closed 3,652 in a month). A board larger
	// than this is listed up to it and reported as truncated.
	maxSwept = 2000
	// maxDetails bounds new postings detailed per company per run, so a
	// first fill spreads over a few runs.
	maxDetails = 60
)

// throttle is shared by every Workday site: they sit behind the same
// infrastructure, which starts answering 429/500 or a maintenance page
// when a client bursts across many tenants at once.
var throttle = sources.NewThrottle(4, 150*time.Millisecond)

// Adapter fetches jobs from Workday career sites.
type Adapter struct {
	http    *sources.HTTP
	baseURL string // tests only: replaces https://<tenant>.<wdN>.myworkdayjobs.com
	// tries and retryDelay: how often a refused request is tried and the
	// first wait between tries (doubling). See call.
	tries      int
	retryDelay time.Duration
}

// New returns a Workday adapter using the shared HTTP client. Workday's
// edge refuses (429) a large share of requests from server clients
// whatever their rate (wd3 refused 88% of companies in a December 2026
// run), and each refusal is independent, so a refused request is tried
// again, patiently. The client itself makes one attempt per request: the
// waits happen in call, outside the shared throttle, so a board waiting
// out refusals never holds one of the few Workday slots. (Waiting inside
// it, in 0.46, held the slots for up to half a minute a page and runs
// took five hours or more instead of two and a half.)
func New(h *sources.HTTP) *Adapter {
	once := *h
	once.MaxRetries = 0
	return &Adapter{http: &once, tries: workdayTries, retryDelay: workdayRetryDelay}
}

const (
	// workdayTries and workdayRetryDelay: 5 tries, waiting 1, 2, 4 and 8 s
	// (plus jitter) between them, with no Workday slot held meanwhile.
	workdayTries      = 5
	workdayRetryDelay = time.Second
)

// call runs one Workday request under the shared throttle, trying a
// request refused for a passing reason (429, 5xx, a dropped connection)
// again after a wait spent outside the throttle.
func (a *Adapter) call(ctx context.Context, do func() error) error {
	delay := a.retryDelay
	for try := 1; ; try++ {
		err := throttle.Do(ctx, do)
		if err == nil || try >= a.tries || !errors.Is(err, sources.ErrTransient) {
			return err
		}
		wait := delay + time.Duration(rand.Int63n(int64(delay/2)+1)) //nolint:gosec // jitter, not security
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return ctx.Err()
		}
		delay *= 2
	}
}

// NewWithBaseURL is New with a fixed host (used by tests).
func NewWithBaseURL(h *sources.HTTP, baseURL string) *Adapter {
	return &Adapter{http: h, baseURL: strings.TrimRight(baseURL, "/")}
}

// Name implements sources.Source.
func (a *Adapter) Name() string { return name }

// pacific is where Workday schedules its weekly maintenance.
var pacific = mustLoad("America/Los_Angeles")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// MaintenanceUntil implements sources.MaintenanceAware: Workday's weekly
// maintenance runs Friday 11 p.m. to Saturday 3 a.m. Pacific, when every
// career site redirects to a maintenance page.
func (a *Adapter) MaintenanceUntil(now time.Time) (time.Time, bool) {
	t := now.In(pacific)
	y, m, d := t.Date()
	switch {
	case t.Weekday() == time.Friday && t.Hour() >= 23:
		return time.Date(y, m, d+1, 3, 0, 0, 0, pacific), true
	case t.Weekday() == time.Saturday && t.Hour() < 3:
		return time.Date(y, m, d, 3, 0, 0, 0, pacific), true
	}
	return time.Time{}, false
}

// MaxDetailsPerRun implements sources.DetailLimiter.
func (a *Adapter) MaxDetailsPerRun() int { return maxDetails }

// site is a parsed token.
type site struct {
	host, tenant, name string
}

func parseToken(token string) (site, error) {
	hostPart, siteName, ok := strings.Cut(token, "/")
	tenant, _, dotted := strings.Cut(hostPart, ".")
	if !ok || !dotted || tenant == "" || siteName == "" {
		return site{}, fmt.Errorf("workday token %q: want tenant.wdN/site", token)
	}
	return site{host: "https://" + hostPart + ".myworkdayjobs.com", tenant: tenant, name: siteName}, nil
}

// apiBase is the cxs endpoint root for a site.
func (a *Adapter) apiBase(s site) string {
	host := s.host
	if a.baseURL != "" {
		host = a.baseURL
	}
	return fmt.Sprintf("%s/wday/cxs/%s/%s", host, s.tenant, s.name)
}

type searchRequest struct {
	AppliedFacets map[string]any `json:"appliedFacets"`
	Limit         int            `json:"limit"`
	Offset        int            `json:"offset"`
	SearchText    string         `json:"searchText"`
}

type searchResponse struct {
	Total       int `json:"total"`
	JobPostings []struct {
		Title         string `json:"title"`
		ExternalPath  string `json:"externalPath"`
		LocationsText string `json:"locationsText"`
	} `json:"jobPostings"`
}

// pageConcurrency is how many result pages are requested at once.
const pageConcurrency = 4

// List implements sources.DetailSource: the newest postings, up to
// maxSwept (wrapping ErrTruncatedList when the board has more). The first page gives the total; the rest are fetched
// pageConcurrency at a time.
func (a *Adapter) List(ctx context.Context, token string) ([]sources.RawJob, error) {
	s, err := parseToken(token)
	if err != nil {
		return nil, err
	}
	page := func(ctx context.Context, offset int) (searchResponse, error) {
		var resp searchResponse
		req := searchRequest{AppliedFacets: map[string]any{}, Limit: pageSize, Offset: offset}
		err := a.call(ctx, func() error {
			return a.http.PostJSON(ctx, a.apiBase(s)+"/jobs", req, &resp)
		})
		return resp, err
	}
	first, err := page(ctx, 0)
	if err != nil {
		return nil, err
	}
	pages := []searchResponse{first}
	var partial error
	if limit := min(first.Total, maxSwept); limit > pageSize {
		rest := make([]searchResponse, (limit-1)/pageSize)
		errs := make([]error, len(rest))
		g, gctx := errgroup.WithContext(ctx)
		g.SetLimit(pageConcurrency)
		for i := range rest {
			g.Go(func() error {
				// A failed deep page drops only that page, and the
				// listing is then reported as partial.
				rest[i], errs[i] = page(gctx, (i+1)*pageSize)
				return nil
			})
		}
		_ = g.Wait()
		pages = append(pages, rest...)
		partial = errors.Join(errs...)
	}

	var jobs []sources.RawJob
	seen := map[string]bool{}
	for _, resp := range pages {
		for _, p := range resp.JobPostings {
			if p.ExternalPath == "" || seen[p.ExternalPath] {
				continue
			}
			seen[p.ExternalPath] = true
			jobs = append(jobs, sources.RawJob{
				ExtID:       p.ExternalPath,
				Title:       strings.TrimSpace(p.Title),
				LocationRaw: p.LocationsText,
				URL:         s.host + "/" + s.name + p.ExternalPath,
			})
		}
	}
	if err := ctx.Err(); err != nil {
		return jobs, err
	}
	if partial != nil {
		return jobs, fmt.Errorf("%w: %w", sources.ErrPartialList, partial)
	}
	if first.Total > maxSwept {
		return jobs, fmt.Errorf("%w: %d of %d postings", sources.ErrTruncatedList, len(jobs), first.Total)
	}
	return jobs, nil
}

// ListNew implements sources.IncrementalLister: pages newest first and
// stops after the first page with no unknown posting, so a run on a
// quiet board costs one or two requests instead of twenty.
func (a *Adapter) ListNew(ctx context.Context, token string, known map[string]bool) ([]sources.RawJob, bool, error) {
	s, err := parseToken(token)
	if err != nil {
		return nil, false, err
	}
	var jobs []sources.RawJob
	seen := map[string]bool{}
	for offset := 0; offset < maxListed; offset += pageSize {
		var resp searchResponse
		req := searchRequest{AppliedFacets: map[string]any{}, Limit: pageSize, Offset: offset}
		if err := a.call(ctx, func() error {
			return a.http.PostJSON(ctx, a.apiBase(s)+"/jobs", req, &resp)
		}); err != nil {
			if len(jobs) > 0 && !errors.Is(err, sources.ErrUnavailable) {
				return jobs, false, nil // keep what was listed
			}
			return nil, false, err
		}
		unknown := 0
		for _, p := range resp.JobPostings {
			if p.ExternalPath == "" || seen[p.ExternalPath] {
				continue
			}
			seen[p.ExternalPath] = true
			if !known[p.ExternalPath] {
				unknown++
			}
			jobs = append(jobs, sources.RawJob{
				ExtID:       p.ExternalPath,
				Title:       strings.TrimSpace(p.Title),
				LocationRaw: p.LocationsText,
				URL:         s.host + "/" + s.name + p.ExternalPath,
			})
		}
		if len(resp.JobPostings) < pageSize {
			return jobs, true, nil // reached the end of the board
		}
		if unknown == 0 {
			return jobs, false, nil
		}
	}
	return jobs, false, nil
}

type detailResponse struct {
	JobPostingInfo struct {
		Title               string   `json:"title"`
		JobDescription      string   `json:"jobDescription"`
		Location            string   `json:"location"`
		AdditionalLocations []string `json:"additionalLocations"`
		StartDate           string   `json:"startDate"`
		ExternalURL         string   `json:"externalUrl"`
		Country             struct {
			Descriptor string `json:"descriptor"`
		} `json:"country"`
	} `json:"jobPostingInfo"`
}

// Detail implements sources.DetailSource.
func (a *Adapter) Detail(ctx context.Context, token string, j *sources.RawJob) error {
	s, err := parseToken(token)
	if err != nil {
		return err
	}
	var resp detailResponse
	if err := a.call(ctx, func() error { return a.http.GetJSON(ctx, a.apiBase(s)+j.ExtID, &resp) }); err != nil {
		return err
	}
	info := resp.JobPostingInfo
	if info.Title != "" {
		j.Title = strings.TrimSpace(info.Title)
	}
	locs := append([]string{info.Location}, info.AdditionalLocations...)
	j.LocationRaw = strings.Trim(strings.Join(locs, "; "), "; ")
	if c := info.Country.Descriptor; c != "" && !strings.Contains(j.LocationRaw, c) {
		j.LocationRaw += " (" + c + ")"
	}
	if info.ExternalURL != "" {
		j.URL = info.ExternalURL
	}
	j.DescriptionHTML = info.JobDescription
	j.DescriptionText = normalize.HTMLToText(info.JobDescription)
	if t, err := time.Parse("2006-01-02", info.StartDate); err == nil {
		j.PostedAt = &t
	}
	remote := strings.Contains(strings.ToLower(j.LocationRaw), "remote")
	j.IsRemote = &remote
	return nil
}

// Fetch implements sources.Source (list plus every detail).
func (a *Adapter) Fetch(ctx context.Context, token string) ([]sources.RawJob, error) {
	return sources.FetchAll(ctx, a, token)
}
