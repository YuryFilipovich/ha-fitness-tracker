-- Steps, distance and sleep loaded from a file. The values themselves go into
-- daily_metrics; these tables remember what was there before, so that an import can
-- be undone at any later time.
CREATE TABLE imports (
    id         INTEGER PRIMARY KEY,
    person_id  INTEGER NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    source     TEXT    NOT NULL,          -- such as "Apple Health"
    created_at TEXT    NOT NULL,          -- RFC 3339, UTC
    client_key TEXT    NOT NULL UNIQUE    -- made by the page, so that a repeated save adds nothing
);
CREATE INDEX imports_by_person ON imports (person_id);

CREATE TABLE import_changes (
    import_id     INTEGER NOT NULL REFERENCES imports (id) ON DELETE CASCADE,
    date          TEXT    NOT NULL,
    metric        TEXT    NOT NULL CHECK (metric IN ('steps', 'distance', 'sleep')),
    value         REAL    NOT NULL,       -- what the import wrote as the automatic value
    before_auto   REAL,
    before_manual REAL,                   -- a correction by hand that the import removed
    PRIMARY KEY (import_id, date, metric)
);
