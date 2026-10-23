package store

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
)

func titlesOf(issues []Issue) []string {
	out := make([]string, len(issues))
	for i, is := range issues {
		out[i] = is.Title
	}
	return out
}

func TestIssueViewSnoozedAndDeleted(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	mustAdd(t, s, NewIssue{Title: "awake"})
	mustAdd(t, s, NewIssue{Title: "wakes today", SnoozedUntil: "2026-10-14"}) // the test clock's date
	snoozed := mustAdd(t, s, NewIssue{Title: "snoozed", SnoozedUntil: "2026-11-01"})
	done := mustAdd(t, s, NewIssue{Title: "done", Status: StatusDone})

	tests := []struct {
		name string
		view query.View
		want []string
	}{
		{name: "snoozed only", view: query.View{Filters: []query.Filter{query.Is("snoozed", true)}}, want: []string{"snoozed"}},
		{name: "snoozed included", view: query.View{Filters: []query.Filter{query.IsAny("snoozed", []bool{true, false})}},
			want: []string{"awake", "wakes today", "snoozed"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page, err := s.ListIssues(ctx, tt.view)
			if err != nil {
				t.Fatal(err)
			}
			if got := titlesOf(page.Items); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("deleted issues of every status and snooze", func(t *testing.T) {
		for _, id := range []int64{snoozed.ID, done.ID} {
			if err := s.DeleteIssue(ctx, id); err != nil {
				t.Fatal(err)
			}
		}
		page, err := s.ListIssues(ctx, query.View{Filters: []query.Filter{query.Is("deleted", true)}})
		if err != nil {
			t.Fatal(err)
		}
		if got := titlesOf(page.Items); !slices.Equal(got, []string{"snoozed", "done"}) {
			t.Errorf("got %q, want snoozed and done", got)
		}
		for _, is := range page.Items {
			if is.DeletedAt.IsZero() {
				t.Errorf("issue %d has no deleted time", is.ID)
			}
		}
		if len(page.View.Filters) != 1 {
			t.Errorf("applied filters = %+v, want no defaults beside deleted", page.View.Filters)
		}
	})
}

// TestIssueViewToday reads Today as the clock moves from 2026-10-14: picked
// issues and no others.
func TestIssueViewToday(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, c := newTestStore(t)
	picked := mustAdd(t, s, NewIssue{Title: "picked", Today: true})
	mustAdd(t, s, NewIssue{Title: "due today", DueOn: "2026-10-14"})
	mustAdd(t, s, NewIssue{Title: "plain"})

	titles := func(filters ...query.Filter) []string {
		t.Helper()
		page, err := s.ListIssues(ctx, query.View{Filters: filters, PerPage: query.EveryMatch})
		if err != nil {
			t.Fatal(err)
		}
		return slices.Sorted(slices.Values(titlesOf(page.Items)))
	}
	check := func(name string, got []string, want ...string) {
		t.Helper()
		if slices.Sort(want); !slices.Equal(got, want) {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}

	check("Today's list", titles(query.Is("today", true)), "picked")
	check("Due today is not picked", titles(query.Is("today", false)), "due today", "plain")

	c.advance(3 * 24 * time.Hour)
	page, err := s.ListIssues(ctx, query.View{Filters: []query.Filter{query.Is("today", true)}})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].TodaySince != "2026-10-14" {
		t.Errorf("Carried over: Today three days on = %+v, want the pick from 2026-10-14", page.Items)
	}

	mustUpdate(t, s, picked.ID, IssuePatch{Today: ptr(false)})
	check("Unpicking", titles(query.Is("today", true)))
}

func TestIssueViewSorts(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, c := newTestStore(t)
	mustAdd(t, s, NewIssue{Title: "due 16th", DueOn: "2026-10-16"})
	c.advance(time.Minute)
	old := mustAdd(t, s, NewIssue{Title: "due 20th", DueOn: "2026-10-20"})
	c.advance(time.Minute)
	mustAdd(t, s, NewIssue{Title: "undated"})
	c.advance(time.Minute)
	mustUpdate(t, s, old.ID, IssuePatch{Notes: ptr("touched")})

	tests := []struct {
		name string
		sort query.Sort
		want []string
	}{
		{name: "due date descending", sort: query.Sort{Field: "due_on", Direction: query.Desc}, want: []string{"due 20th", "due 16th", "undated"}},
		{name: "due date ascending", sort: query.Sort{Field: "due_on", Direction: query.Asc}, want: []string{"due 16th", "due 20th", "undated"}},
		{name: "recently changed", sort: query.Sort{Field: "updated_at", Direction: query.Desc}, want: []string{"due 20th", "undated", "due 16th"}},
		{name: "title", sort: query.Sort{Field: "title", Direction: query.Asc}, want: []string{"due 16th", "due 20th", "undated"}},
		{name: "newest first", sort: query.Sort{Field: "id", Direction: query.Desc}, want: []string{"undated", "due 20th", "due 16th"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page, err := s.ListIssues(ctx, query.View{Sort: &tt.sort})
			if err != nil {
				t.Fatal(err)
			}
			if got := titlesOf(page.Items); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestIssuePaging(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, c := newTestStore(t)
	var all []int64
	due := map[int64]string{}
	for i := range 45 {
		// Three due dates, so the sort has long runs of ties.
		in := NewIssue{Title: "x", DueOn: []string{"2026-10-16", "2026-10-17", ""}[i%3]}
		is := mustAdd(t, s, in)
		all = append(all, is.ID)
		due[is.ID] = in.DueOn
		c.advance(time.Second)
	}
	byDue := &query.Sort{Field: "due_on", Direction: query.Asc}

	t.Run("second page", func(t *testing.T) {
		full, err := s.ListIssues(ctx, query.View{Sort: byDue, PerPage: query.EveryMatch})
		if err != nil {
			t.Fatal(err)
		}
		page, err := s.ListIssues(ctx, query.View{Sort: byDue, Page: 2, PerPage: 20})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(ids(page.Items), ids(full.Items[20:40])) || page.Total != 45 || page.TotalPages != 3 {
			t.Errorf("got %d items, total %d, %d pages; want the 21st to 40th of 45 in 3 pages", len(page.Items), page.Total, page.TotalPages)
		}
	})

	t.Run("past the end", func(t *testing.T) {
		page, err := s.ListIssues(ctx, query.View{Page: 4, PerPage: 20})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Items) != 0 || page.Total != 45 || page.TotalPages != 3 {
			t.Errorf("got %d items, total %d, %d pages; want none of 45 in 3 pages", len(page.Items), page.Total, page.TotalPages)
		}
	})

	t.Run("default page size", func(t *testing.T) {
		page, err := s.ListIssues(ctx, query.View{})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Items) != 30 || page.Total != 45 || page.PerPage != 30 || page.TotalPages != 2 || page.View.PerPage != 30 {
			t.Errorf("got %d items, total %d, per page %d (view %d), %d pages; want 30 of 45, 30 per page, 2 pages",
				len(page.Items), page.Total, page.PerPage, page.View.PerPage, page.TotalPages)
		}
	})

	t.Run("every match", func(t *testing.T) {
		page, err := s.ListIssues(ctx, query.View{PerPage: query.EveryMatch})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Items) != 45 || page.Total != 45 || page.TotalPages != 1 || page.Page != 1 {
			t.Errorf("got %d items, total %d, page %d of %d", len(page.Items), page.Total, page.Page, page.TotalPages)
		}
		page, err = s.ListIssues(ctx, query.View{Page: 2, PerPage: query.EveryMatch})
		if err != nil || len(page.Items) != 0 || page.Total != 45 {
			t.Errorf("page 2 of everything: %d items, total %d, err %v", len(page.Items), page.Total, err)
		}
	})

	t.Run("nothing matches", func(t *testing.T) {
		page, err := s.ListIssues(ctx, query.View{Search: "nothing like this"})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Items) != 0 || page.Total != 0 || page.TotalPages != 0 {
			t.Errorf("got %+v, want an empty page with 0 pages", page)
		}
	})

	t.Run("pages with ties neither repeat nor skip", func(t *testing.T) {
		for _, dir := range []query.Direction{query.Asc, query.Desc} {
			var seen []int64
			for p := 1; ; p++ {
				page, err := s.ListIssues(ctx, query.View{Sort: &query.Sort{Field: "due_on", Direction: dir}, Page: p, PerPage: 7})
				if err != nil {
					t.Fatal(err)
				}
				if len(page.Items) == 0 {
					break
				}
				seen = append(seen, ids(page.Items)...)
			}
			// Ties go by id in the sort's direction, so a missing tie-break
			// shows under desc; undated issues come last either way.
			want := slices.Clone(all)
			slices.SortFunc(want, func(a, b int64) int {
				if (due[a] == "") != (due[b] == "") {
					if due[a] == "" {
						return 1
					}
					return -1
				}
				d := cmp.Or(cmp.Compare(due[a], due[b]), cmp.Compare(a, b))
				if dir == query.Desc {
					return -d
				}
				return d
			})
			if !slices.Equal(seen, want) {
				t.Errorf("%s: pages held %v, want %v", dir, seen, want)
			}
		}
	})

	t.Run("bad paging", func(t *testing.T) {
		for _, v := range []query.View{{PerPage: -2}, {Page: -1}} {
			if _, err := s.ListIssues(ctx, v); !errors.Is(err, errs.Invalid) {
				t.Errorf("ListIssues(%+v) err = %v, want invalid", v, err)
			}
		}
	})
}

func TestIssueViewTimesAtTheEdges(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, c := newTestStore(t)
	c.t = time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC)
	closed := mustAdd(t, s, NewIssue{Title: "closed at nine"})
	mustUpdate(t, s, closed.ID, IssuePatch{Status: ptr(StatusDone)})
	every := query.IsAny("status", Statuses())

	tests := []struct {
		name string
		f    query.Filter
		want []string
	}{
		// 09:00:00 is before 09:00:00.5 and not on or after it.
		{name: "before an instant within a second", f: query.Where("closed_at", query.OpBefore, "2026-10-14T09:00:00.5Z"), want: []string{"closed at nine"}},
		{name: "on or before it", f: query.Where("closed_at", query.OpBeforeInc, "2026-10-14T09:00:00.5Z"), want: []string{"closed at nine"}},
		{name: "after it", f: query.Where("closed_at", query.OpAfter, "2026-10-14T09:00:00.5Z")},
		{name: "on or after it", f: query.Where("closed_at", query.OpAfterInc, "2026-10-14T09:00:00.5Z")},
		// The last day ends after every stored time, as does an instant past it.
		{name: "before the last day", f: query.Where("closed_at", query.OpBefore, "9999-12-31"), want: []string{"closed at nine"}},
		{name: "on or before the last day", f: query.Where("closed_at", query.OpBeforeInc, "9999-12-31"), want: []string{"closed at nine"}},
		{name: "after the last day", f: query.Where("closed_at", query.OpAfter, "9999-12-31")},
		{name: "before an instant past the last day", f: query.Where("closed_at", query.OpBefore, "9999-12-31T23:59:59-01:00"), want: []string{"closed at nine"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page, err := s.ListIssues(ctx, query.View{Filters: []query.Filter{every, tt.f}})
			if err != nil {
				t.Fatal(err)
			}
			if got := titlesOf(page.Items); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
