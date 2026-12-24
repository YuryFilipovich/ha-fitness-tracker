-- The treasures of the weekly hunts that someone has opened. The hunts themselves follow
-- from the days. What was in a chest is saved, so that it stays when a day is corrected.
CREATE TABLE island_treasures (
    person_id INTEGER NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    week      TEXT    NOT NULL, -- the Monday of the hunt
    date      TEXT    NOT NULL, -- the day on which it was finished
    find      TEXT    NOT NULL, -- '' if there was nothing left to find
    PRIMARY KEY (person_id, week)
);
