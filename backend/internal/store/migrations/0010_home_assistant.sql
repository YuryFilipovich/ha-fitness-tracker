-- What the app shows and sends outside its own screens. Everything is off without a
-- row, and each person decides for themselves.

-- Sensors in Home Assistant. The name part is kept when the person is renamed or
-- switches the sensors off, so that dashboards and automations keep working.
CREATE TABLE published_sensors (
    person_id INTEGER PRIMARY KEY REFERENCES people (id) ON DELETE CASCADE,
    name_part TEXT    NOT NULL UNIQUE CHECK (name_part <> ''),
    wanted    INTEGER NOT NULL CHECK (wanted IN (0, 1)),
    present   INTEGER NOT NULL CHECK (present IN (0, 1)) -- still has to be removed when not wanted
);

-- Notifications on the person's own phone. Without a phone nothing is sent.
CREATE TABLE reminders (
    person_id    INTEGER PRIMARY KEY REFERENCES people (id) ON DELETE CASCADE,
    phone        TEXT    NOT NULL, -- the notify action, such as mobile_app_example_phone
    steps        INTEGER NOT NULL CHECK (steps IN (0, 1)),
    steps_at     TEXT    NOT NULL,
    streak       INTEGER NOT NULL CHECK (streak IN (0, 1)),
    streak_at    TEXT    NOT NULL,
    summary      INTEGER NOT NULL CHECK (summary IN (0, 1)),
    -- The last day on which each one was dealt with.
    steps_done   TEXT    NOT NULL DEFAULT '',
    streak_done  TEXT    NOT NULL DEFAULT '',
    summary_done TEXT    NOT NULL DEFAULT '',
    -- The reminder that is still on the phone, and its day.
    shown        TEXT    NOT NULL DEFAULT '' CHECK (shown IN ('', 'steps', 'streak')),
    shown_day    TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE weekly_summaries (
    person_id INTEGER PRIMARY KEY REFERENCES people (id) ON DELETE CASCADE,
    wanted    INTEGER NOT NULL CHECK (wanted IN (0, 1)),
    ready_at  TEXT    NOT NULL,            -- time on Sunday, HH:MM
    seen      TEXT    NOT NULL DEFAULT ''  -- Monday of the newest summary that was opened
);
