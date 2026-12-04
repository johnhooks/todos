package store

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"todos/internal/errs"
)

// Owned data changed within one second. Each step exercises a distinct write
// path, with the clock fixed throughout. Other mutation tests own field rules.
func TestIssueRevisions(t *testing.T) {
	t.Parallel()
	s, _ := newTestStore(t)
	ctx := context.Background()
	person := mustPerson(t, s, NewPerson{Name: "Sam Lee"})
	a := mustAdd(t, s, NewIssue{Title: "a", Links: []string{"https://example.com/initial"}})
	b := mustAdd(t, s, NewIssue{Title: "b"})
	if a.Revision != 1 || person.Revision != 1 {
		t.Fatal("new records must start at revision 1 including owned data")
	}
	var comment Comment
	steps := []struct {
		name string
		run  func() error
		ids  []int64
	}{
		{"role", func() error {
			_, err := s.UpdateIssue(ctx, a.ID, IssuePatch{OwedTo: ptr([]int64{person.ID})})
			return err
		}, []int64{a.ID}},
		{"comment add", func() (err error) { comment, err = s.AddComment(ctx, a.ID, "note"); return }, []int64{a.ID}},
		{"comment delete", func() error { _, err := s.DeleteComment(ctx, comment.ID); return err }, []int64{a.ID}},
		{"comment restore", func() error { _, err := s.RestoreComment(ctx, comment.ID); return err }, []int64{a.ID}},
		{"Comment edit covered", func() error {
			_, err := s.EditComment(ctx, comment.ID, CommentPatch{Body: "edited"})
			return err
		}, []int64{a.ID}},
		{"label add", func() error { return s.AddLabel(ctx, a.ID, "review") }, []int64{a.ID}},
		{"label remove", func() error { return s.RemoveLabel(ctx, a.ID, "review") }, []int64{a.ID}},
		{"link add", func() error { _, err := s.AddLink(ctx, a.ID, "https://example.com/new"); return err }, []int64{a.ID}},
		{"link remove", func() error { _, err := s.RemoveLink(ctx, a.ID, "https://example.com/new"); return err }, []int64{a.ID}},
		{"relation add", func() error { return s.AddRelation(ctx, a.ID, RelationRelated, b.ID) }, []int64{a.ID, b.ID}},
		{"relation remove", func() error { return s.RemoveRelation(ctx, a.ID, b.ID) }, []int64{a.ID, b.ID}},
		{"Compound duplicate write", func() error { return s.AddRelation(ctx, a.ID, RelationDuplicateOf, b.ID) }, []int64{a.ID, b.ID}},
	}
	for _, step := range steps {
		t.Run(step.name, func(t *testing.T) {
			before := map[int64]IssueDetail{}
			for _, id := range step.ids {
				before[id] = mustGet(t, s, id)
			}
			if err := step.run(); err != nil {
				t.Fatal(err)
			}
			for _, id := range step.ids {
				got := mustGet(t, s, id)
				if got.Revision <= before[id].Revision || !got.UpdatedAt.Equal(before[id].UpdatedAt) {
					t.Fatalf("revision %d -> %d at fixed clock", before[id].Revision, got.Revision)
				}
			}
		})
	}
	if mustGet(t, s, a.ID).Status != StatusDropped {
		t.Fatal("duplicate was not dropped")
	}
	p, err := s.GetPerson(ctx, person.ID)
	if err != nil || p.Revision != person.Revision {
		t.Fatal("assignment changed person revision", err)
	}
}

func TestPersonRevisions(t *testing.T) {
	t.Parallel()
	s, _ := newTestStore(t)
	ctx := context.Background()
	p := mustPerson(t, s, NewPerson{Name: "Sam Lee", Emails: []string{"sam@example.com"}})
	if p.Revision != 1 {
		t.Fatal("initial identities advanced revision")
	}
	// Private notes and identities invalidate a read, including at a fixed clock.
	for _, patch := range []PersonPatch{{PrivateNotes: ptr("private")}, {GitHubLogins: ptr([]string{"samlee"})}, {Name: ptr("Samuel Lee")}} {
		got, err := s.UpdatePerson(ctx, p.ID, patch)
		if err != nil {
			t.Fatal(err)
		}
		if got.Revision <= p.Revision || !got.UpdatedAt.Equal(p.UpdatedAt) {
			t.Fatal("version did not advance at fixed clock")
		}
		if _, err := s.UpdatePerson(ctx, p.ID, PersonPatch{IfRevision: &p.Revision}); !errors.Is(err, errs.PersonStale) {
			t.Fatalf("old revision accepted: %v", err)
		}
		p = got
	}
	// Person restored after a read.
	if err := s.DeletePerson(ctx, p.ID); err != nil {
		t.Fatal(err)
	}
	deleted, err := s.GetPerson(ctx, p.ID)
	if err != nil || deleted.Revision <= p.Revision {
		t.Fatal("delete did not advance revision", err)
	}
	if err := s.RestorePerson(ctx, p.ID); err != nil {
		t.Fatal(err)
	}
	restored, err := s.GetPerson(ctx, p.ID)
	if err != nil || restored.Revision <= deleted.Revision {
		t.Fatal("restore did not advance revision", err)
	}
	if _, err := s.UpdatePerson(ctx, p.ID, PersonPatch{IfRevision: &p.Revision}); !errors.Is(err, errs.PersonStale) {
		t.Fatal("restored old revision accepted", err)
	}
}

