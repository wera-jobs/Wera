package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TOTP is an admin's authenticator state (#365).
type TOTP struct {
	Secret   string // set up and confirmed; "" when none
	Pending  string // being set up, not confirmed yet
	LastStep int64  // the last time step a code was used for
}

// UserTOTP reads the user's authenticator state.
func UserTOTP(ctx context.Context, pool *pgxpool.Pool, userID int64) (TOTP, error) {
	var t TOTP
	var secret, pending *string
	err := pool.QueryRow(ctx, `SELECT totp_secret, totp_pending, totp_last_step FROM users WHERE id = $1`, userID).
		Scan(&secret, &pending, &t.LastStep)
	if secret != nil {
		t.Secret = *secret
	}
	if pending != nil {
		t.Pending = *pending
	}
	return t, err
}

// SetTOTPPending keeps a secret being set up until a code confirms it.
func SetTOTPPending(ctx context.Context, pool *pgxpool.Pool, userID int64, secret string) error {
	_, err := pool.Exec(ctx, `UPDATE users SET totp_pending = $2 WHERE id = $1`, userID, secret)
	return err
}

// UseTOTPStep records that a code for step was used, and reports false
// when that step (or a later one) was used already: a code works once.
// With confirm, the pending secret becomes the user's secret.
func UseTOTPStep(ctx context.Context, pool *pgxpool.Pool, userID, step int64, confirm bool) (bool, error) {
	q := `UPDATE users SET totp_last_step = $2 WHERE id = $1 AND totp_last_step < $2`
	if confirm {
		q = `UPDATE users SET totp_last_step = $2, totp_secret = totp_pending, totp_pending = NULL
		     WHERE id = $1 AND totp_last_step < $2 AND totp_pending IS NOT NULL`
	}
	tag, err := pool.Exec(ctx, q, userID, step)
	return tag.RowsAffected() == 1, err
}

// ResetTOTP removes the user's authenticator (a lost phone; see the CLI).
func ResetTOTP(ctx context.Context, pool *pgxpool.Pool, userID int64) error {
	if _, err := pool.Exec(ctx, `UPDATE users SET totp_secret = NULL, totp_pending = NULL, totp_last_step = 0 WHERE id = $1`, userID); err != nil {
		return err
	}
	_, err := pool.Exec(ctx, `UPDATE sessions SET mfa_at = NULL WHERE user_id = $1`, userID)
	return err
}

// SessionMFAAt is when the session's admin last entered a code (nil: never).
func SessionMFAAt(ctx context.Context, pool *pgxpool.Pool, tokenHash string) (*time.Time, error) {
	var at *time.Time
	err := pool.QueryRow(ctx, `SELECT mfa_at FROM sessions WHERE token_hash = $1`, tokenHash).Scan(&at)
	return at, err
}

// MarkSessionMFA records that the session's admin just entered a code.
func MarkSessionMFA(ctx context.Context, pool *pgxpool.Pool, tokenHash string) error {
	_, err := pool.Exec(ctx, `UPDATE sessions SET mfa_at = now() WHERE token_hash = $1`, tokenHash)
	return err
}
