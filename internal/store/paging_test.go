package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"todos/internal/errs"
	"todos/internal/query"
)

// fill copies row id 1 of table n-1 times in one statement, as the
// generate_series SQLite lacks.
func fill(t *testing.T, s *Store, n int, insert string) {
	t.Helper()
	q := `WITH RECURSIVE n(i) AS (SELECT 2 UNION ALL SELECT i + 1 FROM n WHERE i < ?) ` + insert
	if _, err := s.db.ExecContext(context.Background(), q, n); err != nil {
		t.Fatal(err)
	}
}

func TestLargePage(t *testing.T) {
	t.Parallel()
	if testing.Short() || raceEnabled {
		t.Skip("inserts 40,000 issues")
	}
	ctx := context.Background()
	const n = 40000
	s, _ := newTestStore(t)
	mustAdd(t, s, NewIssue{Title: "issue"})
	fill(t, s, n, `INSERT INTO issues (title, status, priority, source, created_at, updated_at)
		SELECT title, status, priority, source, created_at, updated_at FROM issues, n WHERE id = 1`)
	if err := s.AddLabel(ctx, n, "review"); err != nil {
		t.Fatal(err)
	}
	if err := s.AddRelation(ctx, 1, RelationBlocks, n); err != nil {
		t.Fatal(err)
	}

	p, err := s.ListIssues(ctx, query.View{Sort: &query.Sort{Field: "id", Direction: query.Asc}})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Items) != n || p.Total != n || p.TotalPages != 1 {
		t.Fatalf("items %d total %d pages %d, want %d, %d and 1", len(p.Items), p.Total, p.TotalPages, n, n)
	}
	last := p.Items[n-1]
	if last.ID != n || fmt.Sprint(last.Labels) != "[review]" || fmt.Sprint(last.BlockedBy) != "[1]" {
		t.Errorf("last issue = %d labels %v blocked by %v, want %d labelled review and blocked by 1", last.ID, last.Labels, last.BlockedBy, n)
	}
}

