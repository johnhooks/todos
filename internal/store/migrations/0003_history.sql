-- History: one changeset per write, one change per record it touched.
-- changes has no foreign keys to the records it names: a project purge
-- records changes naming the purged project, and purges erase changes.
CREATE TABLE changesets (
  id     INTEGER PRIMARY KEY AUTOINCREMENT,
  at     TEXT NOT NULL,
  op     TEXT NOT NULL,
  via    TEXT,
  reason TEXT
);
CREATE INDEX changesets_at ON changesets(at);

CREATE TABLE changes (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  changeset_id INTEGER NOT NULL REFERENCES changesets(id),
  kind         TEXT NOT NULL,
  issue_id     INTEGER,
  project_id   INTEGER, -- set only on project changes
  comment_id   INTEGER,
  fields       TEXT NOT NULL DEFAULT '{}'
);
CREATE INDEX changes_changeset ON changes(changeset_id);
CREATE INDEX changes_issue     ON changes(issue_id);
CREATE INDEX changes_project   ON changes(project_id);

-- Rebuilt with AUTOINCREMENT so a purged id is never given out again and an
-- id in history always names the same record. Copying the ids sets
-- sqlite_sequence. The runner turns foreign keys off around this.
CREATE TABLE projects_new (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  name        TEXT NOT NULL UNIQUE COLLATE NOCASE,
  description TEXT NOT NULL DEFAULT '',
  status      TEXT NOT NULL DEFAULT 'active'
              CHECK (status IN ('active','paused','done','dropped')),
  target_on   TEXT,
  created_at  TEXT NOT NULL,
  updated_at  TEXT NOT NULL,
  closed_at   TEXT,
  deleted_at  TEXT
);
INSERT INTO projects_new (id, name, description, status, target_on, created_at, updated_at, closed_at, deleted_at)
  SELECT id, name, description, status, target_on, created_at, updated_at, closed_at, deleted_at FROM projects;
DROP TABLE projects;
ALTER TABLE projects_new RENAME TO projects;

CREATE TABLE issues_new (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  parent_id     INTEGER REFERENCES issues(id),
  project_id    INTEGER REFERENCES projects(id),
  title         TEXT NOT NULL,
  notes         TEXT NOT NULL DEFAULT '',
  status        TEXT NOT NULL DEFAULT 'open'
                CHECK (status IN ('open','waiting','done','dropped')),
  priority      INTEGER NOT NULL DEFAULT 0
                CHECK (priority BETWEEN 0 AND 4),
  waiting_on    TEXT,
  owed_to       TEXT,
  due_on        TEXT,
  snoozed_until TEXT,
  source        TEXT NOT NULL DEFAULT '',
  created_at    TEXT NOT NULL,
  updated_at    TEXT NOT NULL,
  closed_at     TEXT,
  deleted_at    TEXT,
  deleted_with  INTEGER
);
INSERT INTO issues_new (id, parent_id, project_id, title, notes, status, priority, waiting_on, owed_to, due_on,
                        snoozed_until, source, created_at, updated_at, closed_at, deleted_at, deleted_with)
  SELECT id, parent_id, project_id, title, notes, status, priority, waiting_on, owed_to, due_on,
         snoozed_until, source, created_at, updated_at, closed_at, deleted_at, deleted_with FROM issues;
DROP TABLE issues;
ALTER TABLE issues_new RENAME TO issues;
CREATE INDEX issues_status  ON issues(status);
CREATE INDEX issues_parent  ON issues(parent_id);
CREATE INDEX issues_project ON issues(project_id);

CREATE TABLE comments_new (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  issue_id   INTEGER NOT NULL REFERENCES issues(id),
  body       TEXT NOT NULL,
  created_at TEXT NOT NULL,
  deleted_at TEXT
);
INSERT INTO comments_new (id, issue_id, body, created_at, deleted_at)
  SELECT id, issue_id, body, created_at, deleted_at FROM comments;
DROP TABLE comments;
ALTER TABLE comments_new RENAME TO comments;
CREATE INDEX comments_issue ON comments(issue_id);
