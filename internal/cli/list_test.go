package cli

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"todos/internal/store"
)

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// addMany adds n issues straight through the store, which is quicker than
// n runs of the CLI.
func addMany(t *testing.T, n int) {
	t.Helper()
	withStore(t, func(ctx context.Context, s *store.Store) {
		for i := range n {
			if _, err := s.AddIssue(ctx, store.NewIssue{Title: "issue " + itoa(int64(i+1))}); err != nil {
				t.Fatal(err)
			}
		}
	})
}

func TestListPaging(t *testing.T) {
	newDB(t)
	addMany(t, 45)

	t.Run("one page", func(t *testing.T) {
		out := mustRun(t, "list", "--per-page", "20", "--page", "2").stdout
		lines := strings.Split(strings.TrimSpace(out), "\n")
		// A header, 20 rows and the page line.
		if len(lines) != 22 || lines[len(lines)-1] != "Page 2 of 3, 45 issues." {
			t.Errorf("got %d lines ending %q, want 22 ending with the page line", len(lines), lines[len(lines)-1])
		}
	})

	t.Run("every match has no page line", func(t *testing.T) {
		if out := mustRun(t, "list").stdout; strings.Contains(out, "Page ") {
			t.Errorf("output has a page line:\n%s", out)
		}
	})

	t.Run("JSON page", func(t *testing.T) {
		got := decode[pageOut[issueOut]](t, mustRun(t, "list", "--per-page", "20", "--page", "3", "--json").stdout)
		if len(got.Items) != 5 || got.Total != 45 || got.Page != 3 || got.PerPage != 20 || got.TotalPages != 3 {
			t.Errorf("got %d items, total %d, page %d, per page %d, %d pages", len(got.Items), got.Total, got.Page, got.PerPage, got.TotalPages)
		}
		if got.View.Sort == nil || got.View.Sort.Field != "priority" || len(got.View.Filters) != 3 {
			t.Errorf("view = %+v, want the default sort and the three default filters", got.View)
		}
		raw := mustRun(t, "list", "--per-page", "20", "--json").stdout
		for _, key := range []string{`"items"`, `"total"`, `"page"`, `"per_page"`, `"total_pages"`, `"view"`, `"perPage"`} {
			if !strings.Contains(raw, key) {
				t.Errorf("JSON lacks %s", key)
			}
		}
	})

	t.Run("past the end", func(t *testing.T) {
		out := mustRun(t, "list", "--per-page", "20", "--page", "9").stdout
		if out != "No issues on this page.\nPage 9 of 3, 45 issues.\n" {
			t.Errorf("output = %q", out)
		}
	})
}

func TestListSort(t *testing.T) {
	newDB(t)
	a, b := addJSON(t, "closed first"), addJSON(t, "closed second")
	addJSON(t, "never closed")
	// Both may close in the same second; the id then breaks the tie, in the
	// sort's direction.
	mustRun(t, "done", itoa(a.ID))
	mustRun(t, "drop", itoa(b.ID))

	got := titles(listJSON(t, "--all", "--sort", "closed_at", "--desc"))
	if want := []string{"closed second", "closed first", "never closed"}; !slices.Equal(got, want) {
		t.Errorf("listed %v, want %v", got, want)
	}
	if r := run(t, "list", "--sort", "labels"); r.code != 1 || !strings.Contains(r.stderr, `"labels"`) {
		t.Errorf("sort by labels: exit %d, stderr %q; want 1 naming labels", r.code, r.stderr)
	}
}

func TestListFlagErrors(t *testing.T) {
	newDB(t)
	tests := []struct {
		name      string
		argv      []string
		wantField string
		wantMsg   string
	}{
		{name: "bad status names the flag", argv: []string{"--status", "closed"}, wantField: "status", wantMsg: "--status: each status value must be"},
		{name: "bad priority names the flag", argv: []string{"--all", "--priority", "critical"}, wantField: "priority", wantMsg: "--priority:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := run(t, append(append([]string{"list"}, tt.argv...), "--json")...)
			if r.code != 1 || !strings.Contains(r.stderr, `"field":"`+tt.wantField+`"`) || !strings.Contains(r.stderr, tt.wantMsg) {
				t.Errorf("exit %d, stderr %q; want 1 with field %s and %q", r.code, r.stderr, tt.wantField, tt.wantMsg)
			}
		})
	}
}

func TestListView(t *testing.T) {
	newDB(t)
	addJSON(t, "urgent one", "-p", "urgent")
	addJSON(t, "high one", "-p", "high")
	addJSON(t, "low one", "-p", "low")

	t.Run("from standard input", func(t *testing.T) {
		view := `{"filters":[{"field":"priority","operator":"isAny","value":["urgent","high"]}]}`
		r := runWith(t, context.Background(), view, time.Now, "list", "--view", "-", "--json")
		if r.code != 0 {
			t.Fatalf("exit %d: %s", r.code, r.stderr)
		}
		if got := titles(decode[pageOut[issueOut]](t, r.stdout).Items); !slices.Equal(got, []string{"urgent one", "high one"}) {
			t.Errorf("listed %v, want urgent and high", got)
		}
	})

	t.Run("inline, round trip of the applied view", func(t *testing.T) {
		first := decode[pageOut[issueOut]](t, mustRun(t, "list", "--priority", "low", "--json").stdout)
		again := mustRun(t, "list", "--view", strings.TrimSpace(mustJSON(t, first.View)), "--json").stdout
		if got := titles(decode[pageOut[issueOut]](t, again).Items); !slices.Equal(got, []string{"low one"}) {
			t.Errorf("listed %v, want low one", got)
		}
	})

	tests := []struct {
		name       string
		argv       []string
		wantCode   int
		wantStderr string
	}{
		{name: "with flags", argv: []string{"--view", "{}", "--status", "done"}, wantCode: 2, wantStderr: "cannot be combined"},
		{name: "bad view", argv: []string{"--view", `{"filters":[{"field":"assignee","operator":"is","value":"Sam"}]}`}, wantCode: 1, wantStderr: `"assignee"`},
		{name: "malformed JSON", argv: []string{"--view", `{"filters":`}, wantCode: 2, wantStderr: "--view is not valid JSON"},
		{name: "unknown key", argv: []string{"--view", `{"filter":[]}`}, wantCode: 2, wantStderr: `"filter"`},
		{name: "key in another case", argv: []string{"--view", `{"PERPAGE":1}`}, wantCode: 2, wantStderr: `"PERPAGE"`},
		{name: "repeated key", argv: []string{"--view", `{"perPage":2,"perPage":3}`}, wantCode: 2, wantStderr: `"perPage" more than once`},
		{name: "string for an id", argv: []string{"--view", `{"filters":[{"field":"project_id","operator":"is","value":"1"}]}`}, wantCode: 1, wantStderr: "project_id must be a positive whole number"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := run(t, append([]string{"list"}, tt.argv...)...)
			if r.code != tt.wantCode || !strings.Contains(r.stderr, tt.wantStderr) {
				t.Errorf("exit %d, stderr %q; want %d and %q", r.code, r.stderr, tt.wantCode, tt.wantStderr)
			}
		})
	}
}
