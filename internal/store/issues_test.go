package store

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"todos/internal/errs"
)

func TestAddIssue(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		in        NewIssue
		wantErr   error
		wantField string
		check     func(t *testing.T, is Issue)
	}{
		{
			name: "minimal issue",
			in:   NewIssue{Title: "Reply on ABC-123"},
			check: func(t *testing.T, is Issue) {
				if is.Status != StatusOpen || is.Priority != PriorityNone || is.Notes != "" || is.DueOn != "" {
					t.Errorf("defaults wrong: %+v", is)
				}
				if !is.CreatedAt.Equal(is.UpdatedAt) || is.CreatedAt.IsZero() {
					t.Errorf("created %v, updated %v", is.CreatedAt, is.UpdatedAt)
				}
				if !is.ClosedAt.IsZero() {
					t.Errorf("open issue has closed time %v", is.ClosedAt)
				}
			},
		},
		{
			name: "trims whitespace",
			in:   NewIssue{Title: "  Rebase the stacked PR  "},
			check: func(t *testing.T, is Issue) {
				if is.Title != "Rebase the stacked PR" {
					t.Errorf("title = %q", is.Title)
				}
			},
		},
		{
			name: "source recorded",
			in:   NewIssue{Title: "x", Source: "acme/repo"},
			check: func(t *testing.T, is Issue) {
				if is.Source != "acme/repo" {
					t.Errorf("source = %q", is.Source)
				}
			},
		},
		{
			name: "added as done is closed",
			in:   NewIssue{Title: "x", Status: StatusDone},
			check: func(t *testing.T, is Issue) {
				if is.ClosedAt.IsZero() {
					t.Error("done issue has no closed time")
				}
			},
		},
		{name: "error on empty title", in: NewIssue{Title: ""}, wantErr: errs.Invalid},
		{name: "error on whitespace title", in: NewIssue{Title: "   "}, wantErr: errs.Invalid},
		{name: "error on multi-line title", in: NewIssue{Title: "one\ntwo"}, wantErr: errs.Invalid},
		{name: "error on unknown status", in: NewIssue{Title: "x", Status: "blocked"}, wantErr: errs.Invalid},
		{name: "error on missing parent", in: NewIssue{Title: "x", ParentID: 999}, wantErr: errs.IssueNotFound, wantField: "parent_id"},
		{name: "error on missing project", in: NewIssue{Title: "x", ProjectID: ptr(int64(999))}, wantErr: errs.ProjectNotFound, wantField: "project_id"},
		{name: "error on snoozed and done", in: NewIssue{Title: "x", Status: StatusDone, SnoozedUntil: "2026-10-21"}, wantErr: errs.Invalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			is, err := s.AddIssue(context.Background(), tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("AddIssue() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantField != "" && errs.FieldOf(err) != tt.wantField {
				t.Errorf("field = %q, want %q", errs.FieldOf(err), tt.wantField)
			}
			if tt.wantErr != nil {
				got, _ := list(context.Background(), s, everyLive...)
				if len(got) != 0 {
					t.Errorf("rejected add stored %d issues", len(got))
				}
				return
			}
			tt.check(t, is)
		})
	}
}

