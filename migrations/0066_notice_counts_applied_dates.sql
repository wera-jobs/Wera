-- +goose Up
-- How many jobs a "3 new strong matches" notice counts, so it alerts again
-- only when the number grows (#438).
ALTER TABLE notifications ADD COLUMN count INT NOT NULL DEFAULT 0;
UPDATE notifications SET count = substring(title from '^\d+')::int
WHERE kind IN ('strong_matches', 'followed_company') AND title ~ '^\d{1,6} ';

-- Applications set straight to interviewing or offer never got their
-- applied date (#437): the first time the tracker heard of it.
UPDATE applications ap SET applied_at = ch.at
FROM (SELECT user_id, job_id, min(at) AS at FROM application_changes
      WHERE status IN ('applied', 'interviewing', 'offer') GROUP BY user_id, job_id) ch
WHERE ch.user_id = ap.user_id AND ch.job_id = ap.job_id
  AND ap.applied_at IS NULL AND ap.status IN ('applied', 'interviewing', 'offer');

-- +goose Down
ALTER TABLE notifications DROP COLUMN count;
