-- More ways to measure an exercise, and a choice of exercises for each person.

-- SQLite cannot change a CHECK, and the entries refer to this table, so the column
-- is replaced instead of the table. 'metres' and 'kilometres' both store metres.
-- 'weight' stores repetitions, with the weight of each set beside them.
ALTER TABLE exercises RENAME COLUMN unit TO old_unit;
ALTER TABLE exercises ADD COLUMN unit TEXT NOT NULL DEFAULT 'reps'
    CHECK (unit IN ('reps', 'seconds', 'metres', 'kilometres', 'weight'));
UPDATE exercises SET unit = old_unit;
ALTER TABLE exercises DROP COLUMN old_unit;

-- What is counted, such as laps. Empty means repetitions.
ALTER TABLE exercises ADD COLUMN count_name TEXT NOT NULL DEFAULT '';

ALTER TABLE exercise_entries ADD COLUMN weight_g INTEGER CHECK (weight_g > 0);

-- Takes the place of the index from 0006, now with the weight.
DROP INDEX exercise_entries_by_day;
CREATE INDEX exercise_entries_by_day
    ON exercise_entries (person_id, date, exercise_id, amount, weight_g);

-- What a person changed about the list. Without a row, an exercise is shown unless
-- exercises.hidden is set, and stands at exercises.position.
CREATE TABLE exercise_choices (
    person_id   INTEGER NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    exercise_id INTEGER NOT NULL REFERENCES exercises (id) ON DELETE CASCADE,
    shown       INTEGER CHECK (shown IN (0, 1)),
    position    INTEGER,
    PRIMARY KEY (person_id, exercise_id)
);
