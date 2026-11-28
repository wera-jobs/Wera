package store

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// LiveTestResult is one applicant system's night in the extension's live
// test: how many fresh postings were tried, how many failed to fill at all,
// and how many fields (and required fields) ended up filled. Score is the
// share of required fields filled, 0 to 100.
type LiveTestResult struct {
	RanOn          string  `json:"ran_on"`
	System         string  `json:"system"`
	Postings       int     `json:"postings"`
	Failed         int     `json:"failed"`
	Fields         int     `json:"fields"`
	Filled         int     `json:"filled"`
	Required       int     `json:"required"`
	RequiredFilled int     `json:"required_filled"`
	Score          float64 `json:"score"`
}

// SaveLiveTest records a night's results, replacing that night's earlier ones.
func SaveLiveTest(ctx context.Context, pool *pgxpool.Pool, day time.Time, rows []LiveTestResult) error {
	b := &pgx.Batch{}
	for _, r := range rows {
		score := 0.0
		if r.Required > 0 {
			score = math.Round(1000*float64(r.RequiredFilled)/float64(r.Required)) / 10
		}
		b.Queue(`INSERT INTO live_test_results (ran_on, system, postings, failed, fields, filled, required, required_filled, score)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (ran_on, system) DO UPDATE SET postings = $3, failed = $4, fields = $5, filled = $6, required = $7, required_filled = $8, score = $9, created_at = now()`,
			day.Format("2006-01-02"), r.System, r.Postings, r.Failed, r.Fields, r.Filled, r.Required, r.RequiredFilled, score)
	}
	if err := pool.SendBatch(ctx, b).Close(); err != nil {
		return fmt.Errorf("save live test: %w", err)
	}
	return nil
}

// LiveTestDrop is a system whose latest night scored 10 or more points
// below its average over the seven nights before.
type LiveTestDrop struct {
	System string  `json:"system"`
	Latest float64 `json:"latest"`
	Before float64 `json:"before"`
}

// LiveTests returns the results of the last days nights, newest first, and
// the systems that dropped.
func LiveTests(ctx context.Context, pool *pgxpool.Pool, days int) ([]LiveTestResult, []LiveTestDrop, error) {
	rows, err := pool.Query(ctx, `
		SELECT to_char(ran_on, 'YYYY-MM-DD'), system, postings, failed, fields, filled, required, required_filled, score
		FROM live_test_results WHERE ran_on > current_date - $1::int ORDER BY ran_on DESC, system`, days)
	if err != nil {
		return nil, nil, fmt.Errorf("live tests: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (LiveTestResult, error) {
		var x LiveTestResult
		return x, r.Scan(&x.RanOn, &x.System, &x.Postings, &x.Failed, &x.Fields, &x.Filled, &x.Required, &x.RequiredFilled, &x.Score)
	})
	if err != nil {
		return nil, nil, err
	}
	return out, liveTestDrops(out), nil
}

// liveTestDrops compares each system's newest night with the up to seven before it.
func liveTestDrops(rows []LiveTestResult) []LiveTestDrop {
	bySystem := map[string][]LiveTestResult{} // newest first, as rows are
	var order []string
	for _, r := range rows {
		if _, ok := bySystem[r.System]; !ok {
			order = append(order, r.System)
		}
		bySystem[r.System] = append(bySystem[r.System], r)
	}
	drops := []LiveTestDrop{}
	for _, sys := range order {
		nights := bySystem[sys]
		if len(nights) < 2 {
			continue
		}
		prior := nights[1:min(len(nights), 8)]
		sum := 0.0
		for _, n := range prior {
			sum += n.Score
		}
		before := math.Round(10*sum/float64(len(prior))) / 10
		if before-nights[0].Score >= 10 {
			drops = append(drops, LiveTestDrop{System: sys, Latest: nights[0].Score, Before: before})
		}
	}
	return drops
}
