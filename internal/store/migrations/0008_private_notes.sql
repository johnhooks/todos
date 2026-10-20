-- What the owner keeps about a person that no agent reads; notes are the
-- shared kind.
ALTER TABLE people ADD COLUMN private_notes TEXT NOT NULL DEFAULT '';