func TestRevisionCascades(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("Cascades invalidate affected records", func(t *testing.T) {
		s, _ := newTestStore(t)
		person := mustPerson(t, s, NewPerson{Name: "Sam Lee"})
		project, err := s.CreateProject(ctx, NewProject{Name: "Launch"})
		if err != nil {
			t.Fatal(err)
		}
		a := mustAdd(t, s, NewIssue{Title: "a", ProjectID: &project.ID, OwedTo: []int64{person.ID}})
		child := mustAdd(t, s, NewIssue{Title: "child", ParentID: a.ID})
		peer := mustAdd(t, s, NewIssue{Title: "peer"})
		if err := s.AddRelation(ctx, a.ID, RelationRelated, peer.ID); err != nil {
			t.Fatal(err)
		}
		before := mustGet(t, s, a.ID)
		mustDelete(t, s, a.ID)
		deleted := mustGet(t, s, a.ID)
		childDeleted := mustGet(t, s, child.ID)
		if deleted.Revision <= before.Revision || childDeleted.Revision <= child.Revision {
			t.Fatal("subtree delete did not advance revisions")
		}
		if err := s.RestoreIssue(ctx, a.ID); err != nil {
			t.Fatal(err)
		}
		restored := mustGet(t, s, a.ID)
		if restored.Revision <= deleted.Revision || mustGet(t, s, child.ID).Revision <= childDeleted.Revision {
			t.Fatal("subtree restore did not advance revisions")
		}
		// Issue restored after a read.
		if _, err := s.UpdateIssue(ctx, a.ID, IssuePatch{IfRevision: &before.Revision}); !errors.Is(err, errs.IssueStale) {
			t.Fatal("restored old revision accepted", err)
		}
		if err := s.DeletePerson(ctx, person.ID); err != nil {
			t.Fatal(err)
		}
		if err := s.PurgePerson(ctx, person.ID); err != nil {
			t.Fatal(err)
		}
		afterPerson := mustGet(t, s, a.ID)
		if afterPerson.Revision <= restored.Revision {
			t.Fatal("person purge did not advance revision")
		}
		beforeChild := mustGet(t, s, child.ID)
		if err := s.DeleteProject(ctx, project.ID); err != nil {
			t.Fatal(err)
		}
		if err := s.PurgeProject(ctx, project.ID); err != nil {
			t.Fatal(err)
		}
		if mustGet(t, s, a.ID).Revision <= afterPerson.Revision || mustGet(t, s, child.ID).Revision <= beforeChild.Revision {
			t.Fatal("project purge did not advance revisions")
		}
		peerBefore := mustGet(t, s, peer.ID)
		mustDelete(t, s, a.ID)
		if err := s.PurgeIssue(ctx, a.ID); err != nil {
			t.Fatal(err)
		}
		if mustGet(t, s, peer.ID).Revision <= peerBefore.Revision {
			t.Fatal("relation purge did not advance surviving endpoint")
		}
	})
}

