-- Walks along a real route on a map, moved by the distance people walk anyway.
-- Kilometres are never saved here: they follow from the days, so a corrected day
-- moves the marker too.

-- No row means that the person does not want to see journeys.
CREATE TABLE journey_settings (
    person_id INTEGER PRIMARY KEY REFERENCES people (id) ON DELETE CASCADE,
    wanted    INTEGER NOT NULL CHECK (wanted IN (0, 1)),
    step_mm   INTEGER CHECK (step_mm > 0) -- typed length of a step; NULL: measured or assumed
);

CREATE TABLE journeys (
    id         INTEGER PRIMARY KEY,
    route      TEXT    NOT NULL,          -- a file in internal/journey/routes
    kind       TEXT    NOT NULL CHECK (kind IN ('solo', 'household')),
    first_day  TEXT    NOT NULL CHECK (first_day GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
    created_by INTEGER REFERENCES people (id) ON DELETE SET NULL,
    client_key TEXT    NOT NULL UNIQUE    -- made by the form, so that a repeated save adds nothing
);

CREATE TABLE journey_people (
    journey_id INTEGER NOT NULL REFERENCES journeys (id) ON DELETE CASCADE,
    person_id  INTEGER NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    status     TEXT    NOT NULL CHECK (status IN ('invited', 'walking', 'declined', 'left')),
    PRIMARY KEY (journey_id, person_id)
);
CREATE INDEX journey_people_by_person ON journey_people (person_id);

-- The days that count. Someone who leaves keeps what they walked in the total, and
-- may come back later, so there can be several rows for one person.
CREATE TABLE journey_walks (
    journey_id INTEGER NOT NULL REFERENCES journeys (id) ON DELETE CASCADE,
    person_id  INTEGER NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    first_day  TEXT    NOT NULL,
    last_day   TEXT,                      -- NULL while taking part
    PRIMARY KEY (journey_id, person_id, first_day)
);
