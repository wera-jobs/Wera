-- +goose Up
-- Admin alerts (wera-admin#82, #87). The worker checks the service every
-- five minutes; each problem it finds is one open row here until it goes
-- away. New problems are sent to the admins' phones.
CREATE TABLE admin_alerts (
  id           BIGSERIAL PRIMARY KEY,
  key          TEXT NOT NULL,
  level        TEXT NOT NULL CHECK (level IN ('urgent', 'normal', 'info')),
  title        TEXT NOT NULL,
  detail       TEXT NOT NULL DEFAULT '',
  link         TEXT NOT NULL DEFAULT '',
  opened_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  seen_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  notified_at  TIMESTAMPTZ,
  resolved_at  TIMESTAMPTZ
);
CREATE UNIQUE INDEX admin_alerts_open_key ON admin_alerts (key) WHERE resolved_at IS NULL;
CREATE INDEX admin_alerts_opened_idx ON admin_alerts (opened_at DESC);

-- Phones and browsers that get alerts by Web Push.
CREATE TABLE admin_push_subscriptions (
  id          BIGSERIAL PRIMARY KEY,
  user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  endpoint    TEXT NOT NULL UNIQUE,
  p256dh      TEXT NOT NULL,
  auth        TEXT NOT NULL,
  levels      TEXT[] NOT NULL DEFAULT '{urgent,normal,summary}',
  device      TEXT NOT NULL DEFAULT '',
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_ok_at  TIMESTAMPTZ,
  failures    INT NOT NULL DEFAULT 0
);

-- Requests and server errors per minute, for the error-rate alert. Kept two days.
CREATE TABLE api_minutes (
  minute      TIMESTAMPTZ PRIMARY KEY,
  requests    BIGINT NOT NULL DEFAULT 0,
  errors_5xx  BIGINT NOT NULL DEFAULT 0
);

-- Database backups, recorded by deploy/home/backup.sh.
CREATE TABLE backup_runs (
  id       BIGSERIAL PRIMARY KEY,
  at       TIMESTAMPTZ NOT NULL DEFAULT now(),
  file     TEXT NOT NULL,
  bytes    BIGINT NOT NULL,
  offsite  BOOLEAN NOT NULL DEFAULT false
);

-- The day each daily summary went out.
CREATE TABLE admin_alert_summaries (
  day      DATE PRIMARY KEY,
  sent_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE admin_alert_summaries;
DROP TABLE backup_runs;
DROP TABLE api_minutes;
DROP TABLE admin_push_subscriptions;
DROP TABLE admin_alerts;
