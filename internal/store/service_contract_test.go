package store_test

import (
	"context"
	jsonv2 "encoding/json/v2"
	"log/slog"
	"net"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"todos/internal/errs"
	"todos/internal/httpapi"
	"todos/internal/logging"
	"todos/internal/query"
	"todos/internal/store"
)

// step is one operation, run the same way against each Service, and the
// code the store refuses it with, or "" when it succeeds.
type step struct {
	name    string
	refused errs.Code
	run     func(ctx context.Context, s store.Service) (any, error)
}

func ptr[T any](v T) *T { return &v }

func ignore(err error) (any, error) { return nil, err }

// TestServicesAgree runs the same operations against the store and against
// the HTTP client talking to a server over a second store, and expects the
// same records and errors from both: the client is a Service like any other.
func TestServicesAgree(t *testing.T) {
	t.Parallel()
	quiet := logging.ContextWithLogger(context.Background(), slog.New(slog.DiscardHandler))
	ctx := store.WithReason(store.WithVia(quiet, "test"), "contract")
	at := time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC)
	open := func() *store.Store {
		s, err := store.Open(quiet, filepath.Join(t.TempDir(), "todos.db"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = s.Close() })
		store.SetClock(s, func() time.Time { return at })
		return s
	}
	direct, served := open(), open()
	srv := httptest.NewUnstartedServer(httpapi.NewServer(served, served.SchemaVersion))
	srv.Config.BaseContext = func(net.Listener) context.Context { return quiet }
	srv.Start()
	t.Cleanup(srv.Close)
	client, err := httpapi.NewClient(srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	pr := "https://github.com/acme/repo/pull/12"
	waiting := store.StatusWaiting
	high, critical := store.PriorityHigh, store.Priority("critical")
	paused := store.ProjectPaused
	steps := []step{
		{"create project", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.CreateProject(ctx, store.NewProject{Name: "Launch", TargetOn: "2026-12-01"})
		}},
		{"add issue with links", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.AddIssue(ctx, store.NewIssue{Title: "Review", Priority: high, ProjectID: ptr(int64(1)), Links: []string{pr}})
		}},
		{"add sub-issue", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.AddIssue(ctx, store.NewIssue{Title: "Sub", ParentID: 1})
		}},
		{"add sub-issue with no project", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.AddIssue(ctx, store.NewIssue{Title: "Loose", ParentID: 1, ProjectID: ptr(int64(0))})
		}},
		{"refuse an empty title", errs.Invalid, func(ctx context.Context, s store.Service) (any, error) {
			return s.AddIssue(ctx, store.NewIssue{Title: " "})
		}},
		{"get issue", "", func(ctx context.Context, s store.Service) (any, error) { return s.GetIssue(ctx, 1) }},
		{"get a missing issue", errs.IssueNotFound, func(ctx context.Context, s store.Service) (any, error) { return s.GetIssue(ctx, 99) }},
		{"list issues", "", func(ctx context.Context, s store.Service) (any, error) { return s.ListIssues(ctx, query.View{}) }},
		{"list issues through a view", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.ListIssues(ctx, query.View{Filters: []query.Filter{query.IsAny("status", store.Statuses())},
				Sort: &query.Sort{Field: "title", Direction: query.Desc}, PerPage: 2, Page: 1})
		}},
		{"refuse a bad view", errs.Invalid, func(ctx context.Context, s store.Service) (any, error) {
			return s.ListIssues(ctx, query.View{Filters: []query.Filter{query.Is("colour", "red")}})
		}},
		{"create a person to wait on", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.CreatePerson(ctx, store.NewPerson{Name: "QA"})
		}},
		{"add an issue waiting on a person", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.AddIssue(ctx, store.NewIssue{Title: "Wait", Status: waiting, WaitingOn: []int64{1}, OwedTo: []int64{1}})
		}},
		{"update issue", "", func(ctx context.Context, s store.Service) (any, error) {
			read, err := s.GetIssue(ctx, 1)
			if err != nil {
				return nil, err
			}
			return s.UpdateIssue(ctx, 1, store.IssuePatch{IfRevision: &read.Revision, Notes: ptr("n"), WaitingOn: &[]int64{1}, OwedTo: &[]int64{1}, Status: &waiting})
		}},
		{"refuse an unknown person", errs.PersonNotFound, func(ctx context.Context, s store.Service) (any, error) {
			return s.UpdateIssue(ctx, 1, store.IssuePatch{OwedTo: &[]int64{99}})
		}},
		{"move to the top level and out of the project", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.UpdateIssue(ctx, 2, store.IssuePatch{ParentID: ptr(int64(0)), ProjectID: ptr(int64(0)), Notes: ptr("")})
		}},
		{"refuse a priority", errs.Invalid, func(ctx context.Context, s store.Service) (any, error) {
			return s.UpdateIssue(ctx, 1, store.IssuePatch{Priority: &critical})
		}},
		{"refuse a stale update", errs.IssueStale, func(ctx context.Context, s store.Service) (any, error) {
			return s.UpdateIssue(ctx, 1, store.IssuePatch{Notes: ptr("stale"), IfRevision: ptr(int64(9000))})
		}},
		{"add comment", "", func(ctx context.Context, s store.Service) (any, error) { return s.AddComment(ctx, 1, "note") }},
		{"delete comment", "", func(ctx context.Context, s store.Service) (any, error) { return s.DeleteComment(ctx, 1) }},
		{"refuse deleting it twice", errs.CommentDeleted, func(ctx context.Context, s store.Service) (any, error) { return s.DeleteComment(ctx, 1) }},
		{"restore comment", "", func(ctx context.Context, s store.Service) (any, error) { return s.RestoreComment(ctx, 1) }},
		{"edit comment", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.EditComment(ctx, 1, store.CommentPatch{Body: "edited"})
		}},
		{"refuse a stale comment edit", errs.IssueStale, func(ctx context.Context, s store.Service) (any, error) {
			return s.EditComment(ctx, 1, store.CommentPatch{Body: "stale", IfRevision: ptr(int64(9000))})
		}},
		{"refuse purging a live comment", errs.CommentNotDeleted, func(ctx context.Context, s store.Service) (any, error) { return ignore(s.PurgeComment(ctx, 1)) }},
		{"delete and purge comment", "", func(ctx context.Context, s store.Service) (any, error) {
			if _, err := s.DeleteComment(ctx, 1); err != nil {
				return nil, err
			}
			return ignore(s.PurgeComment(ctx, 1))
		}},
		{"update with a comment", "", func(ctx context.Context, s store.Service) (any, error) {
			if _, err := s.UpdateIssue(ctx, 1, store.IssuePatch{Notes: ptr("with context"), Comment: ptr("why")}); err != nil {
				return nil, err
			}
			return s.GetIssue(ctx, 1)
		}},
		{"add labels", "", func(ctx context.Context, s store.Service) (any, error) {
			if err := s.AddLabel(ctx, 1, "team/backend"); err != nil {
				return nil, err
			}
			return ignore(s.AddLabel(ctx, 1, "Review"))
		}},
		{"remove label", "", func(ctx context.Context, s store.Service) (any, error) {
			return ignore(s.RemoveLabel(ctx, 1, "review"))
		}},
		{"refuse removing a missing label", errs.LabelNotFound, func(ctx context.Context, s store.Service) (any, error) { return ignore(s.RemoveLabel(ctx, 1, "nope")) }},
		{"list labels", "", func(ctx context.Context, s store.Service) (any, error) { return s.ListLabels(ctx) }},
		{"update with labels", "", func(ctx context.Context, s store.Service) (any, error) {
			if _, err := s.UpdateIssue(ctx, 1, store.IssuePatch{AddLabels: []string{"Follow-Up", "review"}, RemoveLabels: []string{"team/backend"}}); err != nil {
				return nil, err
			}
			return s.GetIssue(ctx, 1)
		}},
		{"refuse an unknown label to remove in an update", errs.LabelNotFound, func(ctx context.Context, s store.Service) (any, error) {
			return s.UpdateIssue(ctx, 1, store.IssuePatch{Notes: ptr("not stored"), RemoveLabels: []string{"nowhere"}})
		}},
		{"refuse a bad label in an update", errs.Invalid, func(ctx context.Context, s store.Service) (any, error) {
			return s.UpdateIssue(ctx, 1, store.IssuePatch{AddLabels: []string{"a\nb"}})
		}},
		{"add link", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.AddLink(ctx, 1, "https://linear.app/acme/issue/abc-9")
		}},
		{"refuse the same link", errs.LinkExists, func(ctx context.Context, s store.Service) (any, error) {
			return s.AddLink(ctx, 1, "https://linear.app/acme/issue/ABC-9/slug")
		}},
		{"remove link", "", func(ctx context.Context, s store.Service) (any, error) { return s.RemoveLink(ctx, 1, "abc-9") }},
		{"refuse removing it again", errs.LinkNotFound, func(ctx context.Context, s store.Service) (any, error) { return s.RemoveLink(ctx, 1, "abc-9") }},
		{"add relation", "", func(ctx context.Context, s store.Service) (any, error) {
			return ignore(s.AddRelation(ctx, 1, store.RelationBlocks, 2))
		}},
		{"refuse a second relation", errs.RelationExists, func(ctx context.Context, s store.Service) (any, error) {
			return ignore(s.AddRelation(ctx, 2, store.RelationRelated, 1))
		}},
		{"read the blocked issue", "", func(ctx context.Context, s store.Service) (any, error) { return s.GetIssue(ctx, 2) }},
		{"remove relation", "", func(ctx context.Context, s store.Service) (any, error) { return ignore(s.RemoveRelation(ctx, 2, 1)) }},
		{"refuse removing it again", errs.RelationNotFound, func(ctx context.Context, s store.Service) (any, error) { return ignore(s.RemoveRelation(ctx, 2, 1)) }},
		{"get project", "", func(ctx context.Context, s store.Service) (any, error) { return s.GetProject(ctx, 1) }},
		{"project by name", "", func(ctx context.Context, s store.Service) (any, error) { return s.ProjectByName(ctx, "LAUNCH") }},
		{"refuse a missing name", errs.ProjectNotFound, func(ctx context.Context, s store.Service) (any, error) { return s.ProjectByName(ctx, "Lunch") }},
		{"list projects", "", func(ctx context.Context, s store.Service) (any, error) { return s.ListProjects(ctx, query.View{}) }},
		{"update project", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.UpdateProject(ctx, 1, store.ProjectPatch{Status: &paused, TargetOn: ptr("")})
		}},
		{"refuse an empty name", errs.Invalid, func(ctx context.Context, s store.Service) (any, error) {
			return s.UpdateProject(ctx, 1, store.ProjectPatch{Name: ptr(" ")})
		}},
		{"delete, restore, delete and purge issue", "", func(ctx context.Context, s store.Service) (any, error) {
			for _, op := range []func(context.Context, int64) error{s.DeleteIssue, s.RestoreIssue, s.DeleteIssue} {
				if err := op(ctx, 3); err != nil {
					return nil, err
				}
			}
			return ignore(s.PurgeIssue(ctx, 3))
		}},
		{"refuse purging a live issue", errs.IssueNotDeleted, func(ctx context.Context, s store.Service) (any, error) { return ignore(s.PurgeIssue(ctx, 1)) }},
		{"delete, restore, delete and purge project", "", func(ctx context.Context, s store.Service) (any, error) {
			for _, op := range []func(context.Context, int64) error{s.DeleteProject, s.RestoreProject, s.DeleteProject} {
				if err := op(ctx, 1); err != nil {
					return nil, err
				}
			}
			return ignore(s.PurgeProject(ctx, 1))
		}},
		{"create person", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.CreatePerson(ctx, store.NewPerson{Name: "Sam Lee", Emails: []string{"sam@example.com", "sam@home.example"},
				GitHubLogins: []string{"@samlee"}, LinearIDs: []string{"0f8b2c4e-3d1a-4b5c-9e7f-1a2b3c4d5e6f"}, SlackIDs: []string{"u0123abcd"},
				Notes:        "Prefers async reviews.",
				PrivateNotes: "Ready for a lead role."})
		}},
		{"refuse a taken email", errs.PersonExists, func(ctx context.Context, s store.Service) (any, error) {
			return s.CreatePerson(ctx, store.NewPerson{Name: "Alex Kim", Emails: []string{"SAM@example.com"}})
		}},
		{"get person", "", func(ctx context.Context, s store.Service) (any, error) { return s.GetPerson(ctx, 2) }},
		{"person by name", "", func(ctx context.Context, s store.Service) (any, error) { return s.PersonByName(ctx, "SAM LEE") }},
		{"refuse a missing person", errs.PersonNotFound, func(ctx context.Context, s store.Service) (any, error) { return s.PersonByName(ctx, "Nobody") }},
		{"list people by an identity", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.ListPeople(ctx, query.View{Filters: []query.Filter{query.Is("github", "@SamLee")}})
		}},
		{"update person", "", func(ctx context.Context, s store.Service) (any, error) {
			read, err := s.GetPerson(ctx, 2)
			if err != nil {
				return nil, err
			}
			return s.UpdatePerson(ctx, 2, store.PersonPatch{IfRevision: &read.Revision, GitHubLogins: &[]string{}, Notes: ptr("Prefers calls."), PrivateNotes: ptr("")})
		}},
		{"refuse a stale person update", errs.PersonStale, func(ctx context.Context, s store.Service) (any, error) {
			return s.UpdatePerson(ctx, 2, store.PersonPatch{Notes: ptr("stale"), IfRevision: ptr(int64(9000))})
		}},
		{"history of a person", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.History(ctx, query.View{Filters: []query.Filter{query.Is("person_id", 2)}})
		}},
		// QA, whom issue 1 waits on and is owed to.
		{"delete, restore, delete and purge person", "", func(ctx context.Context, s store.Service) (any, error) {
			for _, op := range []func(context.Context, int64) error{s.DeletePerson, s.RestorePerson, s.DeletePerson} {
				if err := op(ctx, 1); err != nil {
					return nil, err
				}
			}
			return ignore(s.PurgePerson(ctx, 1))
		}},
		{"add an issue for today", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.AddIssue(ctx, store.NewIssue{Title: "Now", Today: true})
		}},
		{"pick an issue for today", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.UpdateIssue(ctx, 1, store.IssuePatch{Today: ptr(true)})
		}},
		{"unpick it", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.UpdateIssue(ctx, 1, store.IssuePatch{Today: ptr(false)})
		}},
		{"refuse picking and snoozing at once", errs.Invalid, func(ctx context.Context, s store.Service) (any, error) {
			return s.UpdateIssue(ctx, 1, store.IssuePatch{Today: ptr(true), SnoozedUntil: ptr("2026-11-01")})
		}},
		{"history", "", func(ctx context.Context, s store.Service) (any, error) { return s.History(ctx, query.View{}) }},
		{"history of an issue", "", func(ctx context.Context, s store.Service) (any, error) {
			return s.History(ctx, query.View{Filters: []query.Filter{query.Is("issue_id", 1)}})
		}},
		{"refuse a purged issue's history", errs.IssueNotFound, func(ctx context.Context, s store.Service) (any, error) {
			return s.History(ctx, query.View{Filters: []query.Filter{query.Is("issue_id", 3)}})
		}},
	}

	// Values are compared as Go values, not as JSON, so a type the client
	// rebuilds wrongly, such as an id read back as float64, shows. A page's
	// view is the caller's, as applied, with values in whatever types they
	// were given, so it is compared as the JSON it prints as.
	type outcome struct {
		value            any
		code             errs.Code
		view, field, msg string
	}
	viewJSON := func(v query.View) string {
		data, err := jsonv2.Marshal(v, jsonv2.Deterministic(true))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	result := func(v any, err error) outcome {
		if err != nil {
			code, msg := errs.Public(err)
			return outcome{code: code, field: errs.FieldOf(err), msg: msg}
		}
		var view string
		switch p := v.(type) {
		case query.Page[store.Issue]:
			view, p.View = viewJSON(p.View), query.View{}
			v = p
		case query.Page[store.Project]:
			view, p.View = viewJSON(p.View), query.View{}
			v = p
		case query.Page[store.Changeset]:
			view, p.View = viewJSON(p.View), query.View{}
			v = p
		case query.Page[store.Person]:
			view, p.View = viewJSON(p.View), query.View{}
			v = p
		}
		return outcome{value: v, view: view}
	}
	steps = append(steps,
		step{"add an issue with labels", "", func(ctx context.Context, s store.Service) (any, error) {
			is, err := s.AddIssue(ctx, store.NewIssue{Title: "Labelled", Labels: []string{"review", "REVIEW", "billing"}})
			if err != nil {
				return nil, err
			}
			return s.GetIssue(ctx, is.ID)
		}},
		step{"refuse a bad label when adding", errs.Invalid, func(ctx context.Context, s store.Service) (any, error) {
			return s.AddIssue(ctx, store.NewIssue{Title: "Not stored", Labels: []string{"two\nlines"}})
		}},
		step{"Someday through the HTTP client", "", func(ctx context.Context, s store.Service) (any, error) {
			is, err := s.AddIssue(ctx, store.NewIssue{Title: "Possibility", Status: store.StatusSomeday})
			if err != nil {
				return nil, err
			}
			d, err := s.GetIssue(ctx, is.ID)
			if err != nil {
				return nil, err
			}
			p, err := s.ListIssues(ctx, query.View{Filters: []query.Filter{query.Is("status", store.StatusSomeday)}})
			if err != nil {
				return nil, err
			}
			changed, err := s.UpdateIssue(ctx, is.ID, store.IssuePatch{Status: ptr(store.StatusOpen), IfRevision: &d.Revision})
			return []any{is, d, p.Items, viewJSON(p.View), changed}, err
		}})

	for _, s := range steps {
		want := result(s.run(ctx, direct))
		got := result(s.run(ctx, client))
		if want.code != s.refused {
			t.Errorf("%s: the store answered %q %s, want %q", s.name, want.code, want.msg, s.refused)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s differs:\n store  %+v\n client %+v", s.name, want, got)
		}
	}
}
