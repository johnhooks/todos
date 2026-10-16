package cli

import (
	"strings"
	"testing"
)

// TestProjectByNameAsByID runs each command once with a project's name and
// once with its id, and wants the same exit, output and error.
func TestProjectByNameAsByID(t *testing.T) {
	tests := []struct {
		name     string
		deleted  bool
		argv     func(ref string) []string
		wantCode int
		wantOut  string
		wantErr  string
	}{
		{name: "deleted project by name", deleted: true, argv: func(ref string) []string { return []string{"project", "show", ref} },
			wantOut: "deleted"},
		{name: "wrong state by name", argv: func(ref string) []string { return []string{"project", "restore", ref} },
			wantCode: 1, wantErr: "todos: Project 2 is not deleted."},
		{name: "restore by name", deleted: true, argv: func(ref string) []string { return []string{"project", "restore", ref} },
			wantOut: "Équipe"},
		{name: "purge by name", deleted: true, argv: func(ref string) []string { return []string{"project", "purge", ref, "--yes"} },
			wantOut: "Purged project 2, Équipe."},
		{name: "rm a deleted project by name", deleted: true, argv: func(ref string) []string { return []string{"project", "rm", ref} },
			wantCode: 1, wantErr: "deleted"},
		{name: "list a deleted project's issues by name", deleted: true, argv: func(ref string) []string { return []string{"list", "--project", ref} },
			wantOut: "In Équipe"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var results [2]result
			for i, ref := range []string{"ÉQUIPE", "2"} {
				newDB(t)
				mustRun(t, "project", "add", "Billing")
				mustRun(t, "project", "add", "Équipe")
				mustRun(t, "add", "In Équipe", "--project", "2")
				if tt.deleted {
					mustRun(t, "project", "rm", "2")
				}
				results[i] = run(t, tt.argv(ref)...)
			}
			byName, byID := results[0], results[1]
			if byName != byID {
				t.Errorf("by name: exit %d\n%s%s\nby id: exit %d\n%s%s", byName.code, byName.stdout, byName.stderr, byID.code, byID.stdout, byID.stderr)
			}
			if byName.code != tt.wantCode || !strings.Contains(byName.stdout, tt.wantOut) || !strings.Contains(byName.stderr, tt.wantErr) {
				t.Errorf("exit %d stdout %q stderr %q; want %d, %q and %q", byName.code, byName.stdout, byName.stderr, tt.wantCode, tt.wantOut, tt.wantErr)
			}
		})
	}
}

func TestListMissingProject(t *testing.T) {
	newDB(t)
	r := run(t, "list", "--project", "99")
	if r.code != 1 || r.stderr != "todos: Project 99 does not exist.\n" || r.stdout != "" {
		t.Errorf("exit %d stdout %q stderr %q; want 1 and Project 99 does not exist.", r.code, r.stdout, r.stderr)
	}
}

func TestProjectNameOfDigits(t *testing.T) {
	newDB(t)
	r := run(t, "project", "add", "2026")
	if r.code != 1 || !strings.Contains(r.stderr, "cannot be only digits") {
		t.Errorf("exit %d stderr %q; want it rejected", r.code, r.stderr)
	}
	mustRun(t, "project", "add", "Plan 2026")
}
