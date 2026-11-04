package store

import (
	"context"
	jsonv2 "encoding/json/v2"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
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
		{name: "error on empty name", in: NewProject{Name: " "}, wantErr: errs.Invalid},
		{name: "error on multi-line name", in: NewProject{Name: "a\nb"}, wantErr: errs.Invalid},
		{name: "error on unknown status", in: NewProject{Name: "x", Status: "archived"}, wantErr: errs.Invalid},
		{name: "error on invalid target date", in: NewProject{Name: "x", TargetOn: "2026-13-01"}, wantErr: errs.Invalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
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
			wantErr: errs.ProjectNotFound,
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
	s, _ := newTestStore(t)
	p := mustProject(t, s, "Soon")
	mustRoster(t, s)
	for _, in := range []NewIssue{
		{Title: "open"},
		{Title: "waiting", Status: StatusWaiting, WaitingOn: []int64{qa}},
		{Title: "doing", Status: StatusDoing},
		{Title: "possibility", Status: StatusSomeday},
		{Title: "done", Status: StatusDone},
		{Title: "dropped", Status: StatusDropped},
	} {
		in.ProjectID = ptr(p.ID)
		mustAdd(t, s, in)
	}
	got, err := s.GetProject(context.Background(), p.ID)
	if err != nil {
		t.Fatal(err)
	}
	// Doing counts as open.
	if got.OpenIssues != 3 || got.ClosedIssues != 2 {
		t.Errorf("open %d closed %d, want 3 and 2", got.OpenIssues, got.ClosedIssues)
	}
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
			PerPage: query.DefaultPerPage,
		}
		g, _ := jsonv2.Marshal(got.View, jsonv2.Deterministic(true))
		w, _ := jsonv2.Marshal(want, jsonv2.Deterministic(true))
		if string(g) != string(w) {
			t.Errorf("view = %s, want %s", g, w)
		}
	})
}

func TestProjectColour(t *testing.T) {
	t.Parallel()
	ctx := quiet()
	create := func(t *testing.T, s *Store, name string) Project {
		t.Helper()
		p, err := s.CreateProject(ctx, NewProject{Name: name})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}

	t.Run("Next colour", func(t *testing.T) {
		s, _ := newTestStore(t)
		for i, want := range []ProjectColor{ColorRose, ColorOrange, ColorOchre} {
			if p := create(t, s, "p"+strconv.Itoa(i)); p.Color != want {
				t.Errorf("project %d is %q, want %q", i+1, p.Color, want)
			}
		}
	})

	t.Run("Colours come round again", func(t *testing.T) {
		s, _ := newTestStore(t)
		for i := range ProjectColors() {
			create(t, s, "p"+strconv.Itoa(i))
		}
		if p := create(t, s, "fifteenth"); p.Color != ColorRose {
			t.Errorf("got %q, want rose", p.Color)
		}
	})

	t.Run("A deleted project's colour is free", func(t *testing.T) {
		s, _ := newTestStore(t)
		create(t, s, "rose")
		orange := create(t, s, "orange")
		create(t, s, "ochre")
		if err := s.DeleteProject(ctx, orange.ID); err != nil {
			t.Fatal(err)
		}
		if p := create(t, s, "new"); p.Color != ColorOrange {
			t.Errorf("got %q, want orange", p.Color)
		}
	})

	t.Run("Kept through an update", func(t *testing.T) {
		s, _ := newTestStore(t)
		create(t, s, "first")
		p := create(t, s, "second")
		name := "renamed"
		if got, err := s.UpdateProject(ctx, p.ID, ProjectPatch{Name: &name}); err != nil || got.Color != p.Color {
			t.Errorf("after update %q, %v; want %q", got.Color, err, p.Color)
		}
	})

	t.Run("Projects before colours", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "todos.db")
		before := fstest.MapFS{}
		for _, name := range []string{"0001_initial.sql", "0002_today.sql"} {
			data, err := fs.ReadFile(embedded, "migrations/"+name)
			if err != nil {
				t.Fatal(err)
			}
			before[name] = &fstest.MapFile{Data: data}
		}
		old, err := open(ctx, path, before)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"Older", "Newer"} {
			if _, err := old.db.ExecContext(ctx, `INSERT INTO projects (name, name_key, created_at, updated_at) VALUES (?, ?, ?, ?)`,
				name, fold(name), "2026-10-14T09:00:00Z", "2026-10-14T09:00:00Z"); err != nil {
				t.Fatal(err)
			}
		}
		old.Close()
		s, err := Open(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		for name, want := range map[string]ProjectColor{"Older": ColorRose, "Newer": ColorOrange} {
			if p, err := s.ProjectByName(ctx, name); err != nil || p.Color != want {
				t.Errorf("%s is %q, %v; want %q", name, p.Color, err, want)
			}
		}
	})
}
