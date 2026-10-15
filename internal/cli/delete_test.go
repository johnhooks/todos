package cli

import (
	"slices"
	"strings"
	"testing"
)

func TestDeleteRestorePurge(t *testing.T) {
	t.Run("delete and restore", func(t *testing.T) {
		newDB(t)
		parent := addJSON(t, "parent")
		addJSON(t, "child", "--parent", itoa(parent.ID))
		got := decode[[]issueOut](t, mustRun(t, "rm", itoa(parent.ID), "--json").stdout)
		if len(got) != 1 || got[0].DeletedAt == nil {
			t.Fatalf("got %+v, want the deleted issue", got)
		}
		if l := listJSON(t); len(l) != 0 {
			t.Fatalf("listed %v after rm, want nothing", titles(l))
		}
		if d := titles(listJSON(t, "--deleted")); !slices.Equal(d, []string{"parent", "child"}) {
			t.Errorf("deleted = %v, want parent and child", d)
		}
		mustRun(t, "restore", itoa(parent.ID))
		if l := titles(listJSON(t)); !slices.Equal(l, []string{"parent", "child"}) {
			t.Errorf("listed %v after restore, want parent and child", l)
		}
	})

	t.Run("several ids, one missing", func(t *testing.T) {
		newDB(t)
		a := addJSON(t, "a")
		if r := run(t, "rm", "99", itoa(a.ID)); r.code != 1 || !strings.Contains(r.stderr, "Issue 99") {
			t.Fatalf("exit %d, stderr %q; want 1 naming issue 99", r.code, r.stderr)
		}
		if l := listJSON(t); len(l) != 0 {
			t.Errorf("listed %v, want a deleted", titles(l))
		}
	})

	t.Run("purge needs confirmation", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		mustRun(t, "rm", itoa(is.ID))
		r := run(t, "purge", itoa(is.ID))
		if r.code != 2 || !strings.Contains(r.stderr, "--yes") {
			t.Fatalf("exit %d, stderr %q; want 2 naming --yes", r.code, r.stderr)
		}
		if d := listJSON(t, "--deleted"); len(d) != 1 {
			t.Errorf("deleted = %v, want x unchanged", titles(d))
		}
	})

	t.Run("purge with --yes", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		mustRun(t, "rm", itoa(is.ID))
		out := mustRun(t, "purge", itoa(is.ID), "--yes").stdout
		if !strings.Contains(out, "Purged issue") {
			t.Errorf("output = %q", out)
		}
		if r := run(t, "show", itoa(is.ID)); r.code != 1 {
			t.Errorf("show after purge exited %d, want 1", r.code)
		}
	})

	t.Run("purge refuses a live issue", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		if r := run(t, "purge", itoa(is.ID), "--yes"); r.code != 1 {
			t.Errorf("exit %d, want 1", r.code)
		}
		if l := listJSON(t); len(l) != 1 {
			t.Errorf("listed %v, want x kept", titles(l))
		}
	})
}
