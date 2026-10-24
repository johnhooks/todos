package cli

import (
	"context"
	"slices"
	"strings"
	"testing"

	"todos/internal/query"
	"todos/internal/store"
)

func projectJSON(t *testing.T, argv ...string) projectOut {
	t.Helper()
	return decode[projectOut](t, mustRun(t, append(append([]string{"project"}, argv...), "--json")...).stdout)
}

func projectNames(t *testing.T, argv ...string) []string {
	t.Helper()
	ps := decode[pageOut[projectOut]](t, mustRun(t, append(append([]string{"project", "list"}, argv...), "--json")...).stdout).Items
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

	t.Run("Colour in output", func(t *testing.T) {
		newDB(t)
		mustRun(t, "project", "add", "Billing")
		if p := projectJSON(t, "show", "billing"); p.Color != "rose" {
			t.Errorf("JSON color = %q, want rose", p.Color)
		}
		out := mustRun(t, "project", "show", "billing").stdout
		if !slices.ContainsFunc(strings.Split(out, "\n"), func(l string) bool { return slices.Equal(strings.Fields(l), []string{"Colour:", "rose"}) }) {
			t.Errorf("text show has no Colour line:\n%s", out)
		}
	})

	t.Run("issues listed agree with the counts", func(t *testing.T) {
		newDB(t)
		p := projectJSON(t, "add", "Billing")
		withStore(t, func(ctx context.Context, s *store.Store) {
			for i := range query.DefaultPerPage + 1 {
				if _, err := s.AddIssue(ctx, store.NewIssue{Title: "issue " + itoa(int64(i+1)), ProjectID: &p.ID}); err != nil {
					t.Fatal(err)
				}
			}
		})
		d := decode[projectDetailOut](t, mustRun(t, "project", "show", "Billing", "--json").stdout)
		if d.OpenIssues != query.DefaultPerPage+1 || len(d.Issues) != d.OpenIssues {
			t.Errorf("listed %d issues of %d open, want all %d", len(d.Issues), d.OpenIssues, query.DefaultPerPage+1)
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

	t.Run("list views", func(t *testing.T) {
		newDB(t)
		for _, name := range []string{"Alpha", "Beta", "Billing", "Delta", "Echo"} {
			projectJSON(t, "add", name)
		}
		projectJSON(t, "edit", "billing", "--description", "Move every invoice")

		r := mustRun(t, "project", "list", "--sort", "name", "--desc", "--per-page", "2")
		lines := strings.Split(strings.TrimSpace(r.stdout), "\n")
		if len(lines) != 4 || !strings.Contains(lines[1], "Echo") || !strings.Contains(lines[2], "Delta") || lines[3] != "Page 1 of 3, 5 projects." {
			t.Errorf("sorted and paged output:\n%s", r.stdout)
		}

		tests := []struct {
			name      string
			argv      []string
			wantCode  int
			wantField string
			want      string
		}{
			{name: "view and flags together", argv: []string{"--view", `{"search":"billing"}`, "--all"}, wantCode: 2, want: "--view"},
			{name: "view and sort together", argv: []string{"--view", `{}`, "--sort", "name"}, wantCode: 2, want: "--view"},
			{name: "bad sort", argv: []string{"--sort", "priority"}, wantCode: 1, wantField: "sort", want: `"priority"`},
			{name: "bad status names the flag", argv: []string{"--status", "archived"}, wantCode: 1, wantField: "status", want: "--status"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				r := run(t, append([]string{"project", "list"}, tt.argv...)...)
				if r.code != tt.wantCode || !strings.Contains(r.stderr, tt.want) {
					t.Errorf("exit %d, stderr %q; want %d naming %s", r.code, r.stderr, tt.wantCode, tt.want)
				}
				if tt.wantField == "" {
					return
				}
				r = run(t, append([]string{"project", "list", "--json"}, tt.argv...)...)
				if !strings.Contains(r.stderr, `"field":"`+tt.wantField+`"`) {
					t.Errorf("JSON error %q, want field %s", r.stderr, tt.wantField)
				}
			})
		}

		if got := projectNames(t, "--text", "INVOICE"); !slices.Equal(got, []string{"Billing"}) {
			t.Errorf("--text = %v, want Billing", got)
		}
		if got := projectNames(t, "--view", `{"search":"invoice"}`); !slices.Equal(got, []string{"Billing"}) {
			t.Errorf("--view search = %v, want Billing", got)
		}

		page := decode[pageOut[projectOut]](t, mustRun(t, "project", "list", "--json").stdout)
		if page.Total != 5 || page.TotalPages != 1 || len(page.Items) != 5 || page.Items[0].Name == "" || page.Items[0].Status != "active" {
			t.Errorf("JSON page = %+v", page)
		}
		if len(page.View.Filters) != 2 || page.View.Filters[0].Field != "status" || page.View.Filters[1].Field != "deleted" ||
			page.View.Sort == nil || page.View.Sort.Field != "target_on" {
			t.Errorf("JSON view = %+v, want the default filters and sort", page.View)
		}
	})
}
