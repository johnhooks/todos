-- The status check gains someday. SQLite cannot change a check in place, so the
-- table is rebuilt with its columns in their order; the runner turns foreign
-- keys off for it and checks them before committing.
CREATE TABLE issues_new (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  parent_id     INTEGER REFERENCES issues(id),
  project_id    INTEGER REFERENCES projects(id),
  title         TEXT NOT NULL,
  notes         TEXT NOT NULL DEFAULT '',
  status        TEXT NOT NULL DEFAULT 'open'
                CHECK (status IN ('open','doing','waiting','someday','done','dropped')),
  priority      INTEGER NOT NULL DEFAULT 0
                CHECK (priority BETWEEN 0 AND 4),
  due_on        TEXT,
  snoozed_until TEXT,
  source        TEXT NOT NULL DEFAULT '',
  created_at    TEXT NOT NULL,
  updated_at    TEXT NOT NULL,
  closed_at     TEXT,
  deleted_at    TEXT,
  -- The issue whose delete marked this one, so a restore brings back only
  -- the issues that went with it.
  deleted_with  INTEGER,
  today_since   TEXT,
  revision      INTEGER NOT NULL DEFAULT 1
                CHECK (typeof(revision) = 'integer' AND revision BETWEEN 1 AND 9007199254740991)
);

INSERT INTO issues_new (id, parent_id, project_id, title, notes, status, priority, due_on, snoozed_until,
                        source, created_at, updated_at, closed_at, deleted_at, deleted_with, today_since, revision)
SELECT id, parent_id, project_id, title, notes, status, priority, due_on, snoozed_until,
       source, created_at, updated_at, closed_at, deleted_at, deleted_with, today_since, revision
FROM issues;

-- AUTOINCREMENT never gives an id twice, a purged issue's included, but the
-- copy leaves the sequence at the highest id still stored, or unset when every
-- issue was purged. The old sequence is never below any id, so it carries over.
DELETE FROM sqlite_sequence WHERE name = 'issues_new';
INSERT INTO sqlite_sequence (name, seq) SELECT 'issues_new', seq FROM sqlite_sequence WHERE name = 'issues';

DROP TABLE issues;
ALTER TABLE issues_new RENAME TO issues;

CREATE INDEX issues_status  ON issues(status);
CREATE INDEX issues_parent  ON issues(parent_id);
CREATE INDEX issues_project ON issues(project_id);
