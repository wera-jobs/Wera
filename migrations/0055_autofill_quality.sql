-- +goose Up
-- How autofill did in real use (#133 in the extension): per field Wera
-- read, the applicant system, what the field asks (its purpose, never its
-- value), whether Wera filled it and whether the person changed it before
-- moving on. Answers never leave the browser.
CREATE TABLE autofill_field_stats (
  id          BIGSERIAL PRIMARY KEY,
  run_id      BIGINT NOT NULL REFERENCES autofill_runs(id) ON DELETE CASCADE,
  user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  system      TEXT NOT NULL,
  purpose     TEXT NOT NULL,
  kind        TEXT NOT NULL,
  filled      BOOLEAN NOT NULL,
  changed     BOOLEAN NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX autofill_field_stats_created_idx ON autofill_field_stats (created_at);

-- +goose Down
DROP TABLE autofill_field_stats;
