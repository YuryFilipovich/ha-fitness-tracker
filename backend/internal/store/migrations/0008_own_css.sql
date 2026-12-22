-- The person's own CSS. No row means the app's own look.
CREATE TABLE own_css (
    person_id INTEGER PRIMARY KEY REFERENCES people (id) ON DELETE CASCADE,
    css       TEXT    NOT NULL CHECK (css <> '')
);
