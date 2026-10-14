CREATE TABLE projects (
  id          INTEGER PRIMARY KEY,
  name        TEXT NOT NULL UNIQUE COLLATE NOCASE,
  description TEXT NOT NULL DEFAULT '',
  status      TEXT NOT NULL DEFAULT 'active'
              CHECK (status IN ('active','paused','done','dropped')),
  target_on   TEXT,
  created_at  TEXT NOT NULL,
  updated_at  TEXT NOT NULL,
  closed_at   TEXT
);

CREATE TABLE issues (
  id            INTEGER PRIMARY KEY,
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
  closed_at     TEXT
);
CREATE INDEX issues_status  ON issues(status);
CREATE INDEX issues_parent  ON issues(parent_id);
CREATE INDEX issues_project ON issues(project_id);

CREATE TABLE labels (
  id   INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE COLLATE NOCASE
);
CREATE TABLE issue_labels (
  issue_id INTEGER NOT NULL REFERENCES issues(id),
  label_id INTEGER NOT NULL REFERENCES labels(id),
  PRIMARY KEY (issue_id, label_id)
);

CREATE TABLE links (
  id         INTEGER PRIMARY KEY,
  issue_id   INTEGER NOT NULL REFERENCES issues(id),
  kind       TEXT NOT NULL CHECK (kind IN
             ('github_pr','github_issue','linear_issue','slack_thread','file','url')),
  ref        TEXT NOT NULL,
  url        TEXT NOT NULL,
  title      TEXT,
  state      TEXT,
  detail     TEXT,
  checked_at TEXT,
  created_at TEXT NOT NULL,
  UNIQUE (issue_id, ref)
);
CREATE INDEX links_ref ON links(ref);

CREATE TABLE comments (
  id         INTEGER PRIMARY KEY,
  issue_id   INTEGER NOT NULL REFERENCES issues(id),
  body       TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX comments_issue ON comments(issue_id);
