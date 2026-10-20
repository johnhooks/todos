package store

import (
	"context"
	"errors"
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
		name    string
		start   NewIssue
		patch   IssuePatch
		wantErr error
		check   func(t *testing.T, before, after Issue)
	}{
		{name: "error on unknown status", start: NewIssue{Title: "x"}, patch: IssuePatch{Status: ptr(Status("blocked"))}, wantErr: errs.Invalid},
		{name: "error on waiting without a name", start: NewIssue{Title: "x"}, patch: IssuePatch{Status: ptr(StatusWaiting)}, wantErr: errs.Invalid},
		{name: "error on waiting on someone while open", start: NewIssue{Title: "x"}, patch: IssuePatch{WaitingOn: ptr("QA")}, wantErr: errs.Invalid},
		{name: "error on clearing the name while waiting", start: NewIssue{Title: "x", Status: StatusWaiting, WaitingOn: "QA"}, patch: IssuePatch{WaitingOn: ptr("")}, wantErr: errs.Invalid},
		{
			name:  "waiting with a name",
			start: NewIssue{Title: "x"},
			patch: IssuePatch{Status: ptr(StatusWaiting), WaitingOn: ptr("QA")},
			check: func(t *testing.T, _, after Issue) {
				if after.Status != StatusWaiting || after.WaitingOn != "QA" {
					t.Errorf("got %s on %q", after.Status, after.WaitingOn)
				}
			},
		},
		{
			name:  "no longer waiting clears the name",
			start: NewIssue{Title: "x", Status: StatusWaiting, WaitingOn: "QA"},
			patch: IssuePatch{Status: ptr(StatusOpen)},
			check: func(t *testing.T, _, after Issue) {
				if after.WaitingOn != "" {
					t.Errorf("still waiting on %q", after.WaitingOn)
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
			before := mustAdd(t, s, tt.start)
			c.advance(time.Hour)
			after, err := s.UpdateIssue(context.Background(), before.ID, tt.patch)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdateIssue() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				got, _ := s.GetIssue(context.Background(), before.ID)
				if got.Status != before.Status || got.WaitingOn != before.WaitingOn || !got.UpdatedAt.Equal(before.UpdatedAt) {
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
		name    string
		start   NewIssue
		patch   IssuePatch
		wantErr error
		check   func(t *testing.T, is Issue)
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
		{name: "error on unknown priority", start: NewIssue{Title: "x"}, patch: IssuePatch{Priority: ptr(Priority("critical"))}, wantErr: errs.Invalid},
		{name: "owed to a person", start: NewIssue{Title: "x"}, patch: IssuePatch{OwedTo: ptr(" Sam ")}, check: func(t *testing.T, is Issue) {
			if is.OwedTo != "Sam" {
				t.Errorf("owed to %q", is.OwedTo)
			}
		}},
		{name: "owed and waiting", start: NewIssue{Title: "x", OwedTo: "Sam"}, patch: IssuePatch{Status: ptr(StatusWaiting), WaitingOn: ptr("QA")}, check: func(t *testing.T, is Issue) {
			if is.OwedTo != "Sam" || is.WaitingOn != "QA" {
				t.Errorf("owed to %q, waiting on %q", is.OwedTo, is.WaitingOn)
			}
		}},
		{name: "owed to kept on close", start: NewIssue{Title: "x", OwedTo: "Sam"}, patch: IssuePatch{Status: ptr(StatusDone)}, check: func(t *testing.T, is Issue) {
			if is.OwedTo != "Sam" {
				t.Errorf("owed to %q", is.OwedTo)
			}
		}},
		{name: "clearing owed to", start: NewIssue{Title: "x", OwedTo: "Sam"}, patch: IssuePatch{OwedTo: ptr("")}, check: func(t *testing.T, is Issue) {
			if is.OwedTo != "" {
				t.Errorf("owed to %q", is.OwedTo)
			}
		}},
		{name: "error on multi-line owed to", start: NewIssue{Title: "x"}, patch: IssuePatch{OwedTo: ptr("a\nb")}, wantErr: errs.Invalid},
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
		{name: "error on impossible due date", start: NewIssue{Title: "x"}, patch: IssuePatch{DueOn: ptr("2026-02-30")}, wantErr: errs.Invalid},
		{name: "error on due date with time", start: NewIssue{Title: "x"}, patch: IssuePatch{DueOn: ptr("2026-10-20T10:00")}, wantErr: errs.Invalid},
		{name: "error on invalid snooze date", start: NewIssue{Title: "x"}, patch: IssuePatch{SnoozedUntil: ptr("next week")}, wantErr: errs.Invalid},
		{name: "snoozing an open issue", start: NewIssue{Title: "x"}, patch: IssuePatch{SnoozedUntil: ptr("2026-10-21")}, check: func(t *testing.T, is Issue) {
			if is.SnoozedUntil != "2026-10-21" {
				t.Errorf("snoozed until %q", is.SnoozedUntil)
			}
		}},
		{name: "error on snoozing a closed issue", start: NewIssue{Title: "x", Status: StatusDone}, patch: IssuePatch{SnoozedUntil: ptr("2026-10-21")}, wantErr: errs.Invalid},
		{name: "error on closing and snoozing together", start: NewIssue{Title: "x"}, patch: IssuePatch{Status: ptr(StatusDone), SnoozedUntil: ptr("2026-10-21")}, wantErr: errs.Invalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			is := mustAdd(t, s, tt.start)
			got, err := s.UpdateIssue(context.Background(), is.ID, tt.patch)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdateIssue() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr == nil {
				tt.check(t, got)
			}
		})
	}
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
		s, c := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "Reply on ABC-123"})
		c.advance(time.Minute)
		if _, err := s.AddComment(context.Background(), is.ID, "Asked again"); err != nil {
			t.Fatal(err)
		}
		before := changesetCount(t, s)
		_, err := s.UpdateIssue(context.Background(), is.ID, IssuePatch{Status: ptr(StatusDone), IfUpdatedAt: &is.UpdatedAt})
		if !errors.Is(err, errs.IssueStale) || errs.FieldOf(err) != "if_updated_at" {
			t.Fatalf("UpdateIssue() error = %v, want issue_stale naming if_updated_at", err)
		}
		if got, _ := s.GetIssue(context.Background(), is.ID); got.Status != StatusOpen {
			t.Errorf("status = %s, want it unchanged", got.Status)
		}
		if after := changesetCount(t, s); after != before {
			t.Errorf("changesets = %d, want %d", after, before)
		}
		// A stale patch is refused even when it would change nothing.
		if _, err := s.UpdateIssue(context.Background(), is.ID, IssuePatch{IfUpdatedAt: &is.UpdatedAt}); !errors.Is(err, errs.IssueStale) {
			t.Errorf("empty UpdateIssue() error = %v, want issue_stale", err)
		}
	})

	t.Run("unchanged since it was read", func(t *testing.T) {
		s, c := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "Reply on ABC-123"})
		c.advance(time.Minute)
		read := is.UpdatedAt.In(time.FixedZone("", -7*60*60))
		got := mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusDone), IfUpdatedAt: &read})
		if got.Status != StatusDone {
			t.Errorf("status = %s, want done", got.Status)
		}
	})
}