func TestStatusRules(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		start     NewIssue
		patch     IssuePatch
		wantErr   error
		wantField string
		check     func(t *testing.T, before, after Issue)
	}{
		{name: "error on unknown status", start: NewIssue{Title: "x"}, patch: IssuePatch{Status: ptr(Status("blocked"))}, wantErr: errs.Invalid, wantField: "status"},
		{name: "Waiting without a name", start: NewIssue{Title: "x"}, patch: IssuePatch{Status: ptr(StatusWaiting)}, wantErr: errs.Invalid, wantField: "waiting_on"},
		{name: "Waiting without a name, on an empty set", start: NewIssue{Title: "x"}, patch: IssuePatch{Status: ptr(StatusWaiting), WaitingOn: &[]int64{}}, wantErr: errs.Invalid, wantField: "waiting_on"},
		{name: "Waiting without a name, by clearing it", start: NewIssue{Title: "x", Status: StatusWaiting, WaitingOn: []int64{qa}}, patch: IssuePatch{WaitingOn: &[]int64{}}, wantErr: errs.Invalid, wantField: "waiting_on"},
		{name: "People to wait on for an open issue", start: NewIssue{Title: "x"}, patch: IssuePatch{WaitingOn: &[]int64{qa}}, wantErr: errs.Invalid, wantField: "waiting_on"},
		{
			name:  "Waiting with a name",
			start: NewIssue{Title: "x"},
			patch: IssuePatch{Status: ptr(StatusWaiting), WaitingOn: &[]int64{qa, sam}},
			check: func(t *testing.T, _, after Issue) {
				if after.Status != StatusWaiting || !sameIDs(after.WaitingOn, qa, sam) {
					t.Errorf("got %s on %v", after.Status, refIDs(after.WaitingOn))
				}
			},
		},
		{
			name:  "No longer waiting",
			start: NewIssue{Title: "x", Status: StatusWaiting, WaitingOn: []int64{qa}},
			patch: IssuePatch{Status: ptr(StatusOpen)},
			check: func(t *testing.T, _, after Issue) {
				if len(after.WaitingOn) != 0 {
					t.Errorf("still waiting on %v", refIDs(after.WaitingOn))
				}
			},
		},
		{
			name:  "Waiting on someone else",
			start: NewIssue{Title: "x", Status: StatusWaiting, WaitingOn: []int64{qa, sam}},
			patch: IssuePatch{WaitingOn: &[]int64{sam}},
			check: func(t *testing.T, _, after Issue) {
				if after.Status != StatusWaiting || !sameIDs(after.WaitingOn, sam) {
					t.Errorf("got %s on %v", after.Status, refIDs(after.WaitingOn))
				}
			},
		},
		{
			name:  "done sets closed time",
			start: NewIssue{Title: "x"},
			patch: IssuePatch{Status: ptr(StatusDone)},
			check: func(t *testing.T, _, after Issue) {
				if !after.ClosedAt.Equal(after.UpdatedAt) {
					t.Errorf("closed at %v, want the time of the change %v", after.ClosedAt, after.UpdatedAt)
				}
			},
		},
		{
			name:  "reopened clears closed time",
			start: NewIssue{Title: "x", Status: StatusDone},
			patch: IssuePatch{Status: ptr(StatusOpen)},
			check: func(t *testing.T, _, after Issue) {
				if !after.ClosedAt.IsZero() {
					t.Errorf("reopened issue closed at %v", after.ClosedAt)
				}
			},
		},
		{
			name:  "done to dropped keeps closed time",
			start: NewIssue{Title: "x", Status: StatusDone},
			patch: IssuePatch{Status: ptr(StatusDropped)},
			check: func(t *testing.T, before, after Issue) {
				if !after.ClosedAt.Equal(before.ClosedAt) {
					t.Errorf("closed at moved from %v to %v", before.ClosedAt, after.ClosedAt)
				}
			},
		},
		{
			name:  "closing a snoozed issue clears the snooze",
			start: NewIssue{Title: "x", SnoozedUntil: "2026-10-21"},
			patch: IssuePatch{Status: ptr(StatusDone)},
			check: func(t *testing.T, _, after Issue) {
				if after.SnoozedUntil != "" {
					t.Errorf("still snoozed until %s", after.SnoozedUntil)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, c := newTestStore(t)
			mustRoster(t, s)
			before := mustAdd(t, s, tt.start)
			c.advance(time.Hour)
			after, err := s.UpdateIssue(context.Background(), before.ID, tt.patch)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdateIssue() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if f := errs.FieldOf(err); f != tt.wantField {
					t.Errorf("field = %q, want %q", f, tt.wantField)
				}
				got, _ := s.GetIssue(context.Background(), before.ID)
				if got.Status != before.Status || !slices.Equal(refIDs(got.WaitingOn), refIDs(before.WaitingOn)) || !got.UpdatedAt.Equal(before.UpdatedAt) {
					t.Errorf("rejected update changed the issue: %+v", got.Issue)
				}
				return
			}
			tt.check(t, before, after)
		})
	}
}

