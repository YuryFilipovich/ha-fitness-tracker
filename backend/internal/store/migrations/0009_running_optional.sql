-- Whether a person sees the Running tab and everything else about runs. Switching it
-- off keeps the saved runs. It starts on, so that nobody loses the tab in an update.
ALTER TABLE people ADD COLUMN running INTEGER NOT NULL DEFAULT 1 CHECK (running IN (0, 1));
