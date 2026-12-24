-- +goose Up
-- What taking a job off the tracker deleted, kept a day so Undo can put it
-- all back: the application, its events and its status history
-- (Wera-Frontend#445). The rows are kept as JSON, as they were.
CREATE TABLE removed_applications (
  user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  job_id      BIGINT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
  application JSONB NOT NULL,
  events      JSONB NOT NULL,
  changes     JSONB NOT NULL,
  removed_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, job_id)
);
CREATE INDEX removed_applications_job ON removed_applications (job_id);

-- +goose Down
DROP TABLE removed_applications;
