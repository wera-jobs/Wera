package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DebugRun is one test run in a debugging attempt, as the report needs it.
type DebugRun struct {
	At time.Time `json:"at"`
	// Fixed is the bugs whose tests (visible and hidden) all passed.
	Fixed []string `json:"fixed"`
	// Broken is the regression tests ("R2") that failed.
	Broken []string `json:"broken"`
	// Visible counts the tests the user saw.
	VisiblePassed int `json:"visible_passed"`
	VisibleTotal  int `json:"visible_total"`
}

// DebugHint is one hint taken: a bug's hint at one level.
type DebugHint struct {
	Bug   string    `json:"bug"`
	Level int       `json:"level"`
	At    time.Time `json:"at"`
}

// DebugChat is one question to the hint assistant and its answer.
type DebugChat struct {
	Question string    `json:"question"`
	Answer   string    `json:"answer"`
	At       time.Time `json:"at"`
}

// DebugAttempt is one attempt at a debugging project.
type DebugAttempt struct {
	ID          int64             `json:"id"`
	UserID      int64             `json:"-"`
	Project     string            `json:"project"`
	Stack       string            `json:"stack"`
	StartedAt   time.Time         `json:"started_at"`
	Deadline    time.Time         `json:"deadline"`
	SubmittedAt *time.Time        `json:"submitted_at"`
	Files       map[string]string `json:"files"`
	Notes       string            `json:"notes"`
	HintPoints  int               `json:"hint_points"`
	Hints       []DebugHint       `json:"hints"`
	Runs        []DebugRun        `json:"runs"`
	Chat        []DebugChat       `json:"chat"`
	Result      json.RawMessage   `json:"result"`
}

// ErrAttemptNotFound means no such attempt for this user.
var ErrAttemptNotFound = errors.New("attempt not found")

const debugCols = `id, user_id, project, stack, started_at, deadline, submitted_at, files, notes, hint_points, hints, runs, chat, result`

func scanDebug(row pgx.Row) (*DebugAttempt, error) {
	var a DebugAttempt
	var files, hints, runs, chat []byte
	var result []byte
	if err := row.Scan(&a.ID, &a.UserID, &a.Project, &a.Stack, &a.StartedAt, &a.Deadline, &a.SubmittedAt,
		&files, &a.Notes, &a.HintPoints, &hints, &runs, &chat, &result); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAttemptNotFound
		}
		return nil, err
	}
	for _, x := range []struct {
		b []byte
		v any
	}{{files, &a.Files}, {hints, &a.Hints}, {runs, &a.Runs}, {chat, &a.Chat}} {
		if err := json.Unmarshal(x.b, x.v); err != nil {
			return nil, err
		}
	}
	if result != nil {
		a.Result = result
	}
	return &a, nil
}

// CreateDebugAttempt starts an attempt with the starter files.
func CreateDebugAttempt(ctx context.Context, pool *pgxpool.Pool, userID int64, project, stack string, files map[string]string, minutes int) (*DebugAttempt, error) {
	b, err := json.Marshal(files)
	if err != nil {
		return nil, err
	}
	return scanDebug(pool.QueryRow(ctx, `
		INSERT INTO debug_attempts (user_id, project, stack, deadline, files)
		VALUES ($1, $2, $3, now() + make_interval(mins => $4), $5)
		RETURNING `+debugCols, userID, project, stack, minutes, b))
}

// GetDebugAttempt returns one of the user's attempts.
func GetDebugAttempt(ctx context.Context, pool *pgxpool.Pool, userID, id int64) (*DebugAttempt, error) {
	return scanDebug(pool.QueryRow(ctx, `SELECT `+debugCols+` FROM debug_attempts WHERE id = $1 AND user_id = $2`, id, userID))
}

// OpenDebugAttempt returns the user's unsubmitted attempt at a project in a
// stack, or ErrAttemptNotFound.
func OpenDebugAttempt(ctx context.Context, pool *pgxpool.Pool, userID int64, project, stack string) (*DebugAttempt, error) {
	return scanDebug(pool.QueryRow(ctx, `
		SELECT `+debugCols+` FROM debug_attempts
		WHERE user_id = $1 AND project = $2 AND stack = $3 AND submitted_at IS NULL
		ORDER BY started_at DESC LIMIT 1`, userID, project, stack))
}

// DebugAttempts lists the user's attempts, newest first, without their files.
func DebugAttempts(ctx context.Context, pool *pgxpool.Pool, userID int64) ([]DebugAttempt, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, user_id, project, stack, started_at, deadline, submitted_at, '{}'::jsonb, notes, hint_points, hints, '[]'::jsonb, '[]'::jsonb, result
		FROM debug_attempts WHERE user_id = $1 ORDER BY started_at DESC LIMIT 50`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DebugAttempt{}
	for rows.Next() {
		a, err := scanDebug(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

// SaveDebugFiles stores the user's tree while the attempt is open.
func SaveDebugFiles(ctx context.Context, pool *pgxpool.Pool, userID, id int64, files map[string]string) error {
	b, err := json.Marshal(files)
	if err != nil {
		return err
	}
	tag, err := pool.Exec(ctx, `UPDATE debug_attempts SET files = $3 WHERE id = $1 AND user_id = $2 AND submitted_at IS NULL`, id, userID, b)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrAttemptNotFound
	}
	return err
}

// AddDebugRun logs a test run.
func AddDebugRun(ctx context.Context, pool *pgxpool.Pool, id int64, run DebugRun) error {
	b, err := json.Marshal([]DebugRun{run})
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, `UPDATE debug_attempts SET runs = runs || $2::jsonb WHERE id = $1`, id, b)
	return err
}

// ErrHintBudget means the hint would spend more points than are left.
var ErrHintBudget = errors.New("no hint points left")

// SpendDebugPoints takes points from the attempt's hint budget and logs the
// hint or question with them, failing with ErrHintBudget when too few are left.
func SpendDebugPoints(ctx context.Context, pool *pgxpool.Pool, userID, id int64, points, budget int, hint *DebugHint, chat *DebugChat) (int, error) {
	hints, chats := []byte("[]"), []byte("[]")
	var err error
	if hint != nil {
		if hints, err = json.Marshal([]DebugHint{*hint}); err != nil {
			return 0, err
		}
	}
	if chat != nil {
		if chats, err = json.Marshal([]DebugChat{*chat}); err != nil {
			return 0, err
		}
	}
	var used int
	err = pool.QueryRow(ctx, `
		UPDATE debug_attempts SET hint_points = hint_points + $3, hints = hints || $5::jsonb, chat = chat || $6::jsonb
		WHERE id = $1 AND user_id = $2 AND submitted_at IS NULL AND hint_points + $3 <= $4
		RETURNING hint_points`, id, userID, points, budget, hints, chats).Scan(&used)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrHintBudget
	}
	return used, err
}

// SubmitDebugAttempt closes the attempt with its final files, notes and result.
// It reports false when the attempt was already submitted.
func SubmitDebugAttempt(ctx context.Context, pool *pgxpool.Pool, userID, id int64, files map[string]string, notes string, result any) (bool, error) {
	fb, err := json.Marshal(files)
	if err != nil {
		return false, err
	}
	rb, err := json.Marshal(result)
	if err != nil {
		return false, err
	}
	tag, err := pool.Exec(ctx, `
		UPDATE debug_attempts SET files = $3, notes = $4, result = $5, submitted_at = now()
		WHERE id = $1 AND user_id = $2 AND submitted_at IS NULL`, id, userID, fb, notes, rb)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
