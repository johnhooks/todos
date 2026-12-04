package cli

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestComment(t *testing.T) {
	t.Run("from an argument", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		got := decode[commentOut](t, mustRun(t, "comment", itoa(is.ID), "Asked on the thread", "--json").stdout)
		if got.IssueID != is.ID || got.Body != "Asked on the thread" {
			t.Errorf("got %+v, want the comment on issue %d", got, is.ID)
		}
	})

	t.Run("multi-line from stdin", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		r := runWith(t, context.Background(), "line one\nline two\n", time.Now, "comment", itoa(is.ID), "-")
		if r.code != 0 {
			t.Fatalf("exit %d: %s", r.code, r.stderr)
		}
		d := decode[issueDetailOut](t, mustRun(t, "show", itoa(is.ID), "--json").stdout)
		if len(d.Comments) != 1 || d.Comments[0].Body != "line one\nline two" {
			t.Errorf("comments = %+v, want one with both lines", d.Comments)
		}
	})
}

func TestChangingComments(t *testing.T) {
	addComment := func(t *testing.T, issue int64, body string) commentOut {
		t.Helper()
		return decode[commentOut](t, mustRun(t, "comment", itoa(issue), body, "--json").stdout)
	}
	comments := func(t *testing.T, issue int64) []commentOut {
		t.Helper()
		return decode[issueDetailOut](t, mustRun(t, "show", itoa(issue), "--json").stdout).Comments
	}

	t.Run("editing a comment from the command line", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		c := addComment(t, is.ID, "QA on Thursday")
		out := mustRun(t, "comment", "edit", itoa(c.ID), "QA on Friday").stdout
		if !strings.Contains(out, "QA on Friday") {
			t.Errorf("output = %q, want the new body", out)
		}
		if got := comments(t, is.ID); len(got) != 1 || got[0].Body != "QA on Friday" || got[0].EditedAt == nil {
			t.Errorf("comments = %+v, want the edited body", got)
		}
	})

	t.Run("deleting and restoring a comment", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		c := addComment(t, is.ID, "note")
		mustRun(t, "comment", "rm", itoa(c.ID))
		if got := comments(t, is.ID); len(got) != 0 {
			t.Errorf("after rm, comments = %+v", got)
		}
		mustRun(t, "comment", "restore", itoa(c.ID))
		if got := comments(t, is.ID); len(got) != 1 || got[0].ID != c.ID {
			t.Errorf("after restore, comments = %+v", got)
		}
	})

	t.Run("purging needs --yes", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		c := addComment(t, is.ID, "note")
		mustRun(t, "comment", "rm", itoa(c.ID))
		if r := run(t, "comment", "purge", itoa(c.ID)); r.code != 2 {
			t.Errorf("exit = %d, want a usage error", r.code)
		}
		mustRun(t, "comment", "purge", itoa(c.ID), "--yes")
		if r := run(t, "comment", "restore", itoa(c.ID)); r.code != 1 || !strings.Contains(r.stderr, "does not exist") {
			t.Errorf("restore after purge: exit %d, %s", r.code, r.stderr)
		}
	})

	t.Run("done with context", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		mustRun(t, "done", itoa(is.ID), "--reason", "shipped", "--comment", "Released in 2.7.0")
		got := comments(t, is.ID)
		if len(got) != 1 || got[0].Body != "Released in 2.7.0" || !got[0].Attached || got[0].Reason != "shipped" || got[0].Via != "cli" {
			t.Errorf("comments = %+v, want one attached to the change with reason shipped", got)
		}
	})

	t.Run("comment alone through edit", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		mustRun(t, "edit", itoa(is.ID), "--comment", "Pinged Dana")
		if got := comments(t, is.ID); len(got) != 1 || got[0].Body != "Pinged Dana" || got[0].Attached {
			t.Errorf("comments = %+v, want one free comment", got)
		}
	})

	t.Run("comment details", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		mustRun(t, "done", itoa(is.ID), "--reason", "shipped", "--comment", "Released")
		c := comments(t, is.ID)[0]
		mustRun(t, "comment", "edit", itoa(c.ID), "Released in 2.7.0")
		out := mustRun(t, "show", itoa(is.ID)).stdout
		for _, want := range []string{"comment " + itoa(c.ID), "cli", "edited", "shipped", "Released in 2.7.0"} {
			if !strings.Contains(out, want) {
				t.Errorf("show output lacks %q:\n%s", want, out)
			}
		}
	})
}
