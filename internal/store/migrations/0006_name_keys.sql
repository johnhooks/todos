-- Names are unique ignoring case in any script. NOCASE folds ASCII only, so
-- uniqueness moves to name_key, written by the store as fold(name). If two
-- existing names fold alike, the insert fails and the whole upgrade with it.
-- The migration runner disables foreign keys and checks them before commit.
CREATE TABLE projects_new (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  name        TEXT NOT NULL,
  name_key    TEXT NOT NULL UNIQUE,
  description TEXT NOT NULL DEFAULT '',
  status      TEXT NOT NULL DEFAULT 'active'
              CHECK (status IN ('active','paused','done','dropped')),
  target_on   TEXT,
  created_at  TEXT NOT NULL,
  updated_at  TEXT NOT NULL,
  closed_at   TEXT,
  deleted_at  TEXT
);
INSERT INTO projects_new (id, name, name_key, description, status, target_on, created_at, updated_at, closed_at, deleted_at)
  SELECT id, name, fold(name), description, status, target_on, created_at, updated_at, closed_at, deleted_at FROM projects;
DROP TABLE projects;
ALTER TABLE projects_new RENAME TO projects;

CREATE TABLE labels_new (
  id       INTEGER PRIMARY KEY AUTOINCREMENT,
  name     TEXT NOT NULL,
  name_key TEXT NOT NULL UNIQUE
);
INSERT INTO labels_new (id, name, name_key) SELECT id, name, fold(name) FROM labels;
DROP TABLE labels;
ALTER TABLE labels_new RENAME TO labels;
