-- How the pages are set up, kept by key: not issue data, so no history, no
-- revision and no changeset.
CREATE TABLE preferences (
  key        TEXT PRIMARY KEY,
  value      TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
