-- An island for each year. Everything on it follows from the days, so nothing of it is
-- saved here except what cannot be worked out: whether a person wants it, a number that
-- makes its coast unlike any other, and the looks someone chose for its buildings.
ALTER TABLE people ADD COLUMN island INTEGER NOT NULL DEFAULT 1 CHECK (island IN (0, 1));
ALTER TABLE people ADD COLUMN island_seed INTEGER NOT NULL DEFAULT 0;
UPDATE people SET island_seed = abs(random() % 2147483647);

CREATE TABLE island_buildings (
    person_id   INTEGER NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    exercise_id INTEGER NOT NULL REFERENCES exercises (id) ON DELETE CASCADE,
    look        TEXT    NOT NULL,
    PRIMARY KEY (person_id, exercise_id)
);
