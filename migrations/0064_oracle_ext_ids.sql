-- +goose Up
-- Oracle requisition numbers count up in every tenant, so as ext_ids they
-- collided between companies, and one company's posting overwrote
-- another's under the first company's name (#415). Oracle ext_ids are now
-- scoped to the board: "host/site#requisition".
--
-- A row is its own board's posting when its URL is the one that board
-- builds for its number; those keep their history under the new ext_id.
-- The rest hold another tenant's posting: they close and keep the old
-- ext_id, so each company lists its own posting anew on the next run.
UPDATE jobs j SET closed_at = now()
FROM companies c
WHERE c.id = j.company_id AND j.source = 'oracle' AND j.closed_at IS NULL
  AND position('#' IN j.ext_id) = 0
  AND j.url <> 'https://' || split_part(c.token, '/', 1) || '.oraclecloud.com/hcmUI/CandidateExperience/en/sites/'
               || split_part(c.token, '/', 2) || '/job/' || j.ext_id;

UPDATE jobs j SET ext_id = c.token || '#' || j.ext_id
FROM companies c
WHERE c.id = j.company_id AND j.source = 'oracle'
  AND position('#' IN j.ext_id) = 0
  AND j.url = 'https://' || split_part(c.token, '/', 1) || '.oraclecloud.com/hcmUI/CandidateExperience/en/sites/'
              || split_part(c.token, '/', 2) || '/job/' || j.ext_id;

-- +goose Down
-- Back to bare requisition numbers where only one Oracle row has that
-- number; the postings closed on the way up stay closed.
WITH r AS (
  SELECT id, CASE WHEN position('#' IN ext_id) > 0 THEN split_part(ext_id, '#', 2) ELSE ext_id END AS req
  FROM jobs WHERE source = 'oracle'
), single AS (
  SELECT req FROM r GROUP BY req HAVING count(*) = 1
)
UPDATE jobs j SET ext_id = r.req
FROM r JOIN single USING (req)
WHERE j.id = r.id AND position('#' IN j.ext_id) > 0;
