package cli

import (
	"context"
	"encoding/json"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"todos/internal/query"
	"todos/internal/store"
)

func TestJSONFields(t *testing.T) {
	snake := regexp.MustCompile(`^[a-z][a-z_]*$`)
	for _, v := range []any{issueOut{}, issueDetailOut{}, linkOut{}, commentOut{}} {
		typ := reflect.TypeOf(v)
		for i := range typ.NumField() {
			f := typ.Field(i)
			if f.Anonymous {
				continue
			}
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			if !snake.MatchString(name) {
				t.Errorf("%s.%s has JSON name %q, want snake_case", typ.Name(), f.Name, name)
			}
		}
	}

	b, err := json.Marshal(toIssue(store.Issue{ID: 1, Title: "x", Status: store.StatusOpen, Priority: store.PriorityNone}))
	if err != nil {
		t.Fatal(err)
	}
	got := decode[map[string]any](t, string(b))
	var keys []string
	for k := range got {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if want := []string{"created_at", "id", "status", "title", "updated_at"}; !slices.Equal(keys, want) {
		t.Errorf("keys = %v, want only %v", keys, want)
	}
}

func TestAdd(t *testing.T) {
	newDB(t)
	var billing store.Project
	withStore(t, func(ctx context.Context, s *store.Store) {
		var err error
		if billing, err = s.CreateProject(ctx, store.NewProject{Name: "Billing"}); err != nil {
			t.Fatal(err)
		}
	})
	parent := addJSON(t, "Parent", "--project", "Billing")

	tests := []struct {
		name  string
		argv  []string
		stdin string
		want  issueOut
	}{
		{
			name: "with flags",
			argv: []string{"Reply on ABC-123", "-p", "high", "--due", "2026-10-20", "--owed-to", "Sam", "--source", "acme/repo"},
			want: issueOut{Title: "Reply on ABC-123", Status: "open", Priority: "high", DueOn: "2026-10-20", OwedTo: "Sam", Source: "acme/repo"},
		},
		{
			name: "waiting",
			argv: []string{"Review acme/repo#12", "--wait-on", "QA"},
			want: issueOut{Title: "Review acme/repo#12", Status: "waiting", WaitingOn: "QA"},
		},
		{
			name: "sub-issue takes the parent's project",
			argv: []string{"Write tests", "--parent", itoa(parent.ID)},
			want: issueOut{Title: "Write tests", Status: "open", ParentID: parent.ID, ProjectID: billing.ID, Project: "Billing"},
		},
		{
			name:  "notes from standard input",
			argv:  []string{"Plan", "--notes", "-"},
			stdin: "first line\nsecond line\n",
			want:  issueOut{Title: "Plan", Status: "open", Notes: "first line\nsecond line"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := runWith(t, context.Background(), tt.stdin, time.Now, append(append([]string{"add"}, tt.argv...), "--json")...)
			if r.code != 0 {
				t.Fatalf("exit %d: %s", r.code, r.stderr)
			}
			got := decode[issueOut](t, r.stdout)
			tt.want.ID, tt.want.CreatedAt, tt.want.UpdatedAt = got.ID, got.CreatedAt, got.UpdatedAt
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("added %+v\nwant  %+v", got, tt.want)
			}
		})
	}
}

func TestReasonRecorded(t *testing.T) {
	newDB(t)
	is := addJSON(t, "x")
	mustRun(t, "drop", itoa(is.ID), "--reason", "superseded by ABC-9")

	withStore(t, func(ctx context.Context, s *store.Store) {
		page, err := s.History(ctx, query.View{Filters: []query.Filter{query.Is("issue_id", is.ID)}})
		if err != nil {
			t.Fatal(err)
		}
		h := page.Items
		last := h[len(h)-1]
		if last.Via != "cli" || last.Reason != "superseded by ABC-9" || last.Op != "update_issue" {
			t.Errorf("last changeset = %+v, want update_issue via cli with the reason", last)
		}
		if h[0].Via != "cli" || h[0].Reason != "" {
			t.Errorf("add changeset = %+v, want via cli and no reason", h[0])
		}
	})
}

