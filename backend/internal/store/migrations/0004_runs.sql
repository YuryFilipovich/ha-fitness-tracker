-- Runs are typed in. Several runs on one day are separate rows.
CREATE TABLE runs (
    id         INTEGER PRIMARY KEY,
    person_id  INTEGER NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    date       TEXT    NOT NULL CHECK (date GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
    distance_m INTEGER NOT NULL CHECK (distance_m > 0),
    seconds    INTEGER NOT NULL CHECK (seconds > 0),
    pulse      INTEGER CHECK (pulse > 0), -- average, beats per minute
    note       TEXT    NOT NULL DEFAULT '',
    client_key TEXT    NOT NULL UNIQUE,   -- made by the form, so that a repeated save adds nothing
    created_at TEXT    NOT NULL
);
CREATE INDEX runs_by_day ON runs (person_id, date);

CREATE TABLE races (
    id         INTEGER PRIMARY KEY,
    person_id  INTEGER NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    name       TEXT    NOT NULL CHECK (name <> ''),
    date       TEXT    NOT NULL CHECK (date GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
    distance_m INTEGER NOT NULL CHECK (distance_m > 0),
    client_key TEXT    NOT NULL UNIQUE
);
CREATE INDEX races_by_person ON races (person_id, date);
