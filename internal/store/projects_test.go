package store

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
)

func TestCreateProject(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		in      NewProject
		wantErr error
		check   func(t *testing.T, p Project)
	}{
		{name: "new project", in: NewProject{Name: " Billing migration "}, check: func(t *testing.T, p Project) {
			if p.Name != "Billing migration" || p.Status != ProjectActive || p.TargetOn != "" || !p.ClosedAt.IsZero() {
				t.Errorf("got %+v", p)
			}
		}},
		{name: "with description and target", in: NewProject{Name: "Release", Description: "## Goal", TargetOn: "2026-11-01"}, check: func(t *testing.T, p Project) {
			if p.Description != "## Goal" || p.TargetOn != "2026-11-01" {
				t.Errorf("got %+v", p)
			}
		}},
		{name: "error on duplicate name ignoring case", in: NewProject{Name: "EXISTING project"}, wantErr: errs.Conflict},
		{name: "error on empty name", in: NewProject{Name: " "}, wantErr: errs.Invalid},
		{name: "error on multi-line name", in: NewProject{Name: "a\nb"}, wantErr: errs.Invalid},
		{name: "error on unknown status", in: NewProject{Name: "x", Status: "archived"}, wantErr: errs.Invalid},
		{name: "error on invalid target date", in: NewProject{Name: "x", TargetOn: "2026-13-01"}, wantErr: errs.Invalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			mustProject(t, s, "Existing project")
			p, err := s.CreateProject(context.Background(), tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CreateProject() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr == nil {
				tt.check(t, p)
			}
		})
	}
}

func TestUpdateProject(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		start   ProjectStatus
		patch   ProjectPatch
		wantErr error
		check   func(t *testing.T, before, after Project)
	}{
		{name: "error on unknown status", patch: ProjectPatch{Status: ptr(ProjectStatus("archived"))}, wantErr: errs.Invalid},
		{name: "error on renaming onto another project", patch: ProjectPatch{Name: ptr("OTHER")}, wantErr: errs.Conflict},
		{name: "renaming to a new case of its own name", patch: ProjectPatch{Name: ptr("BILLING MIGRATION")}, check: func(t *testing.T, _, after Project) {
			if after.Name != "BILLING MIGRATION" {
				t.Errorf("name = %q", after.Name)
			}
		}},
		{name: "completing sets closed time", patch: ProjectPatch{Status: ptr(ProjectDone)}, check: func(t *testing.T, _, after Project) {
			if after.ClosedAt.IsZero() || !after.ClosedAt.Equal(after.UpdatedAt) {
				t.Errorf("closed at %v, updated at %v", after.ClosedAt, after.UpdatedAt)
			}
		}},
		{name: "reactivating clears closed time", start: ProjectDone, patch: ProjectPatch{Status: ptr(ProjectActive)}, check: func(t *testing.T, _, after Project) {
			if !after.ClosedAt.IsZero() {
				t.Errorf("closed at %v", after.ClosedAt)
			}
		}},
		{name: "done to dropped keeps closed time", start: ProjectDone, patch: ProjectPatch{Status: ptr(ProjectDropped)}, check: func(t *testing.T, before, after Project) {
			if !after.ClosedAt.Equal(before.ClosedAt) {
				t.Errorf("closed at moved from %v to %v", before.ClosedAt, after.ClosedAt)
			}
		}},
		{name: "unchanged update writes nothing", patch: ProjectPatch{Name: ptr("Billing migration"), Status: ptr(ProjectActive)}, check: func(t *testing.T, before, after Project) {
			if !after.UpdatedAt.Equal(before.UpdatedAt) {
				t.Errorf("updated at moved from %v to %v", before.UpdatedAt, after.UpdatedAt)
			}
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, c := newTestStore(t)
			mustProject(t, s, "Other")
			before, err := s.CreateProject(context.Background(), NewProject{Name: "Billing migration", Status: tt.start})
			if err != nil {
				t.Fatal(err)
			}
			c.advance(time.Hour)
			after, err := s.UpdateProject(context.Background(), before.ID, tt.patch)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdateProject() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				got, _ := s.GetProject(context.Background(), before.ID)
				if got.Name != before.Name || got.Status != before.Status {
					t.Errorf("rejected update changed the project: %+v", got)
				}
				return
			}
			tt.check(t, before, after)
		})
	}
}

