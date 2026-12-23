-- Rest, sick and holiday days. They pause streaks: a gap on such a day ends nothing.
-- The household sees that a day was off. Why is only for whoever marked it: ha_user_id
-- is their Home Assistant login, or '' for a profile without one, which has no secrets.
CREATE TABLE days_off (
    person_id  INTEGER NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    date       TEXT    NOT NULL CHECK (date GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
    reason     TEXT    NOT NULL CHECK (reason IN ('rest', 'sick', 'holiday')),
    ha_user_id TEXT    NOT NULL,
    PRIMARY KEY (person_id, date)
);

-- Whether a person sees the buttons for days off. Switching it off keeps the marked days.
ALTER TABLE people ADD COLUMN days_off INTEGER NOT NULL DEFAULT 1 CHECK (days_off IN (0, 1));
