-- Anonymous per-day counters of reports that were not kept, by reason.
-- Holds no token, device, IP or bike: only "how many, why, which day".
CREATE TABLE drops (
    reason TEXT NOT NULL,
    day    TEXT NOT NULL,
    count  INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (reason, day)
);
