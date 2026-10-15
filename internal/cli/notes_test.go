package cli

import (
	"context"
	"slices"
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

	t.Run("missing issue", func(t *testing.T) {
		newDB(t)
		if r := run(t, "comment", "99", "x"); r.code != 1 || !strings.Contains(r.stderr, "Issue 99") {
			t.Errorf("exit %d, stderr %q; want 1 naming issue 99", r.code, r.stderr)
		}
	})
}

func TestLabels(t *testing.T) {
	t.Run("labelling", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		got := decode[issueOut](t, mustRun(t, "label", itoa(is.ID), "review", "urgent-fix", "--json").stdout)
		if !slices.Equal(got.Labels, []string{"review", "urgent-fix"}) {
			t.Errorf("labels = %v, want review and urgent-fix", got.Labels)
		}
	})

	t.Run("unlabel reports a missing label and removes the rest", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		mustRun(t, "label", itoa(is.ID), "review", "urgent-fix")
		r := run(t, "unlabel", itoa(is.ID), "nope", "urgent-fix", "--json")
		if r.code != 1 || !strings.Contains(r.stderr, "nope") {
			t.Fatalf("exit %d, stderr %q; want 1 naming nope", r.code, r.stderr)
		}
		if got := decode[issueOut](t, r.stdout); !slices.Equal(got.Labels, []string{"review"}) {
			t.Errorf("labels = %v, want review", got.Labels)
		}
	})

	t.Run("missing issue is reported once", func(t *testing.T) {
		newDB(t)
		r := run(t, "label", "99", "a", "b")
		if r.code != 1 || strings.Count(r.stderr, "Issue 99") != 1 {
			t.Errorf("exit %d, stderr %q; want 1 with one error", r.code, r.stderr)
		}
	})

	t.Run("label counts", func(t *testing.T) {
		newDB(t)
		a, b, c := addJSON(t, "a"), addJSON(t, "b"), addJSON(t, "c")
		for _, is := range []issueOut{a, b, c} {
			mustRun(t, "label", itoa(is.ID), "review")
		}
		mustRun(t, "done", itoa(c.ID))
		got := decode[[]labelOut](t, mustRun(t, "labels", "--json").stdout)
		if len(got) != 1 || got[0] != (labelOut{Name: "review", OpenIssues: 2}) {
			t.Errorf("labels = %+v, want review with 2", got)
		}
		if out := mustRun(t, "labels").stdout; !strings.Contains(out, "review") || !strings.Contains(out, "2") {
			t.Errorf("text output lacks review and 2:\n%s", out)
		}
	})

	t.Run("no labels", func(t *testing.T) {
		newDB(t)
		if out := mustRun(t, "labels").stdout; out != "No labels.\n" {
			t.Errorf("output = %q", out)
		}
	})
}