func TestIssuesInProjects(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name    string
		run     func(t *testing.T, s *Store, proj, other Project) error
		wantErr error
	}{
		{
			name: "sub-issue inherits its parent's project",
			run: func(t *testing.T, s *Store, proj, _ Project) error {
				parent := mustAdd(t, s, NewIssue{Title: "Parent", ProjectID: ptr(proj.ID)})
				child := mustAdd(t, s, NewIssue{Title: "Child", ParentID: parent.ID})
				if child.ProjectID != proj.ID || child.ProjectName != proj.Name {
					t.Errorf("child project = %d %q, want %d", child.ProjectID, child.ProjectName, proj.ID)
				}
				return nil
			},
		},
		{
			name: "sub-issue can name another project",
			run: func(t *testing.T, s *Store, proj, other Project) error {
				parent := mustAdd(t, s, NewIssue{Title: "Parent", ProjectID: ptr(proj.ID)})
				child := mustAdd(t, s, NewIssue{Title: "Child", ParentID: parent.ID, ProjectID: ptr(other.ID)})
				if child.ProjectID != other.ID {
					t.Errorf("child project = %d, want %d", child.ProjectID, other.ID)
				}
				return nil
			},
		},
		{
			name: "sub-issue can name no project",
			run: func(t *testing.T, s *Store, proj, _ Project) error {
				parent := mustAdd(t, s, NewIssue{Title: "Parent", ProjectID: ptr(proj.ID)})
				child := mustAdd(t, s, NewIssue{Title: "Child", ParentID: parent.ID, ProjectID: ptr(int64(0))})
				if child.ProjectID != 0 {
					t.Errorf("child project = %d, want none", child.ProjectID)
				}
				return nil
			},
		},
		{
			name: "moving an issue leaves its sub-issues",
			run: func(t *testing.T, s *Store, proj, other Project) error {
				parent := mustAdd(t, s, NewIssue{Title: "Parent", ProjectID: ptr(proj.ID)})
				child := mustAdd(t, s, NewIssue{Title: "Child", ParentID: parent.ID})
				mustUpdate(t, s, parent.ID, IssuePatch{ProjectID: ptr(other.ID)})
				got, _ := s.GetIssue(ctx, child.ID)
				if got.ProjectID != proj.ID {
					t.Errorf("child moved to project %d", got.ProjectID)
				}
				return nil
			},
		},
		{
			name: "removing an issue from its project",
			run: func(t *testing.T, s *Store, proj, _ Project) error {
				is := mustAdd(t, s, NewIssue{Title: "x", ProjectID: ptr(proj.ID)})
				got := mustUpdate(t, s, is.ID, IssuePatch{ProjectID: ptr(int64(0))})
				if got.ProjectID != 0 {
					t.Errorf("project = %d", got.ProjectID)
				}
				return nil
			},
		},
		{
			name: "closing a project leaves its issues open",
			run: func(t *testing.T, s *Store, proj, _ Project) error {
				is := mustAdd(t, s, NewIssue{Title: "x", ProjectID: ptr(proj.ID)})
				if _, err := s.UpdateProject(ctx, proj.ID, ProjectPatch{Status: ptr(ProjectDone)}); err != nil {
					return err
				}
				got, _ := s.GetIssue(ctx, is.ID)
				if got.Status != StatusOpen {
					t.Errorf("issue status = %s", got.Status)
				}
				return nil
			},
		},
		{
			name: "closing an issue leaves its project active",
			run: func(t *testing.T, s *Store, proj, _ Project) error {
				is := mustAdd(t, s, NewIssue{Title: "x", ProjectID: ptr(proj.ID)})
				mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusDone)})
				got, _ := s.GetProject(ctx, proj.ID)
				if got.Status != ProjectActive {
					t.Errorf("project status = %s", got.Status)
				}
				return nil
			},
		},
		{
			name: "error on missing project",
			run: func(t *testing.T, s *Store, _, _ Project) error {
				is := mustAdd(t, s, NewIssue{Title: "x"})
				_, err := s.UpdateIssue(ctx, is.ID, IssuePatch{ProjectID: ptr(int64(999))})
				return err
			},
			wantErr: errs.Invalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			proj := mustProject(t, s, "Billing migration")
			other := mustProject(t, s, "Release")
			if err := tt.run(t, s, proj, other); !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestReadingProjects(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	later := mustProject(t, s, "Later")
	if _, err := s.UpdateProject(ctx, later.ID, ProjectPatch{TargetOn: ptr("2026-12-01")}); err != nil {
		t.Fatal(err)
	}
	soon, err := s.CreateProject(ctx, NewProject{Name: "Soon", TargetOn: "2026-11-01"})
	if err != nil {
		t.Fatal(err)
	}
	undated := mustProject(t, s, "Alpha undated")
	paused, err := s.CreateProject(ctx, NewProject{Name: "Paused", Status: ProjectPaused})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateProject(ctx, NewProject{Name: "Finished", Status: ProjectDone}); err != nil {
		t.Fatal(err)
	}

	mustAdd(t, s, NewIssue{Title: "open", ProjectID: ptr(soon.ID)})
	mustAdd(t, s, NewIssue{Title: "waiting", ProjectID: ptr(soon.ID), Status: StatusWaiting, WaitingOn: "QA"})
	mustAdd(t, s, NewIssue{Title: "done", ProjectID: ptr(soon.ID), Status: StatusDone})

	t.Run("counts", func(t *testing.T) {
		got, err := s.GetProject(ctx, soon.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.OpenIssues != 2 || got.ClosedIssues != 1 {
			t.Errorf("open %d closed %d, want 2 and 1", got.OpenIssues, got.ClosedIssues)
		}
	})

	t.Run("default list is active and paused, by target date then name", func(t *testing.T) {
		got, err := s.ListProjects(ctx, query.View{})
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, p := range got.Items {
			names = append(names, p.Name)
		}
		want := []string{soon.Name, later.Name, undated.Name, paused.Name}
		if len(names) != len(want) {
			t.Fatalf("names = %v, want %v", names, want)
		}
		for i := range want {
			if names[i] != want[i] {
				t.Fatalf("names = %v, want %v", names, want)
			}
		}
	})

	t.Run("missing project", func(t *testing.T) {
		if _, err := s.GetProject(ctx, 999); !errors.Is(err, errs.NotFound) {
			t.Errorf("error = %v, want not found", err)
		}
	})
}

func TestProjectView(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	newProject := func(in NewProject) Project {
		t.Helper()
		p, err := s.CreateProject(ctx, in)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	beta := newProject(NewProject{Name: "Beta", TargetOn: "2026-11-01"})
	alpha := newProject(NewProject{Name: "alpha", TargetOn: "2026-11-01"})
	billing := newProject(NewProject{Name: "Billing migration", Description: "Move every invoice."})
	paused := newProject(NewProject{Name: "Paused", Status: ProjectPaused, TargetOn: "2026-10-20"})
	done := newProject(NewProject{Name: "Release", Status: ProjectDone})
	gone := newProject(NewProject{Name: "Gone", Status: ProjectDropped})
	if err := s.DeleteProject(ctx, gone.ID); err != nil {
		t.Fatal(err)
	}
	allStatuses := query.IsAny("status", ProjectStatuses())

	tests := []struct {
		name      string
		view      query.View
		want      []Project
		wantTotal int
		wantErr   error
	}{
		{name: "default list", view: query.View{}, want: []Project{paused, alpha, beta, billing}},
		{name: "every status", view: query.View{Filters: []query.Filter{allStatuses}},
			want: []Project{paused, alpha, beta, billing, done}},
		{name: "same target date by name", view: query.View{Filters: []query.Filter{query.Where("target_on", query.OpOn, "2026-11-01")}},
			want: []Project{alpha, beta}},
		{name: "undated", view: query.View{Filters: []query.Filter{allStatuses, query.Is("target_on", nil)}},
			want: []Project{billing, done}},
		{name: "search description", view: query.View{Search: "INVOICE"}, want: []Project{billing}},
		{name: "sort by name descending", view: query.View{Sort: &query.Sort{Field: "name", Direction: query.Desc}},
			want: []Project{paused, billing, beta, alpha}},
		{name: "paged", view: query.View{Filters: []query.Filter{allStatuses}, Page: 2, PerPage: 2},
			want: []Project{beta, billing}, wantTotal: 5},
		{name: "past the end", view: query.View{Filters: []query.Filter{allStatuses}, Page: 4, PerPage: 2},
			want: []Project{}, wantTotal: 5},
		{name: "deleted of any status", view: query.View{Filters: []query.Filter{query.Is("deleted", true)}},
			want: []Project{gone}},
		{name: "unknown field", view: query.View{Filters: []query.Filter{query.Is("priority", "high")}}, wantErr: errs.Invalid},
		{name: "unsortable field", view: query.View{Sort: &query.Sort{Field: "priority"}}, wantErr: errs.Invalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.ListProjects(ctx, tt.view)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			var gotNames, wantNames []string
			for _, p := range got.Items {
				gotNames = append(gotNames, p.Name)
			}
			for _, p := range tt.want {
				wantNames = append(wantNames, p.Name)
			}
			if !slices.Equal(gotNames, wantNames) {
				t.Errorf("names = %v, want %v", gotNames, wantNames)
			}
			wantTotal := tt.wantTotal
			if wantTotal == 0 {
				wantTotal = len(tt.want)
			}
			if got.Total != wantTotal {
				t.Errorf("total = %d, want %d", got.Total, wantTotal)
			}
		})
	}

	t.Run("unknown field names the filter", func(t *testing.T) {
		_, err := s.ListProjects(ctx, query.View{Filters: []query.Filter{query.Is("priority", "high")}})
		if field, msg := errs.FieldOf(err), err.Error(); field != "filters[0]" || !strings.Contains(msg, "priority") {
			t.Errorf("field %q, message %q; want filters[0] naming priority", field, msg)
		}
	})

	t.Run("defaults shown", func(t *testing.T) {
		got, err := s.ListProjects(ctx, query.View{})
		if err != nil {
			t.Fatal(err)
		}
		want := query.View{
			Filters: []query.Filter{query.IsAny("status", []string{"active", "paused"}), query.Is("deleted", false)},
			Sort:    &query.Sort{Field: "target_on", Direction: query.Asc},
			Page:    1,
		}
		g, _ := json.Marshal(got.View)
		w, _ := json.Marshal(want)
		if string(g) != string(w) {
			t.Errorf("view = %s, want %s", g, w)
		}
	})
}
