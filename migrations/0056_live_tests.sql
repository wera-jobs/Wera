-- +goose Up
-- The extension's nightly live test (wera-extension#139): Autofill run on
-- fresh public postings, nothing submitted, scored per applicant system.
CREATE TABLE live_test_results (
  ran_on          DATE NOT NULL,
  system          TEXT NOT NULL,
  postings        INT NOT NULL,
  failed          INT NOT NULL,
  fields          INT NOT NULL,
  filled          INT NOT NULL,
  required        INT NOT NULL,
  required_filled INT NOT NULL,
  score           REAL NOT NULL,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (ran_on, system)
);

-- +goose Down
DROP TABLE live_test_results;
