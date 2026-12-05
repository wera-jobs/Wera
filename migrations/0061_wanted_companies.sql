-- +goose Up
-- Companies users added jobs from whose job board Wera has not found yet
-- (wera#369): who asked first and when, the job's address, and when the
-- board was last looked for. The worker looks again weekly; the admin
-- console lists them for a person to add by hand.
ALTER TABLE companies ADD COLUMN wanted_at TIMESTAMPTZ;
ALTER TABLE companies ADD COLUMN wanted_by BIGINT REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE companies ADD COLUMN wanted_url TEXT;
ALTER TABLE companies ADD COLUMN board_checked_at TIMESTAMPTZ;
CREATE INDEX companies_wanted ON companies (board_checked_at NULLS FIRST) WHERE wanted_at IS NOT NULL AND ats = 'manual';

-- Companies of jobs added before this: wanted since their first job.
UPDATE companies c SET wanted_at = j.first_seen_at, wanted_by = j.added_by, wanted_url = j.url
FROM (
  SELECT DISTINCT ON (company_id) company_id, url, first_seen_at, added_by
  FROM jobs WHERE source = 'manual' ORDER BY company_id, first_seen_at
) j
WHERE c.id = j.company_id AND c.ats = 'manual';

-- +goose Down
DROP INDEX companies_wanted;
ALTER TABLE companies DROP COLUMN board_checked_at;
ALTER TABLE companies DROP COLUMN wanted_url;
ALTER TABLE companies DROP COLUMN wanted_by;
ALTER TABLE companies DROP COLUMN wanted_at;
