CREATE TABLE scrape_jobs_new (
    id           INTEGER PRIMARY KEY,
    url          TEXT NOT NULL,
    root_host    TEXT NOT NULL,
    status       TEXT NOT NULL DEFAULT 'pending',
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    started_at   DATETIME,
    completed_at DATETIME,
    error_msg    TEXT
);

INSERT INTO scrape_jobs_new SELECT id, url, root_host, status, created_at, started_at, completed_at, error_msg FROM scrape_jobs;

DROP TABLE scrape_jobs;

ALTER TABLE scrape_jobs_new RENAME TO scrape_jobs;

CREATE INDEX IF NOT EXISTS idx_scrape_jobs_status_created_at ON scrape_jobs(status, created_at);

CREATE UNIQUE INDEX IF NOT EXISTS idx_scrape_jobs_active_url ON scrape_jobs(url) WHERE status IN ('pending', 'running');
