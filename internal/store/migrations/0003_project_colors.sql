-- Every project is drawn in one of Live's clip colours, in the order new
-- projects take them. Projects made before colours take them in the order they
-- were made, coming round after the fourteenth; the default only satisfies
-- NOT NULL for those rows, since CreateProject always names a colour.
ALTER TABLE projects ADD COLUMN color TEXT NOT NULL DEFAULT 'rose';

UPDATE projects SET color = CASE (SELECT COUNT(*) FROM projects older WHERE older.id < projects.id) % 14
	WHEN 0 THEN 'rose' WHEN 1 THEN 'orange' WHEN 2 THEN 'ochre' WHEN 3 THEN 'yellow' WHEN 4 THEN 'lime'
	WHEN 5 THEN 'green' WHEN 6 THEN 'mint' WHEN 7 THEN 'aqua' WHEN 8 THEN 'sky' WHEN 9 THEN 'blue'
	WHEN 10 THEN 'lavender' WHEN 11 THEN 'violet' WHEN 12 THEN 'magenta' ELSE 'white' END;