func TestPriorityPeopleAndDates(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		start     NewIssue
		deleted   int64 // a person deleted after the issue is added
		patch     IssuePatch
		wantErr   error
		wantField string
		check     func(t *testing.T, is Issue)
	}{
		{name: "setting priority", start: NewIssue{Title: "x"}, patch: IssuePatch{Priority: ptr(PriorityHigh)}, check: func(t *testing.T, is Issue) {
			if is.Priority != PriorityHigh {
				t.Errorf("priority = %s", is.Priority)
			}
		}},
		{name: "setting low priority", start: NewIssue{Title: "x"}, patch: IssuePatch{Priority: ptr(PriorityLow)}, check: func(t *testing.T, is Issue) {
			if is.Priority != PriorityLow {
				t.Errorf("priority = %s", is.Priority)
			}
		}},
		{name: "clearing priority", start: NewIssue{Title: "x", Priority: PriorityUrgent}, patch: IssuePatch{Priority: ptr(PriorityNone)}, check: func(t *testing.T, is Issue) {
			if is.Priority != PriorityNone {
				t.Errorf("priority = %s", is.Priority)
			}
		}},
		{name: "error on unknown priority", start: NewIssue{Title: "x"}, patch: IssuePatch{Priority: ptr(Priority("critical"))}, wantErr: errs.Invalid, wantField: "priority"},
		{name: "Owed to a person", start: NewIssue{Title: "x", OwedTo: []int64{sam}}, check: func(t *testing.T, is Issue) {
			if !sameIDs(is.OwedTo, sam) || is.OwedTo[0].Name != "Sam Lee" {
				t.Errorf("owed to %+v", is.OwedTo)
			}
		}},
		{name: "Owed and waiting", start: NewIssue{Title: "x", OwedTo: []int64{sam}}, patch: IssuePatch{Status: ptr(StatusWaiting), WaitingOn: &[]int64{qa}}, check: func(t *testing.T, is Issue) {
			if !sameIDs(is.OwedTo, sam) || !sameIDs(is.WaitingOn, qa) {
				t.Errorf("owed to %v, waiting on %v", refIDs(is.OwedTo), refIDs(is.WaitingOn))
			}
		}},
		{name: "Owed to and waiting on the same person", start: NewIssue{Title: "x", OwedTo: []int64{sam}}, patch: IssuePatch{Status: ptr(StatusWaiting), WaitingOn: &[]int64{sam}}, check: func(t *testing.T, is Issue) {
			if !sameIDs(is.OwedTo, sam) || !sameIDs(is.WaitingOn, sam) {
				t.Errorf("owed to %v, waiting on %v", refIDs(is.OwedTo), refIDs(is.WaitingOn))
			}
		}},
		{name: "owed to kept on close", start: NewIssue{Title: "x", OwedTo: []int64{sam}}, patch: IssuePatch{Status: ptr(StatusDone)}, check: func(t *testing.T, is Issue) {
			if !sameIDs(is.OwedTo, sam) {
				t.Errorf("owed to %v", refIDs(is.OwedTo))
			}
		}},
		{name: "Owed to no one", start: NewIssue{Title: "x", OwedTo: []int64{sam, alex}}, patch: IssuePatch{OwedTo: &[]int64{}}, check: func(t *testing.T, is Issue) {
			if len(is.OwedTo) != 0 {
				t.Errorf("owed to %v", refIDs(is.OwedTo))
			}
		}},
		{name: "Waiting on two people", start: NewIssue{Title: "x", Status: StatusWaiting, WaitingOn: []int64{sam, bea}}, check: func(t *testing.T, is Issue) {
			if !sameIDs(is.WaitingOn, bea, sam) || is.WaitingOn[0].Name != "bea" || is.WaitingOn[1].Name != "Sam Lee" {
				t.Errorf("waiting on %+v, want bea and then Sam Lee", is.WaitingOn)
			}
		}},
		{name: "Waiting without a status", start: NewIssue{Title: "x", WaitingOn: []int64{sam}}, check: func(t *testing.T, is Issue) {
			if is.Status != StatusWaiting || !sameIDs(is.WaitingOn, sam) {
				t.Errorf("got %s on %v, want waiting on Sam Lee", is.Status, refIDs(is.WaitingOn))
			}
		}},
		{name: "error on adding open with people to wait on", start: NewIssue{Title: "x", Status: StatusOpen, WaitingOn: []int64{sam}}, wantErr: errs.Invalid, wantField: "waiting_on"},
		{name: "Unknown person", start: NewIssue{Title: "x", OwedTo: []int64{99}}, wantErr: errs.PersonNotFound, wantField: "owed_to"},
		{name: "Deleted person put on an issue", start: NewIssue{Title: "x"}, deleted: sam, patch: IssuePatch{Status: ptr(StatusWaiting), WaitingOn: &[]int64{sam}}, wantErr: errs.PersonDeleted, wantField: "waiting_on"},
		{name: "Deleted person kept", start: NewIssue{Title: "x", OwedTo: []int64{sam}}, deleted: sam, patch: IssuePatch{OwedTo: &[]int64{sam, alex}}, check: func(t *testing.T, is Issue) {
			if !sameIDs(is.OwedTo, alex, sam) {
				t.Errorf("owed to %v, want Alex Kim and Sam Lee", refIDs(is.OwedTo))
			}
		}},
		{name: "Person given twice", start: NewIssue{Title: "x", OwedTo: []int64{sam, sam}}, check: func(t *testing.T, is Issue) {
			if !sameIDs(is.OwedTo, sam) {
				t.Errorf("owed to %v", refIDs(is.OwedTo))
			}
		}},
		{name: "setting a due date", start: NewIssue{Title: "x"}, patch: IssuePatch{DueOn: ptr("2026-10-20")}, check: func(t *testing.T, is Issue) {
			if is.DueOn != "2026-10-20" {
				t.Errorf("due %q", is.DueOn)
			}
		}},
		{name: "removing a due date", start: NewIssue{Title: "x", DueOn: "2026-10-20"}, patch: IssuePatch{DueOn: ptr("")}, check: func(t *testing.T, is Issue) {
			if is.DueOn != "" {
				t.Errorf("due %q", is.DueOn)
			}
		}},
		{name: "error on impossible due date", start: NewIssue{Title: "x"}, patch: IssuePatch{DueOn: ptr("2026-02-30")}, wantErr: errs.Invalid, wantField: "due_on"},
		{name: "error on due date with time", start: NewIssue{Title: "x"}, patch: IssuePatch{DueOn: ptr("2026-10-20T10:00")}, wantErr: errs.Invalid, wantField: "due_on"},
		{name: "error on invalid snooze date", start: NewIssue{Title: "x"}, patch: IssuePatch{SnoozedUntil: ptr("next week")}, wantErr: errs.Invalid, wantField: "snoozed_until"},
		{name: "snoozing an open issue", start: NewIssue{Title: "x"}, patch: IssuePatch{SnoozedUntil: ptr("2026-10-21")}, check: func(t *testing.T, is Issue) {
			if is.SnoozedUntil != "2026-10-21" {
				t.Errorf("snoozed until %q", is.SnoozedUntil)
			}
		}},
		{name: "error on snoozing a closed issue", start: NewIssue{Title: "x", Status: StatusDone}, patch: IssuePatch{SnoozedUntil: ptr("2026-10-21")}, wantErr: errs.Invalid, wantField: "snoozed_until"},
		{name: "error on closing and snoozing together", start: NewIssue{Title: "x"}, patch: IssuePatch{Status: ptr(StatusDone), SnoozedUntil: ptr("2026-10-21")}, wantErr: errs.Invalid, wantField: "snoozed_until"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			s, _ := newTestStore(t)
			mustRoster(t, s)
			got, err := s.AddIssue(ctx, tt.start)
			before := got
			if err == nil && tt.deleted != 0 {
				if err := s.DeletePerson(ctx, tt.deleted); err != nil {
					t.Fatal(err)
				}
			}
			if err == nil && !reflect.DeepEqual(tt.patch, IssuePatch{}) {
				got, err = s.UpdateIssue(ctx, got.ID, tt.patch)
			}
			if !errors.Is(err, tt.wantErr) || errs.FieldOf(err) != tt.wantField {
				t.Fatalf("error = %v (field %q), want %v naming %q", err, errs.FieldOf(err), tt.wantErr, tt.wantField)
			}
			if tt.wantErr == nil {
				tt.check(t, got)
				return
			}
			// A refused add stores nothing; a refused update leaves the issue as it was.
			stored, err := list(ctx, s, everyLive...)
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case before.ID == 0 && len(stored) != 0:
				t.Errorf("refused add stored %d issues", len(stored))
			case before.ID != 0 && (len(stored) != 1 || stored[0].Status != before.Status || !stored[0].UpdatedAt.Equal(before.UpdatedAt) ||
				!slices.Equal(refIDs(stored[0].WaitingOn), refIDs(before.WaitingOn)) || !slices.Equal(refIDs(stored[0].OwedTo), refIDs(before.OwedTo))):
				t.Errorf("refused update changed the issue: %+v", stored)
			}
		})
	}
}

