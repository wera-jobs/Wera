-- +goose Up
-- A second factor for admins (#365): a TOTP authenticator app. The secret
-- being set up waits in totp_pending until a code from it is entered.
-- totp_last_step stops a code being used twice. A session records when
-- its admin last entered a code.
ALTER TABLE users
  ADD COLUMN totp_secret    TEXT,
  ADD COLUMN totp_pending   TEXT,
  ADD COLUMN totp_last_step BIGINT NOT NULL DEFAULT 0;
ALTER TABLE sessions ADD COLUMN mfa_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE sessions DROP COLUMN mfa_at;
ALTER TABLE users DROP COLUMN totp_secret, DROP COLUMN totp_pending, DROP COLUMN totp_last_step;
