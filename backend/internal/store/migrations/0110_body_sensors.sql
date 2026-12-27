-- Body fat, and weight and body fat from sensors in Home Assistant.

-- Built anew, because one of the three is enough now and SQLite cannot change a CHECK.
CREATE TABLE body_measurements_new (
    person_id    INTEGER NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    ha_user_id   TEXT    NOT NULL,
    date         TEXT    NOT NULL CHECK (date GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
    weight_g     INTEGER CHECK (weight_g > 0),
    waist_mm     INTEGER CHECK (waist_mm > 0),
    fat_permille INTEGER CHECK (fat_permille > 0),
    -- 1 if a sensor gave the value. A later reading may replace it, but never one typed by hand.
    weight_auto  INTEGER NOT NULL DEFAULT 0,
    fat_auto     INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (person_id, ha_user_id, date),
    CHECK (weight_g IS NOT NULL OR waist_mm IS NOT NULL OR fat_permille IS NOT NULL)
);
INSERT INTO body_measurements_new (person_id, ha_user_id, date, weight_g, waist_mm)
    SELECT person_id, ha_user_id, date, weight_g, waist_mm FROM body_measurements;
DROP TABLE body_measurements;
ALTER TABLE body_measurements_new RENAME TO body_measurements;

-- Like the measurements, these belong to a login and not only to a profile.
CREATE TABLE body_sensors (
    person_id   INTEGER NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    ha_user_id  TEXT    NOT NULL,
    metric      TEXT    NOT NULL CHECK (metric IN ('weight', 'fat')),
    entity_id   TEXT    NOT NULL,
    -- The last reading that was dealt with, so that it is not taken for a new one. The
    -- time is only known if the sensor tells when it was measured.
    value       INTEGER,
    measured_at TEXT,
    PRIMARY KEY (person_id, ha_user_id, metric)
);
