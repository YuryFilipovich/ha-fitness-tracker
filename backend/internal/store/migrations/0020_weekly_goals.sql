-- People who switched weekly goals on. No row means off; the targets are kept.
CREATE TABLE weekly_goal_people (
    person_id INTEGER PRIMARY KEY REFERENCES people (id) ON DELETE CASCADE
);

-- What a person wants to do of an exercise from Monday to Sunday, in the unit the
-- entries are stored in; for exercises with weights in grams lifted.
CREATE TABLE weekly_goals (
    person_id   INTEGER NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    exercise_id INTEGER NOT NULL REFERENCES exercises (id) ON DELETE CASCADE,
    target      INTEGER NOT NULL CHECK (target > 0),
    PRIMARY KEY (person_id, exercise_id)
);
