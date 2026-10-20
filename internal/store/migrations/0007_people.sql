-- People issues wait on or are owed to, each known by an id in the services
-- the work lives in. The keys hold the folded name, email and GitHub login,
-- written by the store, so each is unique ignoring case in any script; a
-- person without an identity holds NULL, which a unique column allows many of.
CREATE TABLE people (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  name       TEXT NOT NULL,
  name_key   TEXT NOT NULL UNIQUE,
  email      TEXT,
  email_key  TEXT UNIQUE,
  github     TEXT,
  github_key TEXT UNIQUE,
  linear_id  TEXT UNIQUE,
  slack_id   TEXT UNIQUE,
  notes      TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  deleted_at TEXT
);

-- Set only on person changes, as project_id is on project changes.
ALTER TABLE changes ADD COLUMN person_id INTEGER;
CREATE INDEX changes_person ON changes(person_id);
