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

-- The other end of a relation change, so a purge finds it without parsing fields.
ALTER TABLE changes ADD COLUMN related_id INTEGER;
CREATE INDEX changes_related ON changes(related_id);
