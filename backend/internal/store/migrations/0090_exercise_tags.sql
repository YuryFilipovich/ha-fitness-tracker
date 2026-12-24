-- What type of exercise each one is, so that a treasure hunt can ask for it.

-- A hunt goes by the tags that count on its Monday. A changed tag therefore gets a row of
-- its own from the next Monday on, and changes no hunt that has begun. The first row of an
-- exercise has no date.
CREATE TABLE exercise_tags (
    exercise_id INTEGER NOT NULL REFERENCES exercises (id) ON DELETE CASCADE,
    since       TEXT    NOT NULL DEFAULT '',
    tag         TEXT    NOT NULL CHECK (tag IN ('strength', 'core', 'cardio', 'stretch')),
    PRIMARY KEY (exercise_id, since)
);

-- The ones that are there get what suggestTag in the form would suggest: by the beginnings
-- of the words in the name, and otherwise by the measure.
WITH named AS (SELECT id, unit, count_name, ' ' || replace(lower(name), '-', ' ') AS name FROM exercises),
words (tag, place, word) AS (VALUES
    ('stretch', 1, 'stretch'), ('stretch', 1, 'yoga'), ('stretch', 1, 'balanc'), ('stretch', 1, 'mobility'), ('stretch', 1, 'flexib'), ('stretch', 1, 'tai chi'),
    ('core', 3, 'plank'), ('core', 3, 'crunch'), ('core', 3, 'sit up'), ('core', 3, 'situp'), ('core', 3, 'dead bug'), ('core', 3, 'abs'), ('core', 3, 'core'),
    ('core', 3, 'leg raise'), ('core', 3, 'russian twist'), ('core', 3, 'hollow'), ('core', 3, 'pilates'), ('core', 3, 'mountain climb'),
    ('cardio', 4, 'cardio'), ('cardio', 4, 'cycl'), ('cardio', 4, 'bik'), ('cardio', 4, 'swim'), ('cardio', 4, 'rowing'), ('cardio', 4, 'run'), ('cardio', 4, 'jog'),
    ('cardio', 4, 'walk'), ('cardio', 4, 'hik'), ('cardio', 4, 'sprint'), ('cardio', 4, 'skip'), ('cardio', 4, 'jump'), ('cardio', 4, 'burpee'), ('cardio', 4, 'stair'),
    ('cardio', 4, 'elliptical'), ('cardio', 4, 'treadmill'), ('cardio', 4, 'danc'), ('cardio', 4, 'skat'), ('cardio', 4, 'ski'), ('cardio', 4, 'boxing'))
INSERT INTO exercise_tags (exercise_id, tag)
SELECT id, ifnull(
    (SELECT tag FROM (
        SELECT tag, place FROM words WHERE instr(named.name, ' ' || word) > 0
        UNION ALL SELECT 'strength', 2 WHERE named.unit = 'weight') ORDER BY place LIMIT 1),
    iif(unit IN ('metres', 'kilometres') OR unit = 'reps' AND count_name <> '', 'cardio', 'strength'))
  FROM named;