func TestLargeHistoryPage(t *testing.T) {
	t.Parallel()
	if testing.Short() || raceEnabled {
		t.Skip("inserts 33,000 changesets")
	}
	ctx := context.Background()
	const n = 33000 // past SQLite's 32,766 bound variables
	s, _ := newTestStore(t)
	is := mustAdd(t, s, NewIssue{Title: "issue"})
	fill(t, s, n, `INSERT INTO changesets (at, op, via) SELECT at, op, via FROM changesets, n WHERE id = 1`)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO changes (changeset_id, kind, issue_id, fields)
		SELECT s.id, c.kind, c.issue_id, c.fields FROM changesets s, changes c WHERE s.id > 1 AND c.id = 1`); err != nil {
		t.Fatal(err)
	}

	p, err := s.History(ctx, query.View{Filters: []query.Filter{query.Is("issue_id", is.ID)}})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Items) != n || p.Total != n {
		t.Fatalf("changesets %d total %d, want %d", len(p.Items), p.Total, n)
	}
	for i, cs := range p.Items {
		if len(cs.Changes) != 1 {
			t.Fatalf("changeset %d has %d changes, want 1", cs.ID, len(cs.Changes))
		}
		// The default sort is oldest first, so batches joined out of order
		// would show here.
		if i > 0 && cs.ID < p.Items[i-1].ID {
			t.Fatalf("changeset %d follows %d, want oldest first", cs.ID, p.Items[i-1].ID)
		}
	}
}

func TestIssueViewLimits(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	is := mustAdd(t, s, NewIssue{Title: strings.Repeat("é", query.MaxSearch)})
	for _, l := range []string{"l0", "l1"} {
		if err := s.AddLabel(ctx, is.ID, l); err != nil {
			t.Fatal(err)
		}
	}
	labels := func(n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = fmt.Sprintf("l%d", i)
		}
		return out
	}
	ids := func(n int) []int64 {
		out := make([]int64, n)
		for i := range out {
			out[i] = int64(i + 1)
		}
		return out
	}
	repeat := func(f query.Filter, n int) []query.Filter {
		out := make([]query.Filter, n)
		for i := range out {
			out[i] = f
		}
		return out
	}
	open := query.Is("status", "open")
	atLimits := func(search string, nFilters, nLabels int) query.View {
		return query.View{Search: search, Filters: append(repeat(open, nFilters-1), query.IsAll("labels", labels(nLabels)))}
	}
	search := strings.Repeat("é", query.MaxSearch)

	tests := []struct {
		name    string
		view    query.View
		want    int
		wantErr error
	}{
		// Only l0 and l1 exist, so isAll over 500 matches nothing; isAll
		// over the two that exist shows the long chain still matches.
		{name: "at the limits", view: atLimits(search, query.MaxFilters, query.MaxFilterValues), want: 0},
		{name: "at the filter and search limits, matching", view: atLimits(search, query.MaxFilters, 2), want: 1},
		{name: "every value the view may hold", view: query.View{Filters: repeat(query.IsAny("parent_id", ids(query.MaxFilterValues)), query.MaxValues/query.MaxFilterValues)}, want: 0},
		{name: "error on one filter too many", view: atLimits(search, query.MaxFilters+1, 2), wantErr: errs.Invalid},
		{name: "error on one label too many", view: atLimits(search, query.MaxFilters, query.MaxFilterValues+1), wantErr: errs.Invalid},
		{name: "error on one character too many", view: atLimits(search+"é", query.MaxFilters, 2), wantErr: errs.Invalid},
		{name: "error on one value too many in all", view: query.View{Filters: append(repeat(query.IsAny("parent_id", ids(query.MaxFilterValues)), query.MaxValues/query.MaxFilterValues), query.Is("parent_id", int64(1)))}, wantErr: errs.Invalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := s.ListIssues(ctx, tt.view)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v (code %s), want %v", err, errs.CodeOf(err), tt.wantErr)
			}
			if err == nil && len(p.Items) != tt.want {
				t.Errorf("items = %d, want %d", len(p.Items), tt.want)
			}
		})
	}
}

func TestPageTooFarToCount(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	for range 3 {
		mustAdd(t, s, NewIssue{Title: "x"})
	}
	tests := []struct {
		name               string
		view               query.View
		wantItems, wantPgs int
	}{
		{name: "page too far to count", view: query.View{Page: 9223372036854775807, PerPage: 2}, wantItems: 0, wantPgs: 2},
		{name: "huge perPage", view: query.View{PerPage: 9223372036854775807}, wantItems: 3, wantPgs: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := s.ListIssues(ctx, tt.view)
			if err != nil {
				t.Fatal(err)
			}
			if len(p.Items) != tt.wantItems || p.Total != 3 || p.TotalPages != tt.wantPgs {
				t.Errorf("items %d total %d pages %d, want %d, 3 and %d", len(p.Items), p.Total, p.TotalPages, tt.wantItems, tt.wantPgs)
			}
		})
	}
}

func TestAppliedViewAtTheLimitsPassedBack(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	mustAdd(t, s, NewIssue{Title: "open"})
	mustProject(t, s, "Billing")
	repeat := func(f query.Filter) []query.Filter {
		out := make([]query.Filter, query.MaxFilters)
		for i := range out {
			out[i] = f
		}
		return out
	}
	for _, tt := range []struct {
		name string
		list func(query.View) (int, query.View, error)
		f    query.Filter
	}{
		{name: "issues", f: query.Is("status", "open"), list: func(v query.View) (int, query.View, error) {
			p, err := s.ListIssues(ctx, v)
			return len(p.Items), p.View, err
		}},
		{name: "projects", f: query.Is("status", "active"), list: func(v query.View) (int, query.View, error) {
			p, err := s.ListProjects(ctx, v)
			return len(p.Items), p.View, err
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			n, applied, err := tt.list(query.View{Filters: repeat(tt.f)})
			if err != nil {
				t.Fatal(err)
			}
			b, err := json.Marshal(applied)
			if err != nil {
				t.Fatal(err)
			}
			back, err := query.ParseView(b)
			if err != nil {
				t.Fatal(err)
			}
			if len(back.Filters) <= query.MaxFilters {
				t.Fatalf("applied view holds %d filters, want the defaults added", len(back.Filters))
			}
			again, _, err := tt.list(back)
			if err != nil || again != n {
				t.Errorf("passed back: %d items, %v; want %d", again, err, n)
			}
			_, _, err = tt.list(query.View{Filters: append(back.Filters, back.Filters[len(back.Filters)-1])})
			if !errors.Is(err, errs.Invalid) || errs.FieldOf(err) != "filters" {
				t.Errorf("a second copy of a default: %v, want invalid naming filters", err)
			}
		})
	}
}
