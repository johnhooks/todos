package cli

import (
	"slices"
	"strings"
	"testing"
)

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
