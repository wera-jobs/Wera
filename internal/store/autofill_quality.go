package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// FieldStat is one field of an autofilled page, as the extension reports it:
// never its value.
type FieldStat struct {
	Purpose string `json:"purpose"`
	Kind    string `json:"kind"`
	Filled  bool   `json:"filled"`
	Changed bool   `json:"changed"`
}

// AddAutofillFieldStats records a page's fields for one of the user's runs.
// It returns false when the run is not the user's.
func AddAutofillFieldStats(ctx context.Context, pool *pgxpool.Pool, userID, runID int64, system string, fields []FieldStat) (bool, error) {
	var ok bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM autofill_runs WHERE id = $1 AND user_id = $2)`, runID, userID).Scan(&ok); err != nil || !ok {
		return false, err
	}
	b := &pgx.Batch{}
	for _, f := range fields {
		b.Queue(`INSERT INTO autofill_field_stats (run_id, user_id, system, purpose, kind, filled, changed) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			runID, userID, system, f.Purpose, f.Kind, f.Filled, f.Changed)
	}
	if err := pool.SendBatch(ctx, b).Close(); err != nil {
		return false, fmt.Errorf("save field stats: %w", err)
	}
	return true, nil
}

// QualityRow is autofill's record for one system and purpose: of the fields
// seen, how many Wera filled, and how many of those the person changed.
type QualityRow struct {
	System   string  `json:"system"`
	Purpose  string  `json:"purpose"`
	Fields   int     `json:"fields"`
	Filled   int     `json:"filled"`
	Changed  int     `json:"changed"`
	Accuracy float64 `json:"accuracy"` // share of filled fields left as Wera filled them
	Coverage float64 `json:"coverage"` // share of fields Wera filled
}

// AutofillQuality sums the field stats since a time, by system and purpose
// (purpose "" is the system's total), worst accuracy first.
func AutofillQuality(ctx context.Context, pool *pgxpool.Pool, since time.Time) ([]QualityRow, error) {
	rows, err := pool.Query(ctx, `
		SELECT system, coalesce(purpose, ''), count(*)::int, count(*) FILTER (WHERE filled)::int, count(*) FILTER (WHERE filled AND changed)::int
		FROM autofill_field_stats WHERE created_at >= $1
		GROUP BY GROUPING SETS ((system, purpose), (system))`, since)
	if err != nil {
		return nil, fmt.Errorf("autofill quality: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (QualityRow, error) {
		var q QualityRow
		err := r.Scan(&q.System, &q.Purpose, &q.Fields, &q.Filled, &q.Changed)
		if q.Filled > 0 {
			q.Accuracy = 1 - float64(q.Changed)/float64(q.Filled)
		}
		if q.Fields > 0 {
			q.Coverage = float64(q.Filled) / float64(q.Fields)
		}
		return q, err
	})
	if err != nil {
		return nil, err
	}
	// Worst first: the lowest accuracy among fields Wera filled, then the most fields.
	sortQuality(out)
	return out, nil
}

func sortQuality(rows []QualityRow) {
	less := func(a, b QualityRow) bool {
		if (a.Filled > 0) != (b.Filled > 0) {
			return a.Filled > 0
		}
		if a.Accuracy != b.Accuracy {
			return a.Accuracy < b.Accuracy
		}
		return a.Fields > b.Fields
	}
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0 && less(rows[j], rows[j-1]); j-- {
			rows[j], rows[j-1] = rows[j-1], rows[j]
		}
	}
}
