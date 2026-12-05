package cli

import (
	"context"
	jsonv2 "encoding/json/v2"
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
	for _, v := range []any{issueOut{}, issueDetailOut{}, relationOut{}, linkOut{}, commentOut{}, projectOut{}, projectDetailOut{}, labelOut{}} {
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

	// A fixed zone, since the machine's own may be UTC and hide a missing conversion.
	at := time.Date(2026, 10, 14, 9, 0, 0, 0, time.FixedZone("", -7*60*60))
	is := store.Issue{Revision: 42, ID: 1, Title: "x", Status: store.StatusOpen, Priority: store.PriorityNone, CreatedAt: at, UpdatedAt: at, ClosedAt: at}
	b, err := jsonv2.Marshal(toIssue(is), jsonv2.Deterministic(true))
	if err != nil {
		t.Fatal(err)
	}
	got := decode[map[string]any](t, string(b))
	if got["revision"] != float64(42) {
		t.Fatalf("revision = %v", got["revision"])
	}
	var keys []string
	for k := range got {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if want := []string{"closed_at", "created_at", "id", "revision", "status", "title", "updated_at"}; !slices.Equal(keys, want) {
		t.Errorf("keys = %v, want only %v", keys, want)
	}
	if got["created_at"] != "2026-10-14T16:00:00Z" || got["closed_at"] != "2026-10-14T16:00:00Z" {
		t.Errorf("created_at %v, closed_at %v; want both 2026-10-14T16:00:00Z", got["created_at"], got["closed_at"])
	}
}

func TestAdd(t *testing.T) {
	newDB(t)
	who := addPeople(t, "Sam", "QA", "Sam Lee", "Alex Kim")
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
		{name: "Capture a possibility", argv: []string{"Maybe", "--status", "someday"}, want: issueOut{Title: "Maybe", Status: "someday"}},
		{
			name: "Add with flags",
			argv: []string{"Reply on ABC-123", "-p", "high", "--due", "2026-10-20", "--owed-to", "Sam", "--source", "acme/repo"},
			want: issueOut{Title: "Reply on ABC-123", Status: "open", Priority: "high", DueOn: "2026-10-20",
				OwedTo: []personRefOut{{who["Sam"], "Sam"}}, Source: "acme/repo"},
		},
		{
			name: "Add waiting",
			argv: []string{"Review acme/repo#12", "--wait-on", "QA"},
			want: issueOut{Title: "Review acme/repo#12", Status: "waiting", WaitingOn: []personRefOut{{who["QA"], "QA"}}},
		},
		{
			name: "Waiting on two people",
			argv: []string{"Review acme/repo#12", "--wait-on", "sam lee", "--wait-on", itoa(who["Alex Kim"])},
			want: issueOut{Title: "Review acme/repo#12", Status: "waiting",
				WaitingOn: []personRefOut{{who["Alex Kim"], "Alex Kim"}, {who["Sam Lee"], "Sam Lee"}}},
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
			tt.want.Revision = 1
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("added %+v\nwant  %+v", got, tt.want)
			}
		})
	}

	t.Run("Owed to someone unknown", func(t *testing.T) {
		before := len(listJSON(t, "--all"))
		r := run(t, "add", "Send the notes", "--owed-to", "Nobody")
		if r.code != 1 || !strings.Contains(r.stderr, `"Nobody" does not exist`) {
			t.Errorf("exit %d, stderr %q; want 1 saying Nobody does not exist", r.code, r.stderr)
		}
		if after := len(listJSON(t, "--all")); after != before {
			t.Errorf("issues went from %d to %d", before, after)
		}
	})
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
	addPeople(t, "QA")
	open := addJSON(t, "Open one", "--owed-to", "QA", "-p", "urgent", "--due", "2026-10-20", "--link", prURL)
	waiting := addJSON(t, "Waiting one", "--wait-on", "qa", "-p", "high", "--parent", itoa(open.ID))
	done := addJSON(t, "Done one")
	snoozed := addJSON(t, "Snoozed one", "--snooze", "2099-01-01")
	gone := addJSON(t, "Deleted one")
	someday := addJSON(t, "Maybe", "--status", "someday")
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
		// --all, so issues that are not QA's are there to leave out.
		{name: "Waiting on a person", argv: []string{"--all", "--person", "qa"}, want: []string{open.Title, waiting.Title}},
		{name: "Find possibilities", argv: []string{"--status", "someday"}, want: []string{someday.Title}},
		{name: "done today", argv: []string{"--status", "done", "--closed-since", "today"}, want: []string{done.Title}},
		{name: "nothing closed since tomorrow", argv: []string{"--status", "done", "--closed-since", "tomorrow"}, want: nil},
		{name: "everything live", argv: []string{"--all"}, want: []string{open.Title, waiting.Title, done.Title, snoozed.Title, someday.Title}},
		{name: "snoozed included", argv: []string{"--snoozed"}, want: []string{open.Title, waiting.Title, snoozed.Title}},
		{name: "labels all required", argv: []string{"--label", "review", "--label", "billing"}, want: []string{open.Title}},
		{name: "deleted", argv: []string{"--deleted"}, want: []string{gone.Title}},
		{name: "text", argv: []string{"--text", "WAITING"}, want: []string{waiting.Title}},
		{name: "due", argv: []string{"--due", "2026-10-20"}, want: []string{open.Title}},
		{name: "parent", argv: []string{"--parent", itoa(open.ID)}, want: []string{waiting.Title}},
		{name: "top", argv: []string{"--top"}, want: []string{open.Title}},
		{name: "link", argv: []string{"--link", "acme/repo#12"}, want: []string{open.Title}},
		// No priority sorts last either way, and by id the snoozed issue would lead.
		{name: "desc alone reverses priority", argv: []string{"--snoozed", "--desc"}, want: []string{waiting.Title, open.Title, snoozed.Title}},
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
		for _, w := range []string{"ID", "TITLE", "Open one", "owed to QA", "labels billing review", "waiting on QA"} {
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
		"acme/repo#12", "A comment", "\n    over two lines\n"} {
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

func TestShowTimeDoing(t *testing.T) {
	newDB(t)
	is := addJSON(t, "x")
	for _, cmd := range []string{"start", "reopen", "start"} {
		mustRun(t, cmd, itoa(is.ID))
	}
	// The store's clock is the real one, so the stretches are moved back:
	// 30 minutes yesterday, and the current one begun an hour ago.
	now := time.Now().UTC().Truncate(time.Second)
	at := func(d time.Duration) string { return now.Add(-d).Format(time.RFC3339) }
	storeRaw(t,
		`UPDATE changesets SET at = '`+at(25*time.Hour)+`' WHERE id = 2`,
		`UPDATE changesets SET at = '`+at(24*time.Hour+30*time.Minute)+`' WHERE id = 3`,
		`UPDATE changesets SET at = '`+at(time.Hour)+`' WHERE id = 4`,
	)
	out := mustRun(t, "show", itoa(is.ID)).stdout
	for _, w := range []string{`Doing:\s+since ` + now.Add(-time.Hour).Local().Format("2006-01-02 15:04") + `\n`, `Time doing:\s+1h 30m\n`} {
		if !regexp.MustCompile(w).MatchString(out) {
			t.Errorf("show lacks %q:\n%s", w, out)
		}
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

	addPeople(t, "Sam Lee", "Alex Kim")
	tests := []struct {
		name     string
		add      []string // more flags for the issue edited
		argv     []string
		wantCode int
		check    func(t *testing.T, got issueOut)
	}{
		{name: "Set aside from the command line", argv: []string{"--status", "someday"}, check: func(t *testing.T, got issueOut) {
			if got.Status != "someday" {
				t.Errorf("status = %s", got.Status)
			}
		}},
		{name: "Owed to no one", add: []string{"--owed-to", "Sam Lee", "--owed-to", "Alex Kim"}, argv: []string{"--owed-to", ""}, check: func(t *testing.T, got issueOut) {
			if len(got.OwedTo) != 0 || got.Priority != "high" || got.Title != "Edited" {
				t.Errorf("got %+v, want owed to no one and the rest unchanged", got)
			}
		}},
		{name: "empty person among others", add: []string{"--owed-to", "Alex Kim"}, argv: []string{"--owed-to", "Sam Lee", "--owed-to", ""}, wantCode: 2},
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
			is := addJSON(t, append([]string{"Edited", "-p", "high", "--due", "2026-10-20", "--parent", itoa(parent.ID), "--project", itoa(billing.ID)}, tt.add...)...)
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

func TestEditFields(t *testing.T) {
	newDB(t)
	who := addPeople(t, "QA", "Sam")
	billing, launch := projectJSON(t, "add", "Billing"), projectJSON(t, "add", "Launch")
	id := itoa(addJSON(t, "Draft plan", "--wait-on", "QA").ID)
	show := func() issueOut {
		t.Helper()
		return decode[issueDetailOut](t, mustRun(t, "show", id, "--json").stdout).issueOut
	}

	// One edit per flag, so each must count as a change on its own.
	for _, argv := range [][]string{
		{"--title", "Reply on ABC-123"}, {"--notes", "-"}, {"--wait-on", "Sam"}, {"--owed-to", "QA"}, {"--project", itoa(launch.ID)},
	} {
		if r := runWith(t, context.Background(), "first line\nsecond line\n", time.Now, append([]string{"edit", id}, argv...)...); r.code != 0 {
			t.Fatalf("edit %v exited %d: %s", argv, r.code, r.stderr)
		}
	}
	got := show()
	if got.Title != "Reply on ABC-123" || got.Notes != "first line\nsecond line" || !reflect.DeepEqual(got.WaitingOn, []personRefOut{{who["Sam"], "Sam"}}) ||
		!reflect.DeepEqual(got.OwedTo, []personRefOut{{who["QA"], "QA"}}) || got.ProjectID != launch.ID {
		t.Errorf("got %+v, want every field edited", got)
	}
	mustRun(t, "edit", id, "--project", "billing")
	if got := show(); got.ProjectID != billing.ID {
		t.Errorf("project = %d, want %d by name", got.ProjectID, billing.ID)
	}

	mustRun(t, "project", "edit", "billing", "--name", "Billing v2")
	if p := decode[projectDetailOut](t, mustRun(t, "project", "show", itoa(billing.ID), "--json").stdout); p.Name != "Billing v2" {
		t.Errorf("project name = %q, want Billing v2", p.Name)
	}
}

func TestToday(t *testing.T) {
	t.Run("Picking an issue", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		if got := decode[issueOut](t, mustRun(t, "edit", itoa(is.ID), "--today", "--json").stdout); got.TodaySince == "" {
			t.Errorf("got %+v, want it picked", got)
		}
	})

	t.Run("What today holds", func(t *testing.T) {
		newDB(t)
		picked := addJSON(t, "picked")
		addJSON(t, "plain")
		mustRun(t, "edit", itoa(picked.ID), "--today")
		page := decode[pageOut[issueOut]](t, mustRun(t, "today", "--json").stdout)
		if got := titles(page.Items); !slices.Equal(got, []string{"picked"}) {
			t.Errorf("today = %v, want picked alone", got)
		}
		if out := mustRun(t, "today").stdout; !strings.Contains(out, "picked") || strings.Contains(out, "plain") {
			t.Errorf("today prints\n%s\nwant picked and not plain", out)
		}
	})

	// The day is read from the pick's own today_since, so neither case can
	// fail across midnight: today is that day, or the day after it.
	pickDay := func(t *testing.T) (issueOut, time.Time) {
		t.Helper()
		is := addJSON(t, "picked", "--today")
		day, err := time.ParseInLocation(time.DateOnly, is.TodaySince, time.Local)
		if err != nil {
			t.Fatal(err)
		}
		return is, day.Add(12 * time.Hour)
	}
	at := func(when time.Time) func() time.Time { return func() time.Time { return when } }

	t.Run("Carried over", func(t *testing.T) {
		newDB(t)
		is, day := pickDay(t)
		r := runWith(t, context.Background(), "", at(day.AddDate(0, 0, 1)), "today")
		if r.code != 0 || !strings.Contains(r.stdout, "picked "+is.TodaySince) {
			t.Errorf("today the day after prints\n%s\nwant picked %s", r.stdout, is.TodaySince)
		}
	})

	t.Run("Picked today", func(t *testing.T) {
		newDB(t)
		is, day := pickDay(t)
		r := runWith(t, context.Background(), "", at(day), "today")
		if r.code != 0 || !strings.Contains(r.stdout, "picked") || strings.Contains(r.stdout, "picked "+is.TodaySince) {
			t.Errorf("today on the pick's day prints\n%s\nwant the pick with no day", r.stdout)
		}
		page := decode[pageOut[issueOut]](t, runWith(t, context.Background(), "", at(day), "today", "--json").stdout)
		if len(page.Items) != 1 || page.Items[0].TodaySince != is.TodaySince {
			t.Errorf("today --json gives %+v, want today_since %s", page.Items, is.TodaySince)
		}
		if out := mustRun(t, "list").stdout; !strings.Contains(out, "picked "+is.TodaySince) {
			t.Errorf("list prints\n%s\nwant picked %s", out, is.TodaySince)
		}
		if out := mustRun(t, "show", itoa(is.ID)).stdout; !strings.Contains(out, "since "+is.TodaySince) {
			t.Errorf("show prints\n%s\nwant the day it was picked", out)
		}
	})

	t.Run("Every pick on one page", func(t *testing.T) {
		newDB(t)
		for range 35 {
			addJSON(t, "x", "--today")
		}
		if out := mustRun(t, "today").stdout; strings.Contains(out, "Page ") || strings.Count(out, "\n") != 36 {
			t.Errorf("today prints %d lines, want a header and 35 picks with no page line", strings.Count(out, "\n"))
		}
	})

	t.Run("Unpicking", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x", "--today")
		if got := decode[issueOut](t, mustRun(t, "edit", itoa(is.ID), "--today=false", "--json").stdout); got.TodaySince != "" {
			t.Errorf("got %+v, want it no longer picked", got)
		}
	})

	t.Run("Picking a closed issue", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		mustRun(t, "done", itoa(is.ID))
		if r := run(t, "edit", itoa(is.ID), "--today"); r.code != 1 || !strings.Contains(r.stderr, "cannot be picked for today") {
			t.Errorf("exit %d, stderr %q; want 1 saying it cannot be picked", r.code, r.stderr)
		}
	})

	t.Run("today only lists", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		if r := run(t, "today", itoa(is.ID)); r.code != 2 {
			t.Errorf("today with an id exit %d, want 2", r.code)
		}
	})

	t.Run("Add for today", func(t *testing.T) {
		newDB(t)
		before := time.Now()
		if is := addJSON(t, "Reply on ABC-123", "--today"); !slices.Contains(spanDays(before), is.TodaySince) {
			t.Errorf("today_since = %q, want today", is.TodaySince)
		}
	})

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

	t.Run("Start", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		got := decode[[]issueOut](t, mustRun(t, "start", itoa(is.ID), "--json").stdout)
		if len(got) != 1 || got[0].Status != "doing" || got[0].TodaySince == "" {
			t.Errorf("got %+v, want one doing issue picked for today", got)
		}
	})

	t.Run("drop", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "x")
		mustRun(t, "drop", itoa(is.ID))
		if got := titles(listJSON(t, "--status", "dropped")); !slices.Equal(got, []string{"x"}) {
			t.Errorf("dropped = %v, want x", got)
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

	t.Run("Waiting on two people", func(t *testing.T) {
		newDB(t)
		who := addPeople(t, "QA", "Sam Lee", "Alex Kim")
		is := addJSON(t, "x", "--wait-on", "QA")
		got := decode[issueOut](t, mustRun(t, "wait", itoa(is.ID), "--on", "Sam Lee", "--on", "Alex Kim", "--json").stdout)
		want := []personRefOut{{who["Alex Kim"], "Alex Kim"}, {who["Sam Lee"], "Sam Lee"}}
		if got.Status != "waiting" || !reflect.DeepEqual(got.WaitingOn, want) {
			t.Errorf("got %+v, want waiting on Alex Kim and Sam Lee alone", got)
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
