-- Track repeated 404 board failures so dead tokens stop failing every run
-- and keeping run status 'partial' (#398).
ALTER TABLE companies
    ADD COLUMN IF NOT EXISTS consecutive_404s INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS dead_at TIMESTAMPTZ;
