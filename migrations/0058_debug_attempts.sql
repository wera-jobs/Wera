-- +goose Up
-- "Debug a codebase" interview practice (#351): one row per attempt at a
-- project in one stack. files is the user's tree as last saved; runs, hints
-- and chat are small append-only logs the report is built from.
CREATE TABLE debug_attempts (
  id           BIGSERIAL PRIMARY KEY,
  user_id      BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  project      TEXT NOT NULL,
  stack        TEXT NOT NULL,
  started_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  deadline     TIMESTAMPTZ NOT NULL,
  submitted_at TIMESTAMPTZ,
  files        JSONB NOT NULL,
  notes        TEXT NOT NULL DEFAULT '',
  hint_points  INT NOT NULL DEFAULT 0,
  hints        JSONB NOT NULL DEFAULT '[]',
  runs         JSONB NOT NULL DEFAULT '[]',
  chat         JSONB NOT NULL DEFAULT '[]',
  result       JSONB
);
CREATE INDEX debug_attempts_user ON debug_attempts (user_id, started_at DESC);

-- +goose Down
DROP TABLE debug_attempts;
