package store

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CompanyApplication is one of the user's recent applications at a company,
// for the extension's repost and cooldown warning (wera-extension#274).
type CompanyApplication struct {
	JobID     int64      `json:"job_id"`
	Title     string     `json:"title"`
	Status    string     `json:"status"`
	AppliedAt *time.Time `json:"applied_at"`
	URL       string     `json:"url"`
	// SameRole: the title reads as the same job (a repost, or the role in another city).
	SameRole bool `json:"same_role"`
	// Company is the employer's name (listed when no company was asked for).
	Company string `json:"company,omitempty"`
}

var (
	nonWord        = regexp.MustCompile(`[^a-z0-9+#]+`)
	companySuffix  = regexp.MustCompile(`\b(the|inc|incorporated|llc|ltd|limited|corp|corporation|co|company|plc|gmbh|sa|ag)\b`)
	titleLocation  = regexp.MustCompile(`\s*(\(.*?\)|\[.*?\]|[-–|,]\s*(remote|hybrid|on-?site|[A-Z][a-zA-Z .]+,\s*[A-Z]{2}|[A-Z][a-z]+( [A-Z][a-z]+)?)\s*$)`)
	collapseSpaces = regexp.MustCompile(`\s+`)
)

// CompanyKey is a company name reduced to what tells companies apart: "Acme, Inc." and "ACME" match.
func CompanyKey(name string) string {
	s := nonWord.ReplaceAllString(strings.ToLower(name), " ")
	s = companySuffix.ReplaceAllString(s, " ")
	return strings.TrimSpace(collapseSpaces.ReplaceAllString(s, " "))
}

// TitleKey is a job title without its location or level tags in brackets or after a dash,
// so "Data Analyst - Austin, TX" and "Data Analyst (Remote)" match.
func TitleKey(title string) string {
	for range 3 {
		t := titleLocation.ReplaceAllString(title, "")
		if t == title {
			break
		}
		title = t
	}
	s := nonWord.ReplaceAllString(strings.ToLower(title), " ")
	return strings.TrimSpace(collapseSpaces.ReplaceAllString(s, " "))
}

// CompanyHistory lists the user's applications (past saved) at the company in the last days,
// newest first, leaving out exceptJobID (the job being looked at). With no company, it lists them
// all (up to 200), each with its company, for a job board's cards to match on their own.
func CompanyHistory(ctx context.Context, pool *pgxpool.Pool, userID int64, company, title string, exceptJobID int64, days int) ([]CompanyApplication, error) {
	key := CompanyKey(company)
	rows, err := pool.Query(ctx, `
		SELECT j.id, j.title, ap.status, ap.applied_at, j.url, c.name
		FROM applications ap
		JOIN jobs j ON j.id = ap.job_id
		JOIN companies c ON c.id = j.company_id
		WHERE ap.user_id = $1 AND ap.status IN ('applied', 'interviewing', 'offer', 'rejected')
		  AND j.id <> $2
		  AND coalesce(ap.applied_at, ap.updated_at) > now() - make_interval(days => $3)
		ORDER BY coalesce(ap.applied_at, ap.updated_at) DESC
		LIMIT 500`, userID, exceptJobID, days)
	if err != nil {
		return nil, fmt.Errorf("company history: %w", err)
	}
	want := TitleKey(title)
	type row struct {
		CompanyApplication
		company string
	}
	all, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		err := r.Scan(&x.JobID, &x.Title, &x.Status, &x.AppliedAt, &x.URL, &x.company)
		return x, err
	})
	if err != nil {
		return nil, err
	}
	out := []CompanyApplication{}
	limit := 20
	if key == "" {
		limit = 200
	}
	for _, x := range all {
		if key != "" && CompanyKey(x.company) != key {
			continue
		}
		if key == "" {
			x.Company = x.company
		}
		x.SameRole = want != "" && TitleKey(x.Title) == want
		out = append(out, x.CompanyApplication)
		if len(out) == limit {
			break
		}
	}
	return out, nil
}
