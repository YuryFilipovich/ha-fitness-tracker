-- People who chose to be compared with others. No row means no: nobody appears in
-- a comparison or a challenge without having joined.
CREATE TABLE household_members (
    person_id INTEGER PRIMARY KEY REFERENCES people (id) ON DELETE CASCADE,
    joined_at TEXT NOT NULL
);

CREATE TABLE challenges (
    id         INTEGER PRIMARY KEY,
    name       TEXT    NOT NULL CHECK (name <> ''),
    mode       TEXT    NOT NULL CHECK (mode IN ('versus', 'together')),
    measure    TEXT    NOT NULL CHECK (measure IN ('steps', 'usual', 'active_days', 'exercise_days', 'run_km')),
    target     INTEGER CHECK (target > 0), -- what everyone reaches together; NULL for versus
    first_day  TEXT    NOT NULL,
    last_day   TEXT    NOT NULL CHECK (last_day >= first_day),
    created_by INTEGER REFERENCES people (id) ON DELETE SET NULL,
    client_key TEXT    NOT NULL UNIQUE
);

CREATE TABLE challenge_people (
    challenge_id INTEGER NOT NULL REFERENCES challenges (id) ON DELETE CASCADE,
    person_id    INTEGER NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    status       TEXT    NOT NULL CHECK (status IN ('invited', 'accepted', 'declined')),
    PRIMARY KEY (challenge_id, person_id)
);
