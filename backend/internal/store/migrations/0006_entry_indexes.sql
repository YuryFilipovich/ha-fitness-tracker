-- Graphs, streaks and Wrapped read one person's entries by date. The amounts are
-- part of the index, so the table itself is not needed for that.
CREATE INDEX exercise_entries_by_day
    ON exercise_entries (person_id, date, exercise_id, amount);

-- Finds the best set of an exercise, and the first day it was done, in one step.
CREATE INDEX exercise_entries_best_set
    ON exercise_entries (person_id, exercise_id, amount DESC, date)
    WHERE set_number IS NOT NULL;
