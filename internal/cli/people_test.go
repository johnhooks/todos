package cli

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func personJSON(t *testing.T, argv ...string) personOut {
	t.Helper()
	return decode[personOut](t, mustRun(t, append(append([]string{"person"}, argv...), "--json")...).stdout)
}

func TestPeople(t *testing.T) {
	t.Run("adding a person", func(t *testing.T) {
		newDB(t)
		out := mustRun(t, "person", "add", "Sam Lee", "--github", "@samlee", "--slack-id", "u0123abcd").stdout
		if !strings.Contains(out, "Sam Lee") || !strings.Contains(out, "samlee") || !strings.Contains(out, "U0123ABCD") {
			t.Errorf("output = %q, want Sam Lee with samlee and U0123ABCD", out)
		}
	})

	t.Run("finding someone by an identity", func(t *testing.T) {
		newDB(t)
		mustRun(t, "person", "add", "Sam Lee", "--github", "samlee")
		mustRun(t, "person", "add", "Alex Kim")
		page := decode[pageOut[personOut]](t, mustRun(t, "person", "list", "--github", "@SamLee", "--json").stdout)
		if len(page.Items) != 1 || page.Items[0].Name != "Sam Lee" {
			t.Errorf("people = %+v, want only Sam Lee", page.Items)
		}
	})

	t.Run("Clearing an identity", func(t *testing.T) {
		newDB(t)
		mustRun(t, "person", "add", "Sam Lee", "--github", "samlee", "--email", "sam@example.com")
		p := personJSON(t, "edit", "sam lee", "--email", "")
		if len(p.Email) != 0 || !slices.Equal(p.GitHub, []string{"samlee"}) {
			t.Errorf("person = %+v, want no email and the GitHub login kept", p)
		}
	})

	t.Run("Two emails", func(t *testing.T) {
		newDB(t)
		out := mustRun(t, "person", "add", "Sam Lee", "--email", "sam@example.com", "--email", "sam@home.example").stdout
		if !strings.Contains(out, "Sam Lee") || !strings.Contains(out, "sam@example.com, sam@home.example") {
			t.Errorf("output = %q, want Sam Lee with both emails joined", out)
		}
	})

	t.Run("an empty email among others", func(t *testing.T) {
		newDB(t)
		mustRun(t, "person", "add", "Sam Lee", "--email", "sam@example.com")
		if r := run(t, "person", "edit", "sam lee", "--email", "sam@home.example", "--email", ""); r.code != 2 {
			t.Errorf("exit %d, stderr %q; want 2", r.code, r.stderr)
		}
		if p := personJSON(t, "show", "sam lee"); !slices.Equal(p.Email, []string{"sam@example.com"}) {
			t.Errorf("emails = %q, want them unchanged", p.Email)
		}
	})

	t.Run("notes from standard input", func(t *testing.T) {
		newDB(t)
		p := personJSON(t, "add", "Sam Lee")
		r := runWith(t, context.Background(), "Prefers async reviews\n", time.Now, "person", "edit", itoa(p.ID), "--notes", "-")
		if r.code != 0 {
			t.Fatalf("exit %d: %s", r.code, r.stderr)
		}
		if got := personJSON(t, "show", itoa(p.ID)).Notes; got != "Prefers async reviews" {
			t.Errorf("notes = %q", got)
		}
	})

	t.Run("private notes shown apart", func(t *testing.T) {
		newDB(t)
		p := personJSON(t, "add", "Sam Lee", "--notes", "Owns the billing service", "--private-notes", "Ready for a lead role")
		out := mustRun(t, "person", "show", itoa(p.ID)).stdout
		notes, private := strings.Index(out, "\nNotes:\n  Owns the billing service"), strings.Index(out, "\nPrivate notes:\n  Ready for a lead role")
		if notes < 0 || private < notes {
			t.Errorf("show =\n%s\nwant the notes, then the private notes under their own heading", out)
		}
		if p.PrivateNotes != "Ready for a lead role" {
			t.Errorf("JSON private_notes = %q", p.PrivateNotes)
		}
	})

	t.Run("both notes from standard input", func(t *testing.T) {
		newDB(t)
		p := personJSON(t, "add", "Sam Lee", "--notes", "kept")
		r := runWith(t, context.Background(), "new\n", time.Now, "person", "edit", itoa(p.ID), "--notes", "-", "--private-notes", "-")
		if r.code != 2 {
			t.Errorf("exit %d, stderr %q; want 2", r.code, r.stderr)
		}
		if got := personJSON(t, "show", itoa(p.ID)); got.Notes != "kept" || got.PrivateNotes != "" {
			t.Errorf("person = %+v, want it unchanged", got)
		}
		if r := runWith(t, context.Background(), "new\n", time.Now, "person", "add", "Alex Kim", "--notes", "-", "--private-notes", "-"); r.code != 2 {
			t.Errorf("add: exit %d, stderr %q; want 2", r.code, r.stderr)
		}
	})

	t.Run("purge without confirmation", func(t *testing.T) {
		newDB(t)
		p := personJSON(t, "add", "Sam Lee")
		mustRun(t, "person", "rm", itoa(p.ID))
		if r := run(t, "person", "purge", itoa(p.ID)); r.code != 2 || !strings.Contains(r.stderr, "--yes") {
			t.Errorf("exit %d, stderr %q; want 2 asking for --yes", r.code, r.stderr)
		}
		mustRun(t, "person", "show", itoa(p.ID))
		mustRun(t, "person", "purge", itoa(p.ID), "--yes")
		if r := run(t, "person", "show", itoa(p.ID)); r.code != 1 {
			t.Errorf("show after purge exit %d, want 1", r.code)
		}
	})

	t.Run("paged people", func(t *testing.T) {
		newDB(t)
		for _, name := range []string{"Eve", "Ann", "Dan", "Bea", "Cal"} {
			mustRun(t, "person", "add", name)
		}
		out := mustRun(t, "person", "list", "--per-page", "2").stdout
		lines := strings.Split(strings.TrimSpace(out), "\n")
		if len(lines) != 4 || !strings.Contains(lines[1], "Ann") || !strings.Contains(lines[2], "Bea") || lines[3] != "Page 1 of 3, 5 people." {
			t.Errorf("output =\n%s\nwant Ann and Bea, then Page 1 of 3, 5 people.", out)
		}
	})

	t.Run("What waits on a person", func(t *testing.T) {
		newDB(t)
		sam := itoa(addPeople(t, "Sam Lee")["Sam Lee"])
		waiting := addJSON(t, "Review acme/repo#12", "--wait-on", sam)
		snoozed := addJSON(t, "Send the notes", "--owed-to", sam, "--snooze", "2099-01-01")
		done := addJSON(t, "Ship the fix", "--owed-to", sam)
		mustRun(t, "done", itoa(done.ID))
		addJSON(t, "Not about Sam")
		out := mustRun(t, "person", "show", sam).stdout
		if !strings.Contains(out, waiting.Title) || !strings.Contains(out, "snoozed until 2099-01-01") ||
			strings.Contains(out, done.Title) || strings.Contains(out, "Not about Sam") {
			t.Errorf("show =\n%s\nwant the waiting issue and the snoozed one, shown as snoozed, and no others", out)
		}
		got := decode[personDetailOut](t, mustRun(t, "person", "show", sam, "--json").stdout)
		if want := []string{waiting.Title, snoozed.Title}; !slices.Equal(titles(got.Issues), want) {
			t.Errorf("issues = %v, want %v", titles(got.Issues), want)
		}
	})

	t.Run("edit with no field", func(t *testing.T) {
		newDB(t)
		mustRun(t, "person", "add", "Sam Lee")
		if r := run(t, "person", "edit", "sam lee"); r.code != 2 {
			t.Errorf("exit %d, want 2", r.code)
		}
	})
}

