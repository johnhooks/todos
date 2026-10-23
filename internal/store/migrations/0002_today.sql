-- The day an issue was picked for today, or null. It is kept until the issue
-- is unpicked, snoozed or closed, so a pick that carries over says since when.
ALTER TABLE issues ADD COLUMN today_since TEXT;
