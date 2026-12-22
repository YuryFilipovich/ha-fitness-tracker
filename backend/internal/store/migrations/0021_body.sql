-- Weight and waist. They belong to a Home Assistant login and not only to a profile:
-- a profile can be handed to another login in Settings, the measurements must not be.

-- Logins that switched measurements on. No row means off; what was entered is kept.
CREATE TABLE body_people (
    person_id  INTEGER NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    ha_user_id TEXT    NOT NULL,
    PRIMARY KEY (person_id, ha_user_id)
);

CREATE TABLE body_measurements (
    person_id  INTEGER NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    ha_user_id TEXT    NOT NULL,
    date       TEXT    NOT NULL CHECK (date GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
    weight_g   INTEGER CHECK (weight_g > 0),
    waist_mm   INTEGER CHECK (waist_mm > 0),
    PRIMARY KEY (person_id, ha_user_id, date),
    CHECK (weight_g IS NOT NULL OR waist_mm IS NOT NULL)
);