// TestPickingForToday covers the writes that pick an issue for today. The
// test clock reads 2026-10-14.
func TestPickingForToday(t *testing.T) {
	t.Parallel()
	on, off := ptr(true), ptr(false)
	tests := []struct {
		name      string
		start     NewIssue
		days      int // the clock moves this far before the patches
		patches   []IssuePatch
		wantErr   error
		wantField string
		check     func(t *testing.T, is Issue)
	}{
		{name: "Picking an issue", start: NewIssue{Title: "x"}, patches: []IssuePatch{{Today: on}}, check: func(t *testing.T, is Issue) {
			if is.TodaySince != "2026-10-14" {
				t.Errorf("picked on %q, want 2026-10-14", is.TodaySince)
			}
		}},
		{name: "Picked again", start: NewIssue{Title: "x", Today: true}, days: 3, patches: []IssuePatch{{Today: on}}, check: func(t *testing.T, is Issue) {
			if is.TodaySince != "2026-10-14" {
				t.Errorf("picked on %q, want the first day kept", is.TodaySince)
			}
		}},
		{name: "Unpicking", start: NewIssue{Title: "x", Today: true}, patches: []IssuePatch{{Today: off}}, check: func(t *testing.T, is Issue) {
			if is.TodaySince != "" {
				t.Errorf("still picked on %q", is.TodaySince)
			}
		}},
		{name: "Picking a closed issue", start: NewIssue{Title: "x", Status: StatusDone}, patches: []IssuePatch{{Today: on}},
			wantErr: errs.Invalid, wantField: "today"},
		{name: "Picking a snoozed issue", start: NewIssue{Title: "x", SnoozedUntil: "2026-10-21"}, patches: []IssuePatch{{Today: on}}, check: func(t *testing.T, is Issue) {
			if is.TodaySince == "" || is.SnoozedUntil != "" {
				t.Errorf("picked on %q, snoozed until %q; want picked and not snoozed", is.TodaySince, is.SnoozedUntil)
			}
		}},
		{name: "Snoozing a picked issue", start: NewIssue{Title: "x", Today: true}, patches: []IssuePatch{{SnoozedUntil: ptr("2026-10-21")}}, check: func(t *testing.T, is Issue) {
			if is.SnoozedUntil != "2026-10-21" || is.TodaySince != "" {
				t.Errorf("snoozed until %q, picked on %q; want snoozed and not picked", is.SnoozedUntil, is.TodaySince)
			}
		}},
		{name: "Picking and snoozing at once", start: NewIssue{Title: "x"}, patches: []IssuePatch{{Today: on, SnoozedUntil: ptr("2026-10-21")}},
			wantErr: errs.Invalid, wantField: "today"},
		{name: "adding picked and snoozed", start: NewIssue{Title: "x", Today: true, SnoozedUntil: "2026-10-21"},
			wantErr: errs.Invalid, wantField: "today"},
		{name: "Closing a picked issue", start: NewIssue{Title: "x", Today: true},
			patches: []IssuePatch{{Status: ptr(StatusDone)}, {Status: ptr(StatusOpen)}}, check: func(t *testing.T, is Issue) {
				if is.TodaySince != "" {
					t.Errorf("reopened issue picked on %q, want the pick cleared by closing", is.TodaySince)
				}
			}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			s, c := newTestStore(t)
			got, err := s.AddIssue(ctx, tt.start)
			before := got
			c.advance(time.Duration(tt.days) * 24 * time.Hour)
			for _, p := range tt.patches {
				if err != nil {
					break
				}
				got, err = s.UpdateIssue(ctx, got.ID, p)
			}
			if !errors.Is(err, tt.wantErr) || errs.FieldOf(err) != tt.wantField {
				t.Fatalf("error = %v (field %q), want %v naming %q", err, errs.FieldOf(err), tt.wantErr, tt.wantField)
			}
			if tt.wantErr == nil {
				tt.check(t, got)
				return
			}
			stored, err := list(ctx, s, everyLive...)
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case before.ID == 0 && len(stored) != 0:
				t.Errorf("refused add stored %d issues", len(stored))
			case before.ID != 0 && (len(stored) != 1 || !stored[0].UpdatedAt.Equal(before.UpdatedAt) || stored[0].TodaySince != before.TodaySince ||
				stored[0].SnoozedUntil != before.SnoozedUntil):
				t.Errorf("refused update changed the issue: %+v", stored)
			}
		})
	}
}

