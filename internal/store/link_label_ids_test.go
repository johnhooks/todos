package store

import (
	"context"
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestLinkLabelIDs(t *testing.T) {
	t.Parallel()
	for _, upgrade := range []bool{false, true} {
		name := "fresh"
		if upgrade {
			name = "upgrade from version 3"
		}
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "todos.db")
			migrations, err := fs.Sub(embedded, "migrations")
			if err != nil {
				t.Fatal(err)
			}
			if upgrade {
				old := fstest.MapFS{}
				for _, file := range []string{"0001_initial.sql", "0002_soft_delete.sql", "0003_history.sql"} {
					body, err := fs.ReadFile(migrations, file)
					if err != nil {
						t.Fatal(err)
					}
					old[file] = &fstest.MapFile{Data: body}
				}
				migrations = old
			}
			s, err := open(ctx, path, migrations)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { s.Close() })
			exec := func(q string) {
				t.Helper()
				if _, err := s.db.ExecContext(ctx, q); err != nil {
					t.Fatal(err)
				}
			}
			exec(`INSERT INTO issues (id, title, created_at, updated_at)
				VALUES (7, 'Review sample', '2026-10-15T09:00:00Z', '2026-10-15T09:00:00Z')`)
			if upgrade {
				exec(`INSERT INTO labels (id, name) VALUES (11, 'Review')`)
			} else {
				exec(`INSERT INTO labels (id, name, name_key) VALUES (11, 'Review', fold('Review'))`)
			}
			exec(`INSERT INTO issue_labels (issue_id, label_id) VALUES (7, 11)`)
			exec(`INSERT INTO links (id, issue_id, kind, ref, url, title, state, detail, checked_at, created_at)
				VALUES (13, 7, 'github_pr', 'acme/repo#12', 'https://github.com/acme/repo/pull/12',
				'Sample change', 'open', '{"checks":"passing"}', '2026-10-15T10:00:00Z', '2026-10-15T09:00:00Z')`)
			// The store's own writes need columns later migrations add.
			exec(`INSERT INTO comments (id, issue_id, body, created_at) VALUES (17, 7, 'Review after checks', '2026-10-15T09:00:00Z')`)
			exec(`INSERT INTO changesets (id, at, op) VALUES (19, '2026-10-15T09:00:00Z', 'add_comment')`)
			exec(`INSERT INTO changes (changeset_id, kind, issue_id, comment_id) VALUES (19, 'comment_added', 7, 17)`)
			before := map[string]string{}
			// Later migrations add columns to changes; compare the ones it had.
			const changes = `(SELECT id, changeset_id, kind, issue_id, project_id, comment_id, fields FROM changes)`
			for _, table := range []string{"issues", oldProjects, oldLabels, "issue_labels", "links", "comments", changes, "changesets"} {
				before[table] = dump(t, s.db, table)
			}
			// Reopen twice: upgrading preserves data and a second open is a no-op.
			for range 2 {
				if err := s.Close(); err != nil {
					t.Fatal(err)
				}
				s, err = Open(ctx, path)
				if err != nil {
					t.Fatal(err)
				}
				if got := userVersion(t, s); got != latestVersion(t) {
					t.Fatalf("schema version = %d, want %d", got, latestVersion(t))
				}
				for table, want := range before {
					if got := dump(t, s.db, table); got != want {
						t.Fatalf("%s changed on reopen:\n%s\nwant:\n%s", table, got, want)
					}
				}
			}
			if n := count(t, s, `SELECT COUNT(*) FROM pragma_foreign_key_check`); n != 0 {
				t.Fatalf("foreign key violations: %d", n)
			}
			if n := count(t, s, `SELECT COUNT(*) FROM pragma_index_info('links_ref') WHERE name = 'ref'`); n != 1 {
				t.Fatal("links_ref index lost")
			}
			for _, tt := range []struct{ name, sql string }{
				{"label uniqueness", `INSERT INTO labels (name, name_key) VALUES ('review', fold('review'))`},
				{"link uniqueness", `INSERT INTO links (issue_id, kind, ref, url, created_at) SELECT issue_id, kind, ref, url, created_at FROM links`},
				{"link kind", `UPDATE links SET kind = 'unknown' WHERE id = 13`},
				{"link foreign key", `UPDATE links SET issue_id = 999 WHERE id = 13`},
				{"assignment foreign key", `UPDATE issue_labels SET label_id = 999 WHERE issue_id = 7`},
			} {
				t.Run(tt.name, func(t *testing.T) {
					if _, err := s.db.ExecContext(ctx, tt.sql); err == nil {
						t.Fatal("constraint no longer enforced")
					}
				})
			}
			if _, err := s.RemoveLink(ctx, 7, "acme/repo#12"); err != nil {
				t.Fatal(err)
			}
			// Labels have no deletion API. Exercise the allocation guarantee directly.
			exec(`DELETE FROM issue_labels WHERE label_id = 11`)
			exec(`DELETE FROM labels WHERE id = 11`)
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = Open(ctx, path)
			if err != nil {
				t.Fatal(err)
			}
			link, err := s.AddLink(ctx, 7, "https://github.com/acme/repo/pull/14")
			if err != nil {
				t.Fatal(err)
			}
			if link.ID <= 13 {
				t.Fatalf("link ID reused: %d", link.ID)
			}
			if err := s.AddLabel(ctx, 7, "Review"); err != nil {
				t.Fatal(err)
			}
			var labelID int64
			if err := s.db.QueryRow(`SELECT id FROM labels WHERE name = 'Review'`).Scan(&labelID); err != nil {
				t.Fatal(err)
			}
			if labelID <= 11 {
				t.Fatalf("label ID reused: %d", labelID)
			}
			if err := s.DeleteIssue(ctx, 7); err != nil {
				t.Fatal(err)
			}
			if err := s.PurgeIssue(ctx, 7); err != nil {
				t.Fatal(err)
			}
			issue := mustAdd(t, s, NewIssue{Title: "Another review"})
			next, err := s.AddLink(ctx, issue.ID, "https://github.com/acme/repo/pull/15")
			if err != nil {
				t.Fatal(err)
			}
			if next.ID <= link.ID {
				t.Fatalf("purged link ID reused: got %d, previous %d", next.ID, link.ID)
			}
		})
	}
}
