ALTER TABLE issues   ADD COLUMN deleted_at   TEXT;
-- The id of the issue whose delete marked this one, so a restore brings back
-- only the rows that went with it.
ALTER TABLE issues   ADD COLUMN deleted_with INTEGER;
ALTER TABLE projects ADD COLUMN deleted_at   TEXT;
ALTER TABLE comments ADD COLUMN deleted_at   TEXT;
