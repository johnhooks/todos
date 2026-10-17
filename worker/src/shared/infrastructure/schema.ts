import type { Migration } from "./migrations";

// The whole data model as one first migration, ported from the Go store's six.
// Names are unique ignoring ASCII case through COLLATE NOCASE, which is all
// the folding this app needs. AUTOINCREMENT keeps a removed record's id from
// being given out again, so an id in history always names the same record.
const initial = `
CREATE TABLE schema_version (version INTEGER NOT NULL);

CREATE TABLE projects (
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

CREATE TABLE issues (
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
  -- The issue whose delete marked this one, so a restore brings back only the
  -- rows that went with it.
  deleted_with  INTEGER
);
CREATE INDEX issues_status  ON issues(status);
CREATE INDEX issues_parent  ON issues(parent_id);
CREATE INDEX issues_project ON issues(project_id);

CREATE TABLE labels (
  id   INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL UNIQUE COLLATE NOCASE
);

CREATE TABLE issue_labels (
  issue_id INTEGER NOT NULL REFERENCES issues(id),
  label_id INTEGER NOT NULL REFERENCES labels(id),
  PRIMARY KEY (issue_id, label_id)
);

CREATE TABLE links (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  issue_id      INTEGER NOT NULL REFERENCES issues(id),
  kind          TEXT NOT NULL CHECK (kind IN
                ('github_pr','github_issue','linear_issue','slack_thread','file','url')),
  ref           TEXT NOT NULL,
  url           TEXT NOT NULL,
  title         TEXT,
  state         TEXT,
  detail        TEXT,
  checked_at    TEXT,
  -- Why the last refresh failed, so a broken token shows instead of state
  -- going quietly stale. Cleared by the next successful refresh.
  refresh_error TEXT,
  created_at    TEXT NOT NULL,
  UNIQUE (issue_id, ref)
);
CREATE INDEX links_ref ON links(ref);

CREATE TABLE comments (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  issue_id   INTEGER NOT NULL REFERENCES issues(id),
  body       TEXT NOT NULL,
  created_at TEXT NOT NULL,
  deleted_at TEXT
);
CREATE INDEX comments_issue ON comments(issue_id);

-- issue_id is the side the kind reads from: it blocks, or it is the duplicate.
-- A related pair is stored lower id first, so every pair has one spelling.
CREATE TABLE issue_relations (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  issue_id   INTEGER NOT NULL REFERENCES issues(id),
  related_id INTEGER NOT NULL REFERENCES issues(id),
  kind       TEXT NOT NULL CHECK (kind IN ('blocks','related','duplicate')),
  created_at TEXT NOT NULL,
  CHECK (issue_id != related_id)
);
-- At most one relation per pair, in either direction.
CREATE UNIQUE INDEX issue_relations_pair
  ON issue_relations(MIN(issue_id, related_id), MAX(issue_id, related_id));
CREATE INDEX issue_relations_related ON issue_relations(related_id);

-- History: one changeset per write, one change per record it touched. changes
-- has no foreign keys to the records it names, since purges erase changes and
-- a project purge records changes naming the purged project.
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
  related_id   INTEGER, -- the other issue of a relation change
  fields       TEXT NOT NULL DEFAULT '{}'
);
CREATE INDEX changes_changeset ON changes(changeset_id);
CREATE INDEX changes_issue     ON changes(issue_id);
CREATE INDEX changes_project   ON changes(project_id);
CREATE INDEX changes_related   ON changes(related_id);
`;

export const schema: readonly Migration[] = [{ version: 1, sql: initial }];
