CREATE TABLE people (
    id              INTEGER PRIMARY KEY,
    name            TEXT NOT NULL COLLATE NOCASE UNIQUE CHECK (name <> ''),
    colour          TEXT NOT NULL,
    step_sensor     TEXT NOT NULL DEFAULT '',
    distance_sensor TEXT NOT NULL DEFAULT '',
    sleep_sensor    TEXT NOT NULL DEFAULT '',
    ha_user_id      TEXT UNIQUE
);

-- No row means no goal.
CREATE TABLE step_goals (
    person_id INTEGER NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    year      INTEGER NOT NULL,
    target    INTEGER NOT NULL CHECK (target > 0),
    PRIMARY KEY (person_id, year)
);