func TestDoing(t *testing.T) {
	t.Parallel()
	doing, off := ptr(StatusDoing), ptr(false)
	tests := []struct {
		name      string
		start     NewIssue
		days      int // the clock moves this far before the patches
		patches   []IssuePatch
		wantErr   error
		wantField string
		check     func(t *testing.T, is Issue)
	}{
		{name: "Starting picks it", start: NewIssue{Title: "x"}, days: 9, patches: []IssuePatch{{Status: doing}}, check: func(t *testing.T, is Issue) {
			if is.Status != StatusDoing || is.TodaySince != "2026-10-23" {
				t.Errorf("status %s, picked on %q; want doing, picked on 2026-10-23", is.Status, is.TodaySince)
			}
		}},
		{name: "Starting keeps the first pick", start: NewIssue{Title: "x", Today: true}, days: 2, patches: []IssuePatch{{Status: doing}}, check: func(t *testing.T, is Issue) {
			if is.TodaySince != "2026-10-14" {
				t.Errorf("picked on %q, want the first day kept", is.TodaySince)
			}
		}},
		{name: "Starting a snoozed issue", start: NewIssue{Title: "x", SnoozedUntil: "2026-10-21"}, patches: []IssuePatch{{Status: doing}}, check: func(t *testing.T, is Issue) {
			if is.TodaySince == "" || is.SnoozedUntil != "" {
				t.Errorf("picked on %q, snoozed until %q; want picked and not snoozed", is.TodaySince, is.SnoozedUntil)
			}
		}},
		{name: "Added as doing", start: NewIssue{Title: "x", Status: StatusDoing}, check: func(t *testing.T, is Issue) {
			if is.TodaySince != "2026-10-14" {
				t.Errorf("picked on %q, want 2026-10-14", is.TodaySince)
			}
		}},
		{name: "Unpicking a doing issue", start: NewIssue{Title: "x", Status: StatusDoing}, patches: []IssuePatch{{Today: off}},
			wantErr: errs.Invalid, wantField: "today"},
		{name: "Snoozing a doing issue", start: NewIssue{Title: "x", Status: StatusDoing}, patches: []IssuePatch{{SnoozedUntil: ptr("2026-10-21")}},
			wantErr: errs.Invalid, wantField: "snoozed_until"},
		{name: "adding doing and snoozed", start: NewIssue{Title: "x", Status: StatusDoing, SnoozedUntil: "2026-10-21"},
			wantErr: errs.Invalid, wantField: "snoozed_until"},
		{name: "unpicking as it is set to open", start: NewIssue{Title: "x", Status: StatusDoing}, patches: []IssuePatch{{Status: ptr(StatusOpen), Today: off}}, check: func(t *testing.T, is Issue) {
			if is.Status != StatusOpen || is.TodaySince != "" {
				t.Errorf("status %s, picked on %q; want open and not picked", is.Status, is.TodaySince)
			}
		}},
		{name: "Pausing", start: NewIssue{Title: "x", Status: StatusDoing}, days: 1, patches: []IssuePatch{{Status: ptr(StatusOpen)}}, check: func(t *testing.T, is Issue) {
			if is.Status != StatusOpen || is.TodaySince != "2026-10-14" {
				t.Errorf("status %s, picked on %q; want open, still picked on 2026-10-14", is.Status, is.TodaySince)
			}
		}},
		{name: "finishing clears the pick", start: NewIssue{Title: "x", Status: StatusDoing}, patches: []IssuePatch{{Status: ptr(StatusDone)}}, check: func(t *testing.T, is Issue) {
			if is.TodaySince != "" {
				t.Errorf("done issue picked on %q", is.TodaySince)
			}
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			s, c := newTestStore(t)
			got, err := s.AddIssue(ctx, tt.start)
			before := got
			c.advance(time.Duration(tt.days) * 24 * time.Hour)
			for _, p := range tt.patches {
				if err != nil {
					break
				}
				got, err = s.UpdateIssue(ctx, got.ID, p)
			}
			if !errors.Is(err, tt.wantErr) || errs.FieldOf(err) != tt.wantField {
				t.Fatalf("error = %v (field %q), want %v naming %q", err, errs.FieldOf(err), tt.wantErr, tt.wantField)
			}
			if tt.wantErr == nil {
				tt.check(t, got)
				return
			}
			stored, err := list(ctx, s, everyLive...)
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case before.ID == 0 && len(stored) != 0:
				t.Errorf("refused add stored %d issues", len(stored))
			case before.ID != 0 && (len(stored) != 1 || !stored[0].UpdatedAt.Equal(before.UpdatedAt) || stored[0].Status != StatusDoing ||
				stored[0].TodaySince != before.TodaySince || stored[0].SnoozedUntil != before.SnoozedUntil):
				t.Errorf("refused update changed the issue: %+v", stored)
			}
		})
	}
}

