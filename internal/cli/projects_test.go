package cli

import (
	"slices"
	"strings"
	"testing"
)

func projectJSON(t *testing.T, argv ...string) projectOut {
	t.Helper()
	return decode[projectOut](t, mustRun(t, append(append([]string{"project"}, argv...), "--json")...).stdout)
}

func projectNames(t *testing.T, argv ...string) []string {
	t.Helper()
	ps := decode[[]projectOut](t, mustRun(t, append(append([]string{"project", "list"}, argv...), "--json")...).stdout)
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.Name
	}
	return out
}

func TestProjects(t *testing.T) {
	t.Run("add and show", func(t *testing.T) {
		newDB(t)
		p := projectJSON(t, "add", "Billing", "--target", "2026-11-30", "--description", "Move billing")
		if p.Name != "Billing" || p.Status != "active" || p.TargetOn != "2026-11-30" || p.Description != "Move billing" {
			t.Fatalf("got %+v", p)
		}
		addJSON(t, "Draft plan", "--project", "billing")
		closed := addJSON(t, "Old", "--project", "billing")
		mustRun(t, "done", itoa(closed.ID))

		d := decode[projectDetailOut](t, mustRun(t, "project", "show", "BILLING", "--json").stdout)
		if d.OpenIssues != 1 || d.ClosedIssues != 1 || !slices.Equal(titles(d.Issues), []string{"Draft plan"}) {
			t.Errorf("got %d open, %d closed, issues %v; want 1, 1, Draft plan", d.OpenIssues, d.ClosedIssues, titles(d.Issues))
		}
		if out := mustRun(t, "project", "show", "Billing").stdout; !strings.Contains(out, "Draft plan") || !strings.Contains(out, "Move billing") {
			t.Errorf("text show lacks the issue or description:\n%s", out)
		}
	})

	t.Run("list filters", func(t *testing.T) {
		newDB(t)
		projectJSON(t, "add", "Active")
		projectJSON(t, "add", "Paused", "--status", "paused")
		projectJSON(t, "add", "Done", "--status", "done")
		gone := projectJSON(t, "add", "Gone")
		mustRun(t, "project", "rm", itoa(gone.ID))

		tests := []struct {
			name string
			argv []string
			want []string
		}{
			{name: "default", want: []string{"Active", "Paused"}},
			{name: "status", argv: []string{"--status", "done"}, want: []string{"Done"}},
			{name: "all", argv: []string{"--all"}, want: []string{"Active", "Done", "Paused"}},
			{name: "deleted", argv: []string{"--deleted"}, want: []string{"Gone"}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				got := projectNames(t, tt.argv...)
				slices.Sort(got)
				if !slices.Equal(got, tt.want) {
					t.Errorf("got %v, want %v", got, tt.want)
				}
			})
		}
	})

	t.Run("edit changes only the given field", func(t *testing.T) {
		newDB(t)
		projectJSON(t, "add", "Billing", "--target", "2026-11-30", "--description", "Move billing")
		p := projectJSON(t, "edit", "billing", "--status", "paused")
		if p.Status != "paused" || p.TargetOn != "2026-11-30" || p.Description != "Move billing" || p.Name != "Billing" {
			t.Errorf("got %+v, want only the status changed", p)
		}
		if p := projectJSON(t, "edit", "billing", "--target", ""); p.TargetOn != "" {
			t.Errorf("target = %q, want cleared", p.TargetOn)
		}
		if r := run(t, "project", "edit", "billing"); r.code != 2 {
			t.Errorf("empty edit exited %d, want 2", r.code)
		}
	})

	t.Run("unknown project name", func(t *testing.T) {
		newDB(t)
		r := run(t, "project", "show", "Nope")
		if r.code != 1 || !strings.Contains(r.stderr, `Project "Nope" does not exist.`) {
			t.Errorf("exit %d, stderr %q", r.code, r.stderr)
		}
	})

	t.Run("delete, restore and purge by name", func(t *testing.T) {
		newDB(t)
		projectJSON(t, "add", "Billing")
		is := addJSON(t, "Draft plan", "--project", "Billing")

		if p := projectJSON(t, "rm", "billing"); p.DeletedAt == nil {
			t.Fatalf("got %+v, want deleted", p)
		}
		if p := projectJSON(t, "restore", "billing"); p.DeletedAt != nil {
			t.Fatalf("got %+v, want restored", p)
		}
		mustRun(t, "project", "rm", "billing")

		r := run(t, "project", "purge", "billing")
		if r.code != 2 || !strings.Contains(r.stderr, "--yes") {
			t.Fatalf("exit %d, stderr %q; want 2 naming --yes", r.code, r.stderr)
		}
		if got := projectNames(t, "--deleted"); !slices.Equal(got, []string{"Billing"}) {
			t.Fatalf("deleted = %v, want Billing kept", got)
		}
		mustRun(t, "project", "purge", "billing", "--yes")
		if got := projectNames(t, "--deleted"); len(got) != 0 {
			t.Errorf("deleted = %v, want none", got)
		}
		d := decode[issueDetailOut](t, mustRun(t, "show", itoa(is.ID), "--json").stdout)
		if d.ProjectID != 0 {
			t.Errorf("issue still in project %d after purge", d.ProjectID)
		}
	})
}