func TestRevisionPreconditionsAndRollback(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for _, entity := range []string{"issue", "person"} {
		t.Run(entity, func(t *testing.T) {
			s, _ := newTestStore(t)
			is := mustAdd(t, s, NewIssue{Title: "issue"})
			p := mustPerson(t, s, NewPerson{Name: "Sam Lee"})
			update := func(rev int64, changed bool) error {
				if entity == "issue" {
					patch := IssuePatch{IfRevision: &rev}
					if changed {
						patch.Notes = ptr("edit")
					}
					_, err := s.UpdateIssue(ctx, is.ID, patch)
					return err
				}
				patch := PersonPatch{IfRevision: &rev}
				if changed {
					patch.Notes = ptr("edit")
				}
				_, err := s.UpdatePerson(ctx, p.ID, patch)
				return err
			}
			stale := errs.IssueStale
			table := "issues"
			if entity == "person" {
				stale = errs.PersonStale
				table = "people"
			}
			before := changesetCount(t, s)
			for _, rev := range []int64{0, -1, MaxRevision + 1} {
				if err := update(rev, true); !errors.Is(err, errs.Invalid) || errs.FieldOf(err) != "if_revision" {
					t.Fatalf("invalid revision %d: %v", rev, err)
				}
			}
			if err := update(2, true); !errors.Is(err, stale) {
				t.Fatal("future revision accepted", err)
			}
			// Issue/Person no-op and rollback.
			if err := update(1, false); err != nil {
				t.Fatal(err)
			}
			if got := mustGet(t, s, is.ID); !reflect.DeepEqual(got.Issue, is) {
				t.Fatal("no-op changed issue")
			}
			if got, err := s.GetPerson(ctx, p.ID); err != nil || !reflect.DeepEqual(got, p) {
				t.Fatal("no-op changed person", err)
			}
			if changesetCount(t, s) != before {
				t.Fatal("rejected/no-op patch recorded history")
			}
			// Exhaustion is a failure real production writes cannot reach on demand.
			if _, err := s.db.Exec(`UPDATE `+table+` SET revision = ? WHERE id = 1`, MaxRevision); err != nil {
				t.Fatal(err)
			}
			if err := update(MaxRevision, true); err == nil || !errors.Is(err, errs.Internal) {
				t.Fatal("exhaustion did not fail", err)
			}
			var rev int64
			var notes string
			if err := s.db.QueryRow(`SELECT revision, notes FROM `+table+` WHERE id=1`).Scan(&rev, &notes); err != nil {
				t.Fatal(err)
			}
			if rev != MaxRevision || notes != "" || changesetCount(t, s) != before {
				t.Fatal("exhaustion changed data/history")
			}
		})
	}
}

func TestCompetingRevisionUpdates(t *testing.T) {
	t.Parallel()
	for _, entity := range []string{"issue", "person"} {
		t.Run("Competing "+entity+" updates", func(t *testing.T) {
			ctx := quiet()
			path := filepath.Join(t.TempDir(), "todos.db")
			a, err := Open(ctx, path)
			if err != nil {
				t.Fatal(err)
			}
			defer a.Close()
			b, err := Open(ctx, path)
			if err != nil {
				t.Fatal(err)
			}
			defer b.Close()
			var id, revision int64
			stale := errs.IssueStale
			if entity == "issue" {
				r := mustAdd(t, a, NewIssue{Title: "issue"})
				id, revision = r.ID, r.Revision
			} else {
				r := mustPerson(t, a, NewPerson{Name: "Sam Lee"})
				id, revision = r.ID, r.Revision
				stale = errs.PersonStale
			}
			before := changesetCount(t, a)
			start := make(chan struct{})
			results := make(chan error, 2)
			for i, s := range []*Store{a, b} {
				go func() {
					<-start
					note := []string{"first", "second"}[i]
					var err error
					if entity == "issue" {
						_, err = s.UpdateIssue(ctx, id, IssuePatch{Notes: &note, IfRevision: &revision})
					} else {
						_, err = s.UpdatePerson(ctx, id, PersonPatch{Notes: &note, IfRevision: &revision})
					}
					results <- err
				}()
			}
			close(start)
			first, second := <-results, <-results
			if first != nil {
				first, second = second, first
			}
			if first != nil || !errors.Is(second, stale) {
				t.Fatalf("writers: %v, %v", first, second)
			}
			if changesetCount(t, a) != before+1 {
				t.Fatal("losing writer recorded history")
			}
		})
	}
}

// A failure after touching the first endpoint must undo it and its history.
func TestRevisionRollbackAfterPartialMutation(t *testing.T) {
	t.Parallel()
	s, _ := newTestStore(t)
	a := mustAdd(t, s, NewIssue{Title: "a"})
	b := mustAdd(t, s, NewIssue{Title: "b"})
	if _, err := s.db.Exec(`UPDATE issues SET revision=? WHERE id=?`, MaxRevision, b.ID); err != nil {
		t.Fatal(err)
	}
	before := changesetCount(t, s)
	if err := s.AddRelation(context.Background(), a.ID, RelationRelated, b.ID); err == nil || !errors.Is(err, errs.Internal) {
		t.Fatalf("expected exhaustion failure: %v", err)
	}
	got := mustGet(t, s, a.ID)
	if got.Revision != a.Revision || len(got.Relations) != 0 || changesetCount(t, s) != before {
		t.Fatal("partial relation mutation escaped rollback")
	}
}