func TestTimeDoing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	at := func(c *clock, hour, minute int) { c.t = time.Date(2026, 10, 14, hour, minute, 0, 0, time.UTC) }
	read := func(t *testing.T, s *Store, id int64) IssueDetail {
		t.Helper()
		d, err := s.GetIssue(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}

	t.Run("Time over several stretches", func(t *testing.T) {
		s, c := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "x"})
		for _, step := range []struct {
			hour, minute int
			status       Status
		}{{9, 0, StatusDoing}, {10, 30, StatusOpen}, {14, 0, StatusDoing}, {14, 45, StatusDone}} {
			at(c, step.hour, step.minute)
			mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(step.status)})
		}
		at(c, 18, 0)
		if d := read(t, s, is.ID); !d.DoingSince.IsZero() || d.DoingTime != 2*time.Hour+15*time.Minute {
			t.Errorf("doing since %v, %v in all; want no current stretch and 2h15m", d.DoingSince, d.DoingTime)
		}
	})

	t.Run("Doing now", func(t *testing.T) {
		s, c := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "x"})
		at(c, 8, 0)
		mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusDoing)})
		at(c, 8, 30)
		mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusOpen)})
		at(c, 9, 0)
		mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusDoing)})
		at(c, 10, 0)
		if d := read(t, s, is.ID); !d.DoingSince.Equal(time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC)) || d.DoingTime != 90*time.Minute {
			t.Errorf("doing since %v, %v in all; want since 09:00 and 1h30m", d.DoingSince, d.DoingTime)
		}
	})

	t.Run("Added as doing", func(t *testing.T) {
		s, c := newTestStore(t)
		at(c, 9, 0)
		is := mustAdd(t, s, NewIssue{Title: "x", Status: StatusDoing})
		at(c, 9, 20)
		if d := read(t, s, is.ID); !d.DoingSince.Equal(time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC)) || d.DoingTime != 20*time.Minute {
			t.Errorf("doing since %v, %v in all; want since 09:00 and 20m", d.DoingSince, d.DoingTime)
		}
	})

	t.Run("Deleted while doing", func(t *testing.T) {
		s, c := newTestStore(t)
		at(c, 9, 0)
		is := mustAdd(t, s, NewIssue{Title: "x", Status: StatusDoing})
		at(c, 10, 0)
		if err := s.DeleteIssue(ctx, is.ID); err != nil {
			t.Fatal(err)
		}
		at(c, 12, 0)
		if d := read(t, s, is.ID); !d.DoingSince.IsZero() || d.DoingTime != time.Hour {
			t.Errorf("doing since %v, %v in all; want no current stretch and 1h", d.DoingSince, d.DoingTime)
		}
		if err := s.RestoreIssue(ctx, is.ID); err != nil {
			t.Fatal(err)
		}
		at(c, 12, 30)
		if d := read(t, s, is.ID); !d.DoingSince.Equal(time.Date(2026, 10, 14, 12, 0, 0, 0, time.UTC)) || d.DoingTime != 90*time.Minute {
			t.Errorf("restored: doing since %v, %v in all; want since 12:00 and 1h30m", d.DoingSince, d.DoingTime)
		}
	})

	t.Run("Clock rollback keeps earlier time", func(t *testing.T) {
		s, c := newTestStore(t)
		at(c, 9, 0)
		is := mustAdd(t, s, NewIssue{Title: "x", Status: StatusDoing})
		at(c, 9, 30)
		mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusOpen)})
		at(c, 10, 0)
		mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusDoing)})
		at(c, 9, 55)
		if d := read(t, s, is.ID); d.DoingTime != 30*time.Minute {
			t.Errorf("active after rollback: %v, want 30m", d.DoingTime)
		}
		mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusOpen)})
		at(c, 11, 0)
		if d := read(t, s, is.ID); d.DoingTime != 30*time.Minute {
			t.Errorf("finished after rollback: %v, want 30m", d.DoingTime)
		}
	})

	t.Run("Never doing", func(t *testing.T) {
		s, c := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "x"})
		c.advance(time.Hour)
		mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusDone)})
		if d := read(t, s, is.ID); !d.DoingSince.IsZero() || d.DoingTime != 0 {
			t.Errorf("doing since %v, %v in all; want neither", d.DoingSince, d.DoingTime)
		}
	})
}