func TestList(t *testing.T) {
	newDB(t)
	open := addJSON(t, "Open one", "--owed-to", "QA")
	waiting := addJSON(t, "Waiting one", "--wait-on", "qa")
	done := addJSON(t, "Done one")
	snoozed := addJSON(t, "Snoozed one", "--snooze", "2099-01-01")
	gone := addJSON(t, "Deleted one")
	mustRun(t, "done", itoa(done.ID))
	withStore(t, func(ctx context.Context, s *store.Store) {
		for _, l := range []string{"review", "billing"} {
			if err := s.AddLabel(ctx, open.ID, l); err != nil {
				t.Fatal(err)
			}
		}
		if err := s.AddLabel(ctx, waiting.ID, "review"); err != nil {
			t.Fatal(err)
		}
		if err := s.DeleteIssue(ctx, gone.ID); err != nil {
			t.Fatal(err)
		}
	})

	tests := []struct {
		name string
		argv []string
		want []string
	}{
		{name: "default", want: []string{open.Title, waiting.Title}},
		{name: "person", argv: []string{"--person", "qa"}, want: []string{open.Title, waiting.Title}},
		{name: "done today", argv: []string{"--status", "done", "--closed-since", "today"}, want: []string{done.Title}},
		{name: "everything live", argv: []string{"--all"}, want: []string{open.Title, waiting.Title, done.Title, snoozed.Title}},
		{name: "snoozed included", argv: []string{"--snoozed"}, want: []string{open.Title, waiting.Title, snoozed.Title}},
		{name: "labels all required", argv: []string{"--label", "review", "--label", "billing"}, want: []string{open.Title}},
		{name: "deleted", argv: []string{"--deleted"}, want: []string{gone.Title}},
		{name: "text", argv: []string{"--text", "WAITING"}, want: []string{waiting.Title}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := titles(listJSON(t, tt.argv...)); !slices.Equal(got, tt.want) {
				t.Errorf("listed %v, want %v", got, tt.want)
			}
		})
	}

	t.Run("text layout", func(t *testing.T) {
		out := mustRun(t, "list").stdout
		for _, w := range []string{"ID", "TITLE", "Open one", "owed to QA", "labels billing review", "waiting on qa"} {
			if !strings.Contains(out, w) {
				t.Errorf("list lacks %q:\n%s", w, out)
			}
		}
	})
	t.Run("empty", func(t *testing.T) {
		r := mustRun(t, "list", "--text", "nothing matches this")
		if r.stdout != "No issues match.\n" {
			t.Errorf("stdout = %q", r.stdout)
		}
		if got := mustRun(t, "list", "--text", "nothing matches this", "--json").stdout; !strings.Contains(got, `"items": []`) {
			t.Errorf("JSON = %q, want []", got)
		}
	})
}

