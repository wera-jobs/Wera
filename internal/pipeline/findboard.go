package pipeline

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5/pgxpool"

	"wera/internal/sources"
	"wera/internal/store"
)

// findBoardSystems are the job systems whose board names follow the
// company's name closely enough to guess (Workday, Oracle and the rest
// use tenant names that cannot be derived).
var findBoardSystems = []string{"greenhouse", "lever", "ashby", "workable", "smartrecruiters"}

// maxSlugsPerSystem bounds the guesses per system: each is one request.
const maxSlugsPerSystem = 4

// Board is a job board found for a company.
type Board struct {
	ATS   string
	Token string
	Jobs  int // open jobs it listed
}

// FindBoard looks for the job board of a company a user added a job from,
// when the job's own address is not on one. It tries the boards named by
// links the page gave (hints: the apply link, say), then boards named
// after the company on Greenhouse, Lever, Ashby, Workable and
// SmartRecruiters. A board is the company's only when it lists the job's
// title among its open jobs: a namesake's board is never taken. It
// returns false when none is found.
func FindBoard(ctx context.Context, registry map[string]sources.Source, company, title string, hints []string) (Board, bool) {
	want := titleKey(title)
	if want == "" {
		return Board{}, false
	}
	seen := map[string]bool{}
	try := func(ats, token string) (Board, bool) {
		key := ats + "/" + strings.ToLower(token)
		if seen[key] || ctx.Err() != nil {
			return Board{}, false
		}
		seen[key] = true
		titles, err := boardTitles(ctx, registry, ats, token)
		if err != nil || len(titles) == 0 {
			return Board{}, false
		}
		for _, t := range titles {
			if sameTitle(want, titleKey(t)) {
				return Board{ATS: ats, Token: token, Jobs: len(titles)}, true
			}
		}
		return Board{}, false
	}
	for _, h := range hints {
		if ats, token, ok := sources.BoardFromURL(h); ok {
			if b, ok := try(ats, token); ok {
				return b, true
			}
		}
	}
	slugs := sources.CandidateSlugs(company)
	if len(slugs) > maxSlugsPerSystem {
		slugs = slugs[:maxSlugsPerSystem]
	}
	for _, ats := range findBoardSystems {
		if _, ok := registry[ats]; !ok {
			continue
		}
		for _, slug := range slugs {
			if b, ok := try(ats, slug); ok {
				return b, true
			}
		}
	}
	return Board{}, false
}

// boardTitles lists a board's open job titles.
func boardTitles(ctx context.Context, registry map[string]sources.Source, ats, token string) ([]string, error) {
	src, err := sources.Get(registry, ats)
	if err != nil {
		return nil, err
	}
	var jobs []sources.RawJob
	if ds, ok := src.(sources.DetailSource); ok {
		jobs, err = ds.List(ctx, token)
		if (errors.Is(err, sources.ErrPartialList) || errors.Is(err, sources.ErrTruncatedList)) && len(jobs) > 0 {
			err = nil
		}
	} else {
		jobs, err = src.Fetch(ctx, token)
		if errors.Is(err, sources.ErrTruncatedList) {
			err = nil
		}
	}
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, j.Title)
	}
	return out, nil
}

// titleKey is a title as words: lower case, letters and digits only.
func titleKey(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), " ")
}

// sameTitle reports whether two title keys name the same role: equal, or
// one holds the other whole and they differ by little ("Senior Software
// Engineer" and "Senior Software Engineer, Payments"; never "Engineer" and
// "Engineering Manager").
func sameTitle(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	if a == b {
		return true
	}
	short, long := a, b
	if len(short) > len(long) {
		short, long = long, short
	}
	if len(strings.Fields(short)) < 2 || !strings.Contains(" "+long+" ", " "+short+" ") {
		return false
	}
	return len(short)*10 >= len(long)*6
}

// Wanted companies are looked for again on this schedule, a few per run,
// within a time box: boards appear when companies move systems or open
// their first role on one.
const (
	wantedEvery   = 7 * 24 * time.Hour
	wantedPerRun  = 15
	wantedRunTime = 3 * time.Minute
)

// SearchWantedBoards looks again for the boards of companies users added
// jobs from (store.WantedCompanies) and watches the ones found. It
// returns how many were looked for and how many found.
func SearchWantedBoards(ctx context.Context, pool *pgxpool.Pool, registry map[string]sources.Source, log *slog.Logger) (looked, found int) {
	ctx, cancel := context.WithTimeout(ctx, wantedRunTime)
	defer cancel()
	due, err := store.WantedCompanies(ctx, pool, wantedPerRun, true, wantedEvery)
	if err != nil {
		log.Error("listing wanted companies failed", "err", err)
		return 0, 0
	}
	for _, w := range due {
		if ctx.Err() != nil {
			break
		}
		looked++
		var hints []string
		if w.URL != "" {
			hints = append(hints, w.URL)
		}
		b, ok := FindBoard(ctx, registry, w.Name, w.Title, hints)
		if ctx.Err() != nil {
			break // timed out mid-search: look again next run
		}
		if !ok {
			if err := store.CheckedWanted(ctx, pool, w.ID); err != nil {
				log.Warn("noting a wanted company's search failed", "company", w.Name, "err", err)
			}
			continue
		}
		watched, err := store.WatchWantedBoard(ctx, pool, w.ID, b.ATS, b.Token)
		if err != nil {
			log.Error("watching a wanted company's board failed", "company", w.Name, "err", err)
			continue
		}
		found++
		log.Info("found the board of a wanted company", "company", w.Name, "ats", b.ATS, "token", b.Token, "jobs", b.Jobs, "new_board", watched)
	}
	return looked, found
}
