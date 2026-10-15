-- Preserve existing IDs while making future allocations non-reusable.
-- The migration runner disables foreign keys and checks them before commit.
CREATE TABLE labels_new (
  id   INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL UNIQUE COLLATE NOCASE
);
INSERT INTO labels_new (id, name) SELECT id, name FROM labels;
DROP TABLE labels;
ALTER TABLE labels_new RENAME TO labels;

CREATE TABLE links_new (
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
INSERT INTO links_new (id, issue_id, kind, ref, url, title, state, detail, checked_at, created_at)
  SELECT id, issue_id, kind, ref, url, title, state, detail, checked_at, created_at FROM links;
DROP TABLE links;
ALTER TABLE links_new RENAME TO links;
CREATE INDEX links_ref ON links(ref);
