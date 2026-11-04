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

func TestSomeday(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("Set work aside and promote a possibility", func(t *testing.T) {
		s, _ := newTestStore(t)
		mustRoster(t, s)
		parent := mustAdd(t, s, NewIssue{Title: "parent"})
		is := mustAdd(t, s, NewIssue{Title: "x", ParentID: parent.ID, Status: StatusWaiting, WaitingOn: []int64{qa}, OwedTo: []int64{sam}, DueOn: "2026-11-01", Today: true})
		child := mustAdd(t, s, NewIssue{Title: "child", ParentID: is.ID, Today: true})
		other := mustAdd(t, s, NewIssue{Title: "dependent", Today: true})
		relate(t, s, is.ID, RelationBlocks, other.ID)
		before, err := s.GetIssue(ctx, is.ID)
		if err != nil {
			t.Fatal(err)
		}
		got := mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusSomeday), IfRevision: &before.Revision})
		if got.Status != StatusSomeday || got.TodaySince != "" || got.SnoozedUntil != "" || len(got.WaitingOn) != 0 || !sameIDs(got.OwedTo, sam) || got.DueOn != is.DueOn || got.Revision <= before.Revision {
			t.Fatalf("set aside: %+v", got)
		}
		for _, old := range []Issue{parent, child, other} {
			current, err := s.GetIssue(ctx, old.ID)
			if err != nil {
				t.Fatal(err)
			}
			if current.Status != old.Status || current.TodaySince != old.TodaySince {
				t.Fatalf("related issue changed: %+v", current)
			}
		}
		got = mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusOpen)})
		if got.TodaySince != "" || got.SnoozedUntil != "" {
			t.Fatal("promotion selected work")
		}
	})
	t.Run("Set snoozed work aside", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "x", SnoozedUntil: "2026-11-01"})
		got := mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusSomeday)})
		if got.SnoozedUntil != "" {
			t.Fatal("snooze retained")
		}
	})
	t.Run("Conflicting someday input", func(t *testing.T) {
		for _, field := range []string{"today", "snoozed_until", "waiting_on"} {
			t.Run(field, func(t *testing.T) {
				s, _ := newTestStore(t)
				mustRoster(t, s)
				in := NewIssue{Title: "x", Status: StatusSomeday}
				patch := IssuePatch{Status: ptr(StatusSomeday)}
				switch field {
				case "today":
					in.Today = true
					patch.Today = ptr(true)
				case "snoozed_until":
					in.SnoozedUntil = "2026-11-01"
					patch.SnoozedUntil = &in.SnoozedUntil
				case "waiting_on":
					in.WaitingOn = []int64{qa}
					patch.WaitingOn = &in.WaitingOn
				}
				_, err := s.AddIssue(ctx, in)
				if !errors.Is(err, errs.Invalid) || errs.FieldOf(err) != field {
					t.Fatalf("add: %v", err)
				}
				is := mustAdd(t, s, NewIssue{Title: "unchanged"})
				before := count(t, s, "SELECT COUNT(*) FROM changesets")
				_, err = s.UpdateIssue(ctx, is.ID, patch)
				if !errors.Is(err, errs.Invalid) || errs.FieldOf(err) != field {
					t.Fatalf("patch: %v", err)
				}
				got, err := s.GetIssue(ctx, is.ID)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got.Issue, is) || count(t, s, "SELECT COUNT(*) FROM changesets") != before {
					t.Fatal("rejected write changed data")
				}
			})
		}
	})
	t.Run("Reconsider closed work", func(t *testing.T) {
		for _, status := range []Status{StatusDone, StatusDropped} {
			s, _ := newTestStore(t)
			is := mustAdd(t, s, NewIssue{Title: "x", Status: status})
			got := mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusSomeday)})
			if !got.ClosedAt.IsZero() || got.TodaySince != "" {
				t.Fatal("still closed or picked")
			}
		}
	})
	t.Run("Start and end a possibility", func(t *testing.T) {
		s, c := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "x", Status: StatusSomeday})
		got := mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusDoing)})
		if got.TodaySince == "" {
			t.Fatal("not picked")
		}
		c.advance(time.Hour)
		mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusSomeday)})
		c.advance(time.Hour)
		d, err := s.GetIssue(ctx, is.ID)
		if err != nil {
			t.Fatal(err)
		}
		if d.DoingTime != time.Hour || !d.DoingSince.IsZero() || d.TodaySince != "" {
			t.Fatalf("stretch: %+v", d)
		}
		got = mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusOpen), Today: ptr(true)})
		if got.TodaySince == "" {
			t.Fatal("explicit promotion and pick lost")
		}
	})
}

func TestSomedayReads(t *testing.T) {
	t.Parallel()
	s, _ := newTestStore(t)
	ctx := context.Background()
	parent := mustAdd(t, s, NewIssue{Title: "parent"})
	is := mustAdd(t, s, NewIssue{Title: "maybe", Status: StatusSomeday, ParentID: parent.ID})
	for _, tt := range []struct {
		name string
		view query.View
		want int
	}{
		{"default", query.View{}, 1},
		{"Someday requires an explicit status selection", query.View{Filters: []query.Filter{query.Is("status", StatusSomeday)}}, 1},
		{"all", query.View{Filters: []query.Filter{query.IsAny("status", Statuses())}}, 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p, err := s.ListIssues(ctx, tt.view)
			if err != nil || p.Total != tt.want {
				t.Fatalf("page=%+v err=%v", p, err)
			}
			if tt.name == "default" && p.Items[0].ID != parent.ID {
				t.Fatal("someday leaked")
			}
			if tt.name == "Someday requires an explicit status selection" && p.Items[0].ID != is.ID {
				t.Fatal("wrong status")
			}
		})
	}
	d, err := s.GetIssue(ctx, parent.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.SubIssues) != 1 || d.SubIssues[0].ID != is.ID || d.SubIssueCount != 1 || d.SubIssueClosedCount != 0 {
		t.Fatalf("children: %+v", d)
	}
	mustDelete(t, s, is.ID)
	p, err := s.ListIssues(ctx, query.View{Filters: []query.Filter{query.Is("deleted", true)}})
	if err != nil || len(p.Items) != 1 || p.Items[0].ID != is.ID {
		t.Fatalf("deleted: %+v %v", p, err)
	}
}