// TestPersonByNameAsByID runs each command once with a person's name and
// once with their id, and wants the same exit, output and error.
func TestPersonByNameAsByID(t *testing.T) {
	tests := []struct {
		name     string
		deleted  bool
		argv     func(ref string) []string
		wantCode int
		wantOut  string
		wantErr  string
	}{
		{name: "deleted person by name", deleted: true, argv: func(ref string) []string { return []string{"person", "show", ref} },
			wantOut: "deleted"},
		{name: "wrong state by name", argv: func(ref string) []string { return []string{"person", "restore", ref, "--json"} },
			wantCode: 1, wantErr: `"code":"person_not_deleted"`},
		{name: "Waiting on someone by name", argv: func(ref string) []string { return []string{"wait", "1", "--on", ref} },
			wantOut: "waiting on Sam Lee"},
		{name: "listing by name", argv: func(ref string) []string { return []string{"list", "--person", ref} },
			wantOut: "owed to Sam Lee"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var results [2]result
			for i, ref := range []string{"sam lee", "2"} {
				newDB(t)
				mustRun(t, "person", "add", "Alex Kim")
				mustRun(t, "person", "add", "Sam Lee")
				mustRun(t, "add", "Review acme/repo#12")
				mustRun(t, "add", "Send the notes", "--owed-to", "2")
				if tt.deleted {
					mustRun(t, "person", "rm", "2")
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

	t.Run("unknown person", func(t *testing.T) {
		newDB(t)
		r := run(t, "person", "show", "Nobody", "--json")
		if r.code != 1 || !strings.Contains(r.stderr, `"code":"person_not_found"`) {
			t.Errorf("exit %d, stderr %q; want 1 and person_not_found", r.code, r.stderr)
		}
	})

	t.Run("Missing id in a list", func(t *testing.T) {
		newDB(t)
		r := run(t, "list", "--person", "99")
		if r.code != 1 || !strings.Contains(r.stderr, "Person 99 does not exist.") {
			t.Errorf("exit %d, stderr %q; want 1 saying person 99 does not exist", r.code, r.stderr)
		}
	})
}

func TestPersonAsJSON(t *testing.T) {
	newDB(t)
	mustRun(t, "person", "add", "Alex Kim")
	mustRun(t, "person", "add", "Jo Park")
	mustRun(t, "person", "add", "Sam Lee", "--github", "samlee")
	out := mustRun(t, "person", "show", "3", "--json").stdout
	got := decode[map[string]any](t, out)
	if got["revision"] != float64(1) || got["id"] != float64(3) || got["name"] != "Sam Lee" || !reflect.DeepEqual(got["github"], []any{"samlee"}) {
		t.Errorf("person = %s", out)
	}
	if _, ok := got["email"]; ok {
		t.Errorf("person %s has an email key, want it left out", out)
	}
}