func TestShow(t *testing.T) {
	newDB(t)
	parent := addJSON(t, "Parent issue", "--notes", "Some notes")
	addJSON(t, "First child", "--parent", itoa(parent.ID))
	addJSON(t, "Second child", "--parent", itoa(parent.ID))
	withStore(t, func(ctx context.Context, s *store.Store) {
		if _, err := s.AddComment(ctx, parent.ID, "A comment\nover two lines"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.AddLink(ctx, parent.ID, "https://github.com/acme/repo/pull/12"); err != nil {
			t.Fatal(err)
		}
	})

	out := mustRun(t, "show", itoa(parent.ID)).stdout
	for _, w := range []string{"Issue 1: Parent issue", "Status:", "open", "Some notes", "Sub-issues (0/2 closed)", "First child", "Second child",
		"acme/repo#12", "A comment", "over two lines"} {
		if !strings.Contains(out, w) {
			t.Errorf("show lacks %q:\n%s", w, out)
		}
	}

	d := decode[issueDetailOut](t, mustRun(t, "show", itoa(parent.ID), "--json").stdout)
	if len(d.SubIssues) != 2 || len(d.Comments) != 1 || len(d.Links) != 1 || d.Links[0].Kind != "github_pr" {
		t.Errorf("detail = %+v, want 2 sub-issues, a comment and a pull request link", d)
	}

	mustRun(t, "drop", "2")
	withStore(t, func(ctx context.Context, s *store.Store) {
		if err := s.DeleteIssue(ctx, 2); err != nil {
			t.Fatal(err)
		}
	})
	if out := mustRun(t, "show", "2").stdout; !strings.Contains(out, "(deleted ") {
		t.Errorf("a deleted issue is not marked:\n%s", out)
	}
}

func TestEdit(t *testing.T) {
	newDB(t)
	var billing store.Project
	withStore(t, func(ctx context.Context, s *store.Store) {
		var err error
		if billing, err = s.CreateProject(ctx, store.NewProject{Name: "Billing"}); err != nil {
			t.Fatal(err)
		}
	})
	parent := addJSON(t, "Parent")

	tests := []struct {
		name     string
		argv     []string
		wantCode int
		check    func(t *testing.T, got issueOut)
	}{
		{name: "clearing a due date", argv: []string{"--due", ""}, check: func(t *testing.T, got issueOut) {
			if got.DueOn != "" || got.Priority != "high" || got.Title != "Edited" {
				t.Errorf("got %+v, want no due date and the rest unchanged", got)
			}
		}},
		{name: "priority none", argv: []string{"--priority", "none"}, check: func(t *testing.T, got issueOut) {
			if got.Priority != "" {
				t.Errorf("priority = %q, want none", got.Priority)
			}
		}},
		{name: "parent 0 makes it top level", argv: []string{"--parent", "0"}, check: func(t *testing.T, got issueOut) {
			if got.ParentID != 0 {
				t.Errorf("parent = %d, want none", got.ParentID)
			}
		}},
		{name: "empty project removes it", argv: []string{"--project", ""}, check: func(t *testing.T, got issueOut) {
			if got.ProjectID != 0 {
				t.Errorf("project = %d, want none", got.ProjectID)
			}
		}},
		{name: "nothing to change", argv: nil, wantCode: 2},
		{name: "only global flags", argv: []string{"--reason", "x"}, wantCode: 2},
		{name: "rejected priority", argv: []string{"--priority", "critical"}, wantCode: 1},
		{name: "waiting without a person", argv: []string{"--status", "waiting"}, wantCode: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			is := addJSON(t, "Edited", "-p", "high", "--due", "2026-10-20", "--parent", itoa(parent.ID), "--project", itoa(billing.ID))
			r := run(t, append(append([]string{"edit", itoa(is.ID)}, tt.argv...), "--json")...)
			if r.code != tt.wantCode {
				t.Fatalf("exit %d, want %d: %s", r.code, tt.wantCode, r.stderr)
			}
			if tt.check != nil {
				tt.check(t, decode[issueOut](t, r.stdout))
			}
		})
	}
}

func TestStatusCommands(t *testing.T) {
	t.Run("done", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		got := decode[[]issueOut](t, mustRun(t, "done", itoa(is.ID), "--json").stdout)
		if len(got) != 1 || got[0].Status != "done" || got[0].ClosedAt == nil {
			t.Errorf("got %+v, want one done issue with a closed time", got)
		}
	})

	t.Run("several ids, one missing", func(t *testing.T) {
		newDB(t)
		a, b := addJSON(t, "a"), addJSON(t, "b")
		r := run(t, "done", itoa(a.ID), "99", itoa(b.ID))
		if r.code != 1 || !strings.Contains(r.stderr, "Issue 99 does not exist.") {
			t.Fatalf("exit %d, stderr %q; want 1 naming issue 99", r.code, r.stderr)
		}
		if got := titles(listJSON(t, "--status", "done")); !slices.Equal(got, []string{"a", "b"}) {
			t.Errorf("done = %v, want a and b", got)
		}
	})

	t.Run("reopen clears the closed time", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		mustRun(t, "drop", itoa(is.ID))
		got := decode[[]issueOut](t, mustRun(t, "reopen", itoa(is.ID), "--json").stdout)
		if got[0].Status != "open" || got[0].ClosedAt != nil {
			t.Errorf("got %+v, want open with no closed time", got[0])
		}
	})

	t.Run("wait", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		got := decode[issueOut](t, mustRun(t, "wait", itoa(is.ID), "--on", "QA", "--json").stdout)
		if got.Status != "waiting" || got.WaitingOn != "QA" {
			t.Errorf("got %+v, want waiting on QA", got)
		}
	})

	t.Run("wait without a person", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		r := run(t, "wait", itoa(is.ID))
		if r.code != 2 || !strings.Contains(r.stderr, "--on") {
			t.Errorf("exit %d, stderr %q; want 2 naming --on", r.code, r.stderr)
		}
		if got := listJSON(t); got[0].Status != "open" {
			t.Errorf("status = %s, want open", got[0].Status)
		}
	})
}
