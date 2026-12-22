-- Exercises and what was logged for each person and day.

CREATE TABLE exercises (
    id       INTEGER PRIMARY KEY,
    slug     TEXT    NOT NULL UNIQUE,
    name     TEXT    NOT NULL,
    unit     TEXT    NOT NULL CHECK (unit IN ('reps', 'seconds')),
    hint     TEXT    NOT NULL DEFAULT '',
    position INTEGER NOT NULL,
    hidden   INTEGER NOT NULL DEFAULT 0 CHECK (hidden IN (0, 1))
);

INSERT INTO exercises (slug, name, unit, hint, position) VALUES
    ('push-ups',               'Push-ups',               'reps',    '',                           1),
    ('crunches',               'Crunches',               'reps',    '',                           2),
    ('plank',                  'Plank',                  'seconds', '',                           3),
    ('side-plank',             'Side plank',             'seconds', 'Count both sides together.', 4),
    ('dead-bugs',              'Dead bugs',              'reps',    '',                           5),
    ('bulgarian-split-squats', 'Bulgarian split squats', 'reps',    'Count both legs together.',  6),
    ('squats',                 'Squats',                 'reps',    '',                           7),
    ('wall-sit',               'Wall sit',               'seconds', '',                           8);

-- One row per set. A day logged as one total is a single row with no set number.
CREATE TABLE exercise_entries (
    id          INTEGER PRIMARY KEY,
    person_id   INTEGER NOT NULL REFERENCES people (id),
    exercise_id INTEGER NOT NULL REFERENCES exercises (id),
    date        TEXT    NOT NULL CHECK (date GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
    set_number  INTEGER CHECK (set_number IS NULL OR set_number > 0),
    amount      INTEGER NOT NULL CHECK (amount > 0),
    created_at  TEXT    NOT NULL
);

-- SQLite treats NULLs as distinct, so a missing set number is indexed as 0.
CREATE UNIQUE INDEX exercise_entries_one_per_set
    ON exercise_entries (person_id, exercise_id, date, ifnull(set_number, 0));
