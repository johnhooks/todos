package store

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
)

func TestGetIssueWithEverySubIssue(t *testing.T) {
	t.Parallel()
	s, _ := newTestStore(t)
	parent := mustAdd(t, s, NewIssue{Title: "Parent"})
	var want []int64
	for range query.DefaultPerPage + 1 {
		child := mustAdd(t, s, NewIssue{Title: "Child", ParentID: parent.ID})
		want = append(want, child.ID)
	}
	got, err := s.GetIssue(context.Background(), parent.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ids(got.SubIssues), want) {
		t.Errorf("sub-issues = %v, want %v", ids(got.SubIssues), want)
	}
}

func TestGetIssueWithEverything(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	proj := mustProject(t, s, "Billing migration")
	parent := mustAdd(t, s, NewIssue{Title: "Parent", ProjectID: ptr(proj.ID)})
	is := mustAdd(t, s, NewIssue{Title: "Middle", ParentID: parent.ID})
	child := mustAdd(t, s, NewIssue{Title: "Child", ParentID: is.ID})
	closedChild := mustAdd(t, s, NewIssue{Title: "Closed child", ParentID: is.ID, Status: StatusDone})
	if err := s.AddLabel(ctx, is.ID, "review"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddLink(ctx, is.ID, "https://github.com/acme/repo/pull/12"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddComment(ctx, is.ID, "first"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddComment(ctx, is.ID, "second"); err != nil {
		t.Fatal(err)
	}

	got, err := s.GetIssue(ctx, is.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Parent == nil || got.Parent.ID != parent.ID {
		t.Errorf("parent = %+v", got.Parent)
	}
	if got.ProjectID != proj.ID || got.ProjectName != proj.Name {
		t.Errorf("project = %d %q", got.ProjectID, got.ProjectName)
	}
	if !reflect.DeepEqual(ids(got.SubIssues), []int64{child.ID, closedChild.ID}) {
		t.Errorf("sub-issues = %v", ids(got.SubIssues))
	}
	if !reflect.DeepEqual(got.Labels, []string{"review"}) {
		t.Errorf("labels = %v", got.Labels)
	}
	if len(got.Links) != 1 || got.Links[0].Ref != "acme/repo#12" {
		t.Errorf("links = %+v", got.Links)
	}
	if len(got.Comments) != 2 || got.Comments[0].Body != "first" || got.Comments[1].Body != "second" {
		t.Errorf("comments = %+v", got.Comments)
	}
	if got.SubIssues == nil || got.SubIssueCount != 2 || got.SubIssueClosedCount != 1 {
		t.Errorf("sub-issue counts = %d/%d", got.SubIssueClosedCount, got.SubIssueCount)
	}

	if _, err := s.GetIssue(ctx, 999); !errors.Is(err, errs.IssueNotFound) {
		t.Errorf("missing issue error = %v", err)
	}
}

// listFixture builds a small list on the 13th, the day before the one its
// test reads on, and returns its issues by name.
func listFixture(t *testing.T) (*Store, *clock, map[string]Issue) {
	t.Helper()
	ctx := context.Background()
	s, c := newTestStore(t)
	c.t = time.Date(2026, 10, 13, 9, 0, 0, 0, time.UTC)
	proj := mustProject(t, s, "Billing migration")
	mustRoster(t, s)
	m := map[string]Issue{}
	add := func(name string, in NewIssue) {
		in.Title = name
		m[name] = mustAdd(t, s, in)
		c.advance(time.Minute)
	}
	add("Rebase the stacked PR", NewIssue{Notes: "after review"})
	add("Reply on ABC-123", NewIssue{Notes: "mention the REBASE plan", Priority: PriorityHigh, OwedTo: []int64{sam}})
	add("Confirm CI run", NewIssue{Status: StatusWaiting, WaitingOn: []int64{qa}, DueOn: "2026-10-20"})
	add("Ship 50% rollout", NewIssue{DueOn: "2026-10-25", ProjectID: ptr(proj.ID), OwedTo: []int64{qa}})
	add("Ship 50 percent", NewIssue{})
	add("Old done", NewIssue{Status: StatusDone})
	add("Dropped", NewIssue{Status: StatusDropped})
	add("Snoozed", NewIssue{SnoozedUntil: "2026-10-21"})
	add("Wakes today", NewIssue{SnoozedUntil: "2026-10-14"})
	add("Child of rebase", NewIssue{ParentID: m["Rebase the stacked PR"].ID})
	add("Urgent", NewIssue{Priority: PriorityUrgent})

	for _, l := range []struct{ issue, label string }{
		{"Rebase the stacked PR", "review"},
		{"Rebase the stacked PR", "git"},
		{"Reply on ABC-123", "review"},
	} {
		if err := s.AddLabel(ctx, m[l.issue].ID, l.label); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.AddLink(ctx, m["Reply on ABC-123"].ID, "https://github.com/acme/repo/pull/12"); err != nil {
		t.Fatal(err)
	}
	return s, c, m
}

// Default list and Defaults shown: doing is live, so the defaults hold it
// beside open and waiting.
func TestDefaultListHoldsDoing(t *testing.T) {
	t.Parallel()
	s, c := newTestStore(t)
	open := mustAdd(t, s, NewIssue{Title: "Open"})
	c.advance(time.Minute)
	doing := mustAdd(t, s, NewIssue{Title: "Doing", Status: StatusDoing})
	mustAdd(t, s, NewIssue{Title: "Done", Status: StatusDone})
	page, err := s.ListIssues(context.Background(), query.View{})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ids(page.Items), []int64{open.ID, doing.ID}; !reflect.DeepEqual(got, want) {
		t.Errorf("default list = %v, want %v", got, want)
	}
	if got, want := page.View.Filters[0], query.IsAny("status", []string{"open", "doing", "waiting"}); !reflect.DeepEqual(got, want) {
		t.Errorf("status default = %+v, want %+v", got, want)
	}
}

func TestListIssueFilters(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, c, m := listFixture(t)

	// Close one issue "today" and leave the other closed issues yesterday.
	c.t = time.Date(2026, 10, 14, 15, 0, 0, 0, time.UTC)
	mustUpdate(t, s, m["Ship 50 percent"].ID, IssuePatch{Status: ptr(StatusDone)})
	startOfToday := time.Date(2026, 10, 14, 12, 0, 0, 0, time.UTC)

	all := query.IsAny("status", Statuses())
	view := func(fs ...query.Filter) query.View { return query.View{Filters: fs} }
	tests := []struct {
		name    string
		view    query.View
		want    []string
		wantErr error
	}{
		{
			name: "default list is open and waiting, not snoozed",
			view: query.View{},
			want: []string{"Urgent", "Reply on ABC-123", "Confirm CI run", "Ship 50% rollout", "Rebase the stacked PR", "Wakes today", "Child of rebase"},
		},
		{name: "text matches title or notes ignoring case", view: query.View{Search: "rebase"}, want: []string{"Reply on ABC-123", "Rebase the stacked PR", "Child of rebase"}},
		{name: "text percent is literal", view: query.View{Search: "50%", Filters: []query.Filter{all}}, want: []string{"Ship 50% rollout"}},
		{name: "text underscore is literal", view: query.View{Search: "_", Filters: []query.Filter{all}}, want: nil},
		{name: "due on or before", view: view(query.Where("due_on", query.OpBeforeInc, "2026-10-20")), want: []string{"Confirm CI run"}},
		{name: "error on invalid due filter", view: view(query.Where("due_on", query.OpBeforeInc, "soon")), wantErr: errs.Invalid},
		{name: "sub-issues of one issue", view: view(query.Is("parent_id", m["Rebase the stacked PR"].ID)), want: []string{"Child of rebase"}},
		{name: "top level only", view: query.View{Search: "rebase", Filters: []query.Filter{query.Is("parent_id", nil)}}, want: []string{"Reply on ABC-123", "Rebase the stacked PR"}},
		{name: "project", view: view(query.Is("project_id", m["Ship 50% rollout"].ProjectID)), want: []string{"Ship 50% rollout"}},
		{name: "no project", view: query.View{Search: "ship", Filters: []query.Filter{all, query.Is("project_id", nil)}}, want: []string{"Ship 50 percent"}},
		{name: "any project", view: view(query.IsNot("project_id", nil)), want: []string{"Ship 50% rollout"}},
		{name: "one label", view: view(query.IsAny("labels", []string{"REVIEW"})), want: []string{"Reply on ABC-123", "Rebase the stacked PR"}},
		{name: "all labels", view: view(query.IsAll("labels", []string{"review", "git"})), want: []string{"Rebase the stacked PR"}},
		{name: "any of two labels", view: view(query.IsAny("labels", []string{"git", "review"})), want: []string{"Reply on ABC-123", "Rebase the stacked PR"}},
		{name: "none of the labels", view: query.View{Search: "rebase", Filters: []query.Filter{query.IsNone("labels", []string{"review"})}}, want: []string{"Child of rebase"}},
		{name: "Person filter", view: view(query.Is("person", qa)), want: []string{"Confirm CI run", "Ship 50% rollout"}},
		{name: "priorities", view: view(query.IsAny("priority", []string{"urgent", "high"})), want: []string{"Urgent", "Reply on ABC-123"}},
		{name: "no priority", view: view(query.Is("priority", "none")), want: []string{"Confirm CI run", "Ship 50% rollout", "Rebase the stacked PR", "Wakes today", "Child of rebase"}},
		{name: "priority excluded", view: view(query.IsNone("priority", []string{"none"})), want: []string{"Urgent", "Reply on ABC-123"}},
		{name: "error on unknown priority filter", view: view(query.IsAny("priority", []string{"critical"})), wantErr: errs.Invalid},
		{name: "already tracked by ref", view: view(query.Is("link", "acme/repo#12")), want: []string{"Reply on ABC-123"}},
		{name: "already tracked by url", view: view(query.Is("link", "https://github.com/Acme/Repo/pull/12/files")), want: []string{"Reply on ABC-123"}},
		{name: "done today", view: view(query.Is("status", "done"), query.Where("closed_at", query.OpAfterInc, startOfToday.Format(time.RFC3339))), want: []string{"Ship 50 percent"}},
		{name: "all done", view: view(query.Is("status", "done")), want: []string{"Ship 50 percent", "Old done"}},
		{name: "status excluded", view: view(query.IsNot("status", "open")), want: []string{"Confirm CI run", "Ship 50 percent", "Old done", "Dropped"}},
		{name: "closed today", view: view(all, query.Where("closed_at", query.OpOn, "2026-10-14")), want: []string{"Ship 50 percent"}},
		{name: "closed before today", view: view(all, query.Where("closed_at", query.OpBefore, "2026-10-14")), want: []string{"Old done", "Dropped"}},
		{name: "never closed", view: query.View{Search: "ship", Filters: []query.Filter{all, query.Is("closed_at", nil)}}, want: []string{"Ship 50% rollout"}},
		{name: "combination", view: query.View{Search: "re", Filters: []query.Filter{query.IsAny("labels", []string{"review"}), query.Is("priority", "high")}}, want: []string{"Reply on ABC-123"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.ListIssues(ctx, tt.view)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ListIssues() error = %v, wantErr %v", err, tt.wantErr)
			}
			var names []string
			for _, is := range got.Items {
				names = append(names, is.Title)
			}
			if !reflect.DeepEqual(names, tt.want) {
				t.Errorf("ListIssues() = %q, want %q", names, tt.want)
			}
		})
	}
}

func TestSnoozeUsesLocalDate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, c := newTestStore(t)
	mustAdd(t, s, NewIssue{Title: "Thursday", SnoozedUntil: "2026-10-15"})

	tests := []struct {
		name    string
		now     time.Time
		visible bool
	}{
		// 23:30 on the 14th in UTC-7 is already the 15th in UTC; the local date decides.
		{name: "hidden the evening before in local time", now: time.Date(2026, 10, 14, 23, 30, 0, 0, time.FixedZone("UTC-7", -7*3600)), visible: false},
		{name: "back on the date", now: time.Date(2026, 10, 15, 0, 5, 0, 0, time.FixedZone("UTC-7", -7*3600)), visible: true},
		{name: "still visible after the date", now: time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC), visible: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c.t = tt.now
			got, err := list(ctx, s)
			if err != nil {
				t.Fatal(err)
			}
			if (len(got) == 1) != tt.visible {
				t.Errorf("visible = %v, want %v", len(got) == 1, tt.visible)
			}
		})
	}
}

func TestListRowExtrasAndOrder(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("sub-issue progress", func(t *testing.T) {
		s, _ := newTestStore(t)
		mustRoster(t, s)
		parent := mustAdd(t, s, NewIssue{Title: "Roll out the config to every server"})
		for i, st := range []Status{StatusDone, StatusDone, StatusDone, StatusDropped, StatusOpen, StatusOpen, StatusOpen, StatusOpen, StatusOpen} {
			in := NewIssue{Title: "server", ParentID: parent.ID, Status: st}
			if i == 4 {
				in.Status, in.WaitingOn = StatusWaiting, []int64{qa}
			}
			mustAdd(t, s, in)
		}
		got, err := list(ctx, s, query.Is("parent_id", nil))
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].SubIssueCount != 9 || got[0].SubIssueClosedCount != 4 {
			t.Errorf("got %d issues, progress %d/%d, want 4/9", len(got), got[0].SubIssueClosedCount, got[0].SubIssueCount)
		}
	})

	t.Run("people", func(t *testing.T) {
		s, _ := newTestStore(t)
		mustRoster(t, s)
		mustAdd(t, s, NewIssue{Title: "a", Status: StatusWaiting, WaitingOn: []int64{sam}, OwedTo: []int64{alex}})
		got, err := list(ctx, s)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || !sameIDs(got[0].WaitingOn, sam) || !sameIDs(got[0].OwedTo, alex) {
			t.Errorf("got %+v, want waiting on Sam Lee and owed to Alex Kim", got)
		}
	})

	t.Run("ordering", func(t *testing.T) {
		s, c := newTestStore(t)
		add := func(title string, in NewIssue) {
			in.Title = title
			mustAdd(t, s, in)
			c.advance(time.Minute)
		}
		add("no priority, undated, oldest", NewIssue{})
		add("low, due tomorrow", NewIssue{Priority: PriorityLow, DueOn: "2026-10-15"})
		add("urgent, undated", NewIssue{Priority: PriorityUrgent})
		add("low, due today", NewIssue{Priority: PriorityLow, DueOn: "2026-10-14"})
		add("low, undated", NewIssue{Priority: PriorityLow})
		add("no priority, due", NewIssue{DueOn: "2026-10-30"})
		add("no priority, undated, newest", NewIssue{})

		got, err := list(ctx, s)
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, is := range got {
			names = append(names, is.Title)
		}
		want := []string{
			"urgent, undated",
			"low, due today",
			"low, due tomorrow",
			"low, undated",
			"no priority, due",
			"no priority, undated, oldest",
			"no priority, undated, newest",
		}
		if !reflect.DeepEqual(names, want) {
			t.Errorf("order = %q\nwant    %q", names, want)
		}
	})

	t.Run("rows carry labels, project and parent", func(t *testing.T) {
		s, _ := newTestStore(t)
		proj := mustProject(t, s, "P")
		parent := mustAdd(t, s, NewIssue{Title: "parent", ProjectID: ptr(proj.ID)})
		child := mustAdd(t, s, NewIssue{Title: "child", ParentID: parent.ID})
		if err := s.AddLabel(ctx, child.ID, "b"); err != nil {
			t.Fatal(err)
		}
		if err := s.AddLabel(ctx, child.ID, "a"); err != nil {
			t.Fatal(err)
		}
		got, err := list(ctx, s, query.Is("parent_id", parent.ID))
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].ParentID != parent.ID || got[0].ProjectName != "P" || !reflect.DeepEqual(got[0].Labels, []string{"a", "b"}) {
			t.Errorf("row = %+v", got)
		}
	})
}
