-- One row per person and date. Automatic and hand-typed values live in separate
-- columns, so a sensor reading can never overwrite a correction.
-- A NULL manual value means "use the automatic one".
CREATE TABLE daily_metrics (
    person_id          INTEGER NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    date               TEXT    NOT NULL, -- YYYY-MM-DD, Europe/Warsaw
    steps_auto         INTEGER,
    steps_manual       INTEGER,
    distance_km_auto   REAL,
    distance_km_manual REAL,
    sleep_min_auto     INTEGER,
    sleep_min_manual   INTEGER,          -- 0 means "no sleep recorded"
    last_sync          TEXT,             -- RFC 3339, UTC; last phone reading saved here
    PRIMARY KEY (person_id, date)
);

-- The last reading handled for each sensor. It has to survive restarts: it is how
-- a value that Home Assistant restored is told apart from one the phone sent.
CREATE TABLE sensor_readings (
    person_id INTEGER NOT NULL REFERENCES people(id) ON DELETE CASCADE,
    metric    TEXT    NOT NULL CHECK (metric IN ('steps', 'distance', 'sleep')),
    entity_id TEXT    NOT NULL,
    value     REAL    NOT NULL,
    day       TEXT    NOT NULL, -- date the reading was counted for
    synced_at TEXT    NOT NULL, -- RFC 3339, UTC; when the phone last sent it
    PRIMARY KEY (person_id, metric)
);

-- What every total, graph and status should read.
CREATE VIEW daily_totals AS
SELECT person_id,
       date,
       COALESCE(steps_manual, steps_auto)                AS steps,
       COALESCE(distance_km_manual, distance_km_auto)    AS distance_km,
       NULLIF(COALESCE(sleep_min_manual, sleep_min_auto), 0) AS sleep_min,
       (steps_manual IS NOT NULL OR distance_km_manual IS NOT NULL
           OR sleep_min_manual IS NOT NULL)              AS corrected
FROM daily_metrics;
