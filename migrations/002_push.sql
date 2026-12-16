CREATE TABLE settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

ALTER TABLE push_jobs ADD COLUMN attempts INTEGER NOT NULL DEFAULT 0;

-- At most one reminder per scan.
CREATE UNIQUE INDEX push_jobs_token ON push_jobs(scan_token);
