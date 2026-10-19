package cli

import (
	"context"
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