func TestSubIssues(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("adding a sub-issue", func(t *testing.T) {
		s, _ := newTestStore(t)
		parent := mustAdd(t, s, NewIssue{Title: "Parent"})
		child := mustAdd(t, s, NewIssue{Title: "Child", ParentID: parent.ID})
		if child.ParentID != parent.ID {
			t.Errorf("parent = %d, want %d", child.ParentID, parent.ID)
		}
	})

	tests := []struct {
		name      string
		patch     func(a, b, c Issue) (int64, IssuePatch) // issue to change and the patch
		wantErr   error
		wantField string
		check     func(t *testing.T, s *Store, a, b, c Issue)
	}{
		{
			name:      "error on cycle",
			patch:     func(a, b, c Issue) (int64, IssuePatch) { return a.ID, IssuePatch{ParentID: ptr(c.ID)} },
			wantErr:   errs.IssueCycle,
			wantField: "parent_id",
		},
		{
			name:      "error on own parent",
			patch:     func(a, b, c Issue) (int64, IssuePatch) { return a.ID, IssuePatch{ParentID: ptr(a.ID)} },
			wantErr:   errs.Invalid,
			wantField: "parent_id",
		},
		{
			name:      "error on missing parent",
			patch:     func(a, b, c Issue) (int64, IssuePatch) { return a.ID, IssuePatch{ParentID: ptr(int64(999))} },
			wantErr:   errs.IssueNotFound,
			wantField: "parent_id",
		},
		{
			name:  "back to top level",
			patch: func(a, b, c Issue) (int64, IssuePatch) { return b.ID, IssuePatch{ParentID: ptr(int64(0))} },
			check: func(t *testing.T, s *Store, a, b, c Issue) {
				got, _ := s.GetIssue(ctx, b.ID)
				if got.ParentID != 0 {
					t.Errorf("parent = %d, want top level", got.ParentID)
				}
			},
		},
		{
			name:  "closing a parent leaves its sub-issues",
			patch: func(a, b, c Issue) (int64, IssuePatch) { return a.ID, IssuePatch{Status: ptr(StatusDone)} },
			check: func(t *testing.T, s *Store, a, b, c Issue) {
				got, _ := s.GetIssue(ctx, b.ID)
				if got.Status != StatusOpen {
					t.Errorf("sub-issue status = %s, want open", got.Status)
				}
			},
		},
		{
			name:  "finishing every sub-issue leaves the parent",
			patch: func(a, b, c Issue) (int64, IssuePatch) { return b.ID, IssuePatch{Status: ptr(StatusDone)} },
			check: func(t *testing.T, s *Store, a, b, c Issue) {
				if _, err := s.UpdateIssue(ctx, c.ID, IssuePatch{Status: ptr(StatusDone)}); err != nil {
					t.Fatal(err)
				}
				got, _ := s.GetIssue(ctx, a.ID)
				if got.Status != StatusOpen {
					t.Errorf("parent status = %s, want open", got.Status)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			// a has sub-issue b, which has sub-issue c.
			a := mustAdd(t, s, NewIssue{Title: "A"})
			b := mustAdd(t, s, NewIssue{Title: "B", ParentID: a.ID})
			c := mustAdd(t, s, NewIssue{Title: "C", ParentID: b.ID})
			id, p := tt.patch(a, b, c)
			_, err := s.UpdateIssue(ctx, id, p)
			if !errors.Is(err, tt.wantErr) || errs.FieldOf(err) != tt.wantField {
				t.Fatalf("UpdateIssue() error = %v (field %q), want %v naming %q", err, errs.FieldOf(err), tt.wantErr, tt.wantField)
			}
			if tt.wantErr != nil {
				got, _ := s.GetIssue(ctx, id)
				before := map[int64]int64{a.ID: 0, b.ID: a.ID, c.ID: b.ID}[id]
				if got.ParentID != before {
					t.Errorf("rejected change moved the parent to %d", got.ParentID)
				}
				return
			}
			tt.check(t, s, a, b, c)
		})
	}
}

func TestUpdateIssue(t *testing.T) {
	t.Parallel()

	t.Run("partial update", func(t *testing.T) {
		s, c := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "Keep", Status: StatusOpen, DueOn: "2026-10-20"})
		c.advance(time.Minute)
		got := mustUpdate(t, s, is.ID, IssuePatch{Notes: ptr("new notes")})
		if got.Notes != "new notes" || got.Title != "Keep" || got.Status != StatusOpen || got.DueOn != "2026-10-20" {
			t.Errorf("unexpected issue after notes update: %+v", got)
		}
		if !got.UpdatedAt.After(is.UpdatedAt) {
			t.Errorf("updated_at did not move forward: %v -> %v", is.UpdatedAt, got.UpdatedAt)
		}
	})
}

