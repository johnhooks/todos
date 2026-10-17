package cli

import (
	"slices"
	"strings"
	"testing"
)

func TestRelate(t *testing.T) {
	t.Run("relate from the command line", func(t *testing.T) {
		newDB(t)
		a, b := addJSON(t, "Rebase the branch"), addJSON(t, "Deploy the branch")
		r := mustRun(t, "relate", itoa(b.ID), "--blocked-by", itoa(a.ID))
		if !strings.Contains(r.stdout, "Rebase the branch") || !strings.Contains(r.stdout, "Deploy the branch") {
			t.Errorf("output does not show both issues:\n%s", r.stdout)
		}
		d := decode[issueDetailOut](t, mustRun(t, "show", itoa(a.ID), "--json").stdout)
		want := []relationOut{{Kind: "blocks", IssueID: b.ID, Title: "Deploy the branch", Status: "open"}}
		if !slices.Equal(d.Relations, want) {
			t.Errorf("relations = %+v, want %+v", d.Relations, want)
		}
	})

	t.Run("JSON prints both issues", func(t *testing.T) {
		newDB(t)
		a, b := addJSON(t, "a"), addJSON(t, "b")
		got := decode[[]issueOut](t, mustRun(t, "relate", itoa(a.ID), "--duplicate-of", itoa(b.ID), "--json").stdout)
		if len(got) != 2 || got[0].ID != a.ID || got[0].Status != "dropped" || got[1].ID != b.ID {
			t.Errorf("got %+v, want dropped issue %d then issue %d", got, a.ID, b.ID)
		}
	})

	for _, tt := range []struct {
		name string
		argv []string
	}{
		{"no kind given", []string{"relate", "1", "2"}},
		{"several kinds", []string{"relate", "1", "--blocks", "2", "--related", "3"}},
		{"no issue", []string{"relate", "--blocks", "2"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			newDB(t)
			r := run(t, tt.argv...)
			if r.code != 2 {
				t.Fatalf("exit %d, want 2: %s", r.code, r.stderr)
			}
			if tt.name != "no issue" {
				for _, f := range []string{"--blocks", "--blocked-by", "--related", "--duplicate-of"} {
					if !strings.Contains(r.stderr, f) {
						t.Errorf("stderr %q does not name %s", r.stderr, f)
					}
				}
			}
		})
	}

	t.Run("conflict", func(t *testing.T) {
		newDB(t)
		a, b := addJSON(t, "a"), addJSON(t, "b")
		mustRun(t, "relate", itoa(a.ID), "--blocks", itoa(b.ID))
		if r := run(t, "relate", itoa(b.ID), "--related", itoa(a.ID)); r.code != 1 || !strings.Contains(r.stderr, "already") {
			t.Errorf("exit %d, stderr %q; want 1 naming the existing relation", r.code, r.stderr)
		}
	})

	t.Run("unrelate", func(t *testing.T) {
		newDB(t)
		a, b := addJSON(t, "a"), addJSON(t, "b")
		mustRun(t, "relate", itoa(a.ID), "--related", itoa(b.ID))
		mustRun(t, "unrelate", itoa(b.ID), itoa(a.ID))
		if d := decode[issueDetailOut](t, mustRun(t, "show", itoa(a.ID), "--json").stdout); len(d.Relations) != 0 {
			t.Errorf("relations = %+v, want none", d.Relations)
		}
		if r := run(t, "unrelate", itoa(b.ID), itoa(a.ID)); r.code != 1 {
			t.Errorf("unrelating again exited %d, want 1", r.code)
		}
	})
}

func TestBlockedInLists(t *testing.T) {
	newDB(t)
	a, b, c := addJSON(t, "Rebase the branch"), addJSON(t, "Deploy the branch"), addJSON(t, "Close the release")
	mustRun(t, "relate", itoa(a.ID), "--blocks", itoa(b.ID))
	mustRun(t, "relate", itoa(c.ID), "--blocks", itoa(b.ID))

	t.Run("blocked in the list", func(t *testing.T) {
		out := mustRun(t, "list").stdout
		want := "blocked by " + itoa(a.ID) + " " + itoa(c.ID)
		if !strings.Contains(out, want) {
			t.Errorf("list does not show %q:\n%s", want, out)
		}
	})

	t.Run("blocked only", func(t *testing.T) {
		got := listJSON(t, "--blocked")
		if len(got) != 1 || got[0].ID != b.ID || !slices.Equal(got[0].BlockedBy, []int64{a.ID, c.ID}) {
			t.Errorf("got %+v, want issue %d blocked by %d and %d", got, b.ID, a.ID, c.ID)
		}
	})

	t.Run("blocked_by omitted when empty", func(t *testing.T) {
		out := mustRun(t, "list", "--json").stdout
		if n := strings.Count(out, `"blocked_by"`); n != 1 {
			t.Errorf("blocked_by appears %d times, want only on the blocked issue", n)
		}
	})

	t.Run("show has a relations section", func(t *testing.T) {
		out := mustRun(t, "show", itoa(b.ID)).stdout
		if !strings.Contains(out, "Relations:") || !strings.Contains(out, "blocked by") || !strings.Contains(out, "Rebase the branch") {
			t.Errorf("show output lacks the relations:\n%s", out)
		}
	})

	t.Run("blocked with view", func(t *testing.T) {
		if r := run(t, "list", "--blocked", "--view", "{}"); r.code != 2 {
			t.Errorf("exit %d, want 2 for --blocked with --view", r.code)
		}
	})
}

func TestDependencyLoopAfterRestore(t *testing.T) {
	newDB(t)
	a, b, c := addJSON(t, "First step"), addJSON(t, "Middle step"), addJSON(t, "Last step")
	mustRun(t, "relate", itoa(a.ID), "--blocks", itoa(b.ID))
	mustRun(t, "relate", itoa(b.ID), "--blocks", itoa(c.ID))
	mustRun(t, "rm", itoa(b.ID))
	if r := run(t, "relate", itoa(c.ID), "--blocks", itoa(a.ID)); r.code != 1 || !strings.Contains(r.stderr, "already blocks") {
		t.Fatalf("exit %d, stderr %q; want dependency conflict", r.code, r.stderr)
	}
	mustRun(t, "restore", itoa(b.ID))
	for _, tt := range []struct {
		id   int64
		want []relationOut
	}{
		{a.ID, []relationOut{{Kind: "blocks", IssueID: b.ID, Title: b.Title, Status: "open"}}},
		{b.ID, []relationOut{
			{Kind: "blocks", IssueID: c.ID, Title: c.Title, Status: "open"},
			{Kind: "blocked_by", IssueID: a.ID, Title: a.Title, Status: "open"},
		}},
		{c.ID, []relationOut{{Kind: "blocked_by", IssueID: b.ID, Title: b.Title, Status: "open"}}},
	} {
		d := decode[issueDetailOut](t, mustRun(t, "show", itoa(tt.id), "--json").stdout)
		if !slices.Equal(d.Relations, tt.want) {
			t.Errorf("issue %d relations = %+v, want %+v", tt.id, d.Relations, tt.want)
		}
	}
}
