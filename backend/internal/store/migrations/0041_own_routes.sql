-- Routes that people make themselves. A journey on one has the route "own-" and the
-- number. Numbers are never used again, because browsers keep the maps.
CREATE TABLE journey_routes (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT    NOT NULL,
    length_m   INTEGER NOT NULL CHECK (length_m > 0),
    shape      TEXT    NOT NULL, -- a small drawing, as JSON
    stops      TEXT    NOT NULL, -- the milestones with the start and the end, as JSON
    created_by INTEGER REFERENCES people (id) ON DELETE SET NULL,
    client_key TEXT    NOT NULL UNIQUE,
    way        BLOB    NOT NULL  -- every point with its distance, as compressed JSON
);

-- In a race everyone walks the whole route on their own. It is a household journey
-- in everything else, so leaving the household ends it too.
ALTER TABLE journeys ADD COLUMN race INTEGER NOT NULL DEFAULT 0 CHECK (race IN (0, 1));
