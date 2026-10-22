-- The schema as designed. Until real items are stored, a change to it edits
-- this file and local databases are recreated; after that, each change is a
-- new migration that keeps the data.
--
-- Every id is AUTOINCREMENT, so a removed or purged id is never given out
-- again and an id in history always names the same record.
--
-- Names are unique ignoring case in any script. NOCASE folds ASCII only, so
-- uniqueness is on name_key, written by the store as fold(name).

CREATE TABLE projects (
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
  due_on        TEXT,
  snoozed_until TEXT,
  source        TEXT NOT NULL DEFAULT '',
  created_at    TEXT NOT NULL,
  updated_at    TEXT NOT NULL,
  closed_at     TEXT,
  deleted_at    TEXT,
  -- The issue whose delete marked this one, so a restore brings back only
  -- the issues that went with it.
  deleted_with  INTEGER
);
CREATE INDEX issues_status  ON issues(status);
CREATE INDEX issues_parent  ON issues(parent_id);
CREATE INDEX issues_project ON issues(project_id);

CREATE TABLE labels (
  id       INTEGER PRIMARY KEY AUTOINCREMENT,
  name     TEXT NOT NULL,
  name_key TEXT NOT NULL UNIQUE
);

CREATE TABLE issue_labels (
  issue_id INTEGER NOT NULL REFERENCES issues(id),
  label_id INTEGER NOT NULL REFERENCES labels(id),
  PRIMARY KEY (issue_id, label_id)
);

CREATE TABLE links (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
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

-- People issues wait on or are owed to.
CREATE TABLE people (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  name          TEXT NOT NULL,
  name_key      TEXT NOT NULL UNIQUE,
  notes         TEXT NOT NULL DEFAULT '',
  -- What the owner keeps about a person that no agent reads.
  private_notes TEXT NOT NULL DEFAULT '',
  created_at    TEXT NOT NULL,
  updated_at    TEXT NOT NULL,
  deleted_at    TEXT
);

-- A person's ids in the services the work lives in, any number in each. The
-- key is the value as matched: folded for email and GitHub, so each is unique
-- ignoring case, and as stored for Linear and Slack. Each names one person,
-- deleted people included, so a restore cannot collide.
CREATE TABLE person_identities (
  person_id INTEGER NOT NULL REFERENCES people(id),
  service   TEXT NOT NULL CHECK (service IN ('email','github','linear','slack')),
  value     TEXT NOT NULL,
  value_key TEXT NOT NULL,
  PRIMARY KEY (service, value_key)
);
CREATE INDEX person_identities_person ON person_identities(person_id, service);

-- Who an issue waits on and who it is owed to. The role is in the key, so a
-- person is in each set once and may be in both.
CREATE TABLE issue_people (
  issue_id  INTEGER NOT NULL REFERENCES issues(id),
  person_id INTEGER NOT NULL REFERENCES people(id),
  role      TEXT NOT NULL CHECK (role IN ('waiting_on','owed_to')),
  PRIMARY KEY (issue_id, role, person_id)
);
CREATE INDEX issue_people_person ON issue_people(person_id);

-- History: one changeset per write, one change per record it touched.
CREATE TABLE changesets (
  id     INTEGER PRIMARY KEY AUTOINCREMENT,
  at     TEXT NOT NULL,
  op     TEXT NOT NULL,
  via    TEXT,
  reason TEXT
);
CREATE INDEX changesets_at ON changesets(at);

-- changes has no foreign keys to the records it names: a purge records
-- changes naming the record it removes, and purges erase changes.
CREATE TABLE changes (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  changeset_id INTEGER NOT NULL REFERENCES changesets(id),
  kind         TEXT NOT NULL,
  issue_id     INTEGER,
  project_id   INTEGER, -- set only on project changes
  person_id    INTEGER, -- set only on person changes
  comment_id   INTEGER,
  -- The other end of a relation change, so a purge finds it without parsing
  -- fields.
  related_id   INTEGER,
  fields       TEXT NOT NULL DEFAULT '{}'
);
CREATE INDEX changes_changeset ON changes(changeset_id);
CREATE INDEX changes_issue     ON changes(issue_id);
CREATE INDEX changes_project   ON changes(project_id);
CREATE INDEX changes_person    ON changes(person_id);
CREATE INDEX changes_related   ON changes(related_id);
