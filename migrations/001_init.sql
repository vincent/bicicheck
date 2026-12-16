CREATE TABLE bikes (
    id         TEXT PRIMARY KEY,
    name       TEXT,
    created_at INTEGER NOT NULL
);

-- Reports are deliberately not linked to a token or device: they stay anonymous.
CREATE TABLE reports (
    id         INTEGER PRIMARY KEY,
    bike_id    TEXT NOT NULL REFERENCES bikes(id),
    score      INTEGER NOT NULL CHECK (score BETWEEN 1 AND 5),
    comment    TEXT,
    hidden     INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL
);
CREATE INDEX reports_bike_created ON reports(bike_id, created_at DESC);

CREATE TABLE scan_tokens (
    token_hash  TEXT PRIMARY KEY,
    bike_id     TEXT NOT NULL,
    device_hash TEXT NOT NULL,
    created_at  INTEGER NOT NULL,
    used_at     INTEGER
);
CREATE INDEX scan_tokens_created ON scan_tokens(created_at);

-- One report per bike per device within the retention window.
CREATE TABLE report_guard (
    bike_id     TEXT NOT NULL,
    device_hash TEXT NOT NULL,
    created_at  INTEGER NOT NULL,
    PRIMARY KEY (bike_id, device_hash)
);

CREATE TABLE push_jobs (
    id                INTEGER PRIMARY KEY,
    subscription_json TEXT NOT NULL,
    bike_id           TEXT NOT NULL,
    scan_token        TEXT NOT NULL,
    due_at            INTEGER NOT NULL,
    sent_at           INTEGER
);
CREATE INDEX push_jobs_due ON push_jobs(due_at) WHERE sent_at IS NULL;
