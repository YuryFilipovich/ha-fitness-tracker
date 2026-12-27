-- Journeys by bike. They count only distances logged for exercises that are rides, and
-- never what someone walks. Every journey there is stays one on foot.
ALTER TABLE journeys ADD COLUMN ride INTEGER NOT NULL DEFAULT 0 CHECK (ride IN (0, 1));

-- Whether the distances of an exercise count for journeys by bike.
ALTER TABLE exercises ADD COLUMN ride INTEGER NOT NULL DEFAULT 0 CHECK (ride IN (0, 1));

-- The same as suggestRide in the form suggests for a new exercise.
UPDATE exercises SET ride = 1
 WHERE unit IN ('metres', 'kilometres')
   AND (' ' || replace(lower(name), '-', ' ') GLOB '* cycl*'
     OR ' ' || replace(lower(name), '-', ' ') GLOB '* bik*'
     OR ' ' || replace(lower(name), '-', ' ') GLOB '* spinning*');