func TestUpdateFromTheVersionRead(t *testing.T) {
	t.Parallel()

	t.Run("changed since it was read", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "Reply on ABC-123"})
		if _, err := s.AddComment(context.Background(), is.ID, "Asked again"); err != nil {
			t.Fatal(err)
		}
		before := changesetCount(t, s)
		_, err := s.UpdateIssue(context.Background(), is.ID, IssuePatch{Status: ptr(StatusDone), IfRevision: &is.Revision})
		if !errors.Is(err, errs.IssueStale) || errs.FieldOf(err) != "if_revision" {
			t.Fatalf("UpdateIssue() error = %v, want issue_stale naming if_revision", err)
		}
		if got, _ := s.GetIssue(context.Background(), is.ID); got.Status != StatusOpen {
			t.Errorf("status = %s, want it unchanged", got.Status)
		}
		if after := changesetCount(t, s); after != before {
			t.Errorf("changesets = %d, want %d", after, before)
		}
		// A stale patch is refused even when it would change nothing.
		if _, err := s.UpdateIssue(context.Background(), is.ID, IssuePatch{IfRevision: &is.Revision}); !errors.Is(err, errs.IssueStale) {
			t.Errorf("empty UpdateIssue() error = %v, want issue_stale", err)
		}
	})

	t.Run("unchanged since it was read", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "Reply on ABC-123"})
		read := is.Revision
		got := mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusDone), IfRevision: &read})
		if got.Status != StatusDone || got.Revision <= read {
			t.Errorf("status = %s, want done", got.Status)
		}
	})
}
