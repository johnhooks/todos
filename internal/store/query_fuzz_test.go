package store

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math/big"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"todos/internal/errs"
	"todos/internal/logging"
	"todos/internal/query"
)

// fuzzStore opens a store with a little of everything a view can reach:
// sub-issues, a project and a deleted one, labels, links, relations,
// comments, snoozed and closed issues, and history.
func fuzzStore(f *testing.F) *Store {
	f.Helper()
	ctx := logging.ContextWithLogger(context.Background(), slog.New(slog.DiscardHandler))
	s, err := Open(ctx, filepath.Join(f.TempDir(), "todos.db"))
	if err != nil {
		f.Fatal(err)
	}
	f.Cleanup(func() { s.Close() })
	c := &clock{t: time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC)}
	s.now = c.now

	must := func(err error) {
		f.Helper()
		if err != nil {
			f.Fatal(err)
		}
	}
	add := func(in NewIssue) Issue {
		f.Helper()
		is, err := s.AddIssue(ctx, in)
		must(err)
		c.advance(time.Minute)
		return is
	}
	billing, err := s.CreateProject(ctx, NewProject{Name: "Billing", TargetOn: "2026-11-01"})
	must(err)
	gone, err := s.CreateProject(ctx, NewProject{Name: "Gone"})
	must(err)
	parent := add(NewIssue{Title: "Rebase the branch", Priority: PriorityHigh, ProjectID: &billing.ID, DueOn: "2026-10-20"})
	child := add(NewIssue{Title: "Write tests", ParentID: parent.ID, OwedTo: "Sam"})
	add(NewIssue{Title: "Wait on review", Status: StatusWaiting, WaitingOn: "QA", Notes: "see acme/repo#12"})
	add(NewIssue{Title: "Later", SnoozedUntil: "2026-12-01", Priority: PriorityLow})
	done := add(NewIssue{Title: "Shipped", Priority: PriorityUrgent})
	_, err = s.UpdateIssue(ctx, done.ID, IssuePatch{Status: ptr(StatusDone)})
	must(err)
	dup := add(NewIssue{Title: "Rebase again"})
	must(s.AddLabel(ctx, parent.ID, "review"))
	must(s.AddLabel(ctx, child.ID, "review"))
	must(s.AddLabel(ctx, child.ID, "billing"))
	_, err = s.AddLink(ctx, parent.ID, "https://github.com/acme/repo/pull/12")
	must(err)
	_, err = s.AddComment(ctx, parent.ID, "first")
	must(err)
	must(s.AddRelation(ctx, parent.ID, RelationBlocks, child.ID))
	must(s.AddRelation(ctx, dup.ID, RelationDuplicateOf, parent.ID))
	// Accented names, so folding in search, person, labels and sorts is reached.
	equipe, err := s.CreateProject(ctx, NewProject{Name: "Équipe Paris"})
	must(err)
	cafe := add(NewIssue{Title: "Café meeting", OwedTo: "Zoë", ProjectID: &equipe.ID})
	must(s.AddLabel(ctx, cafe.ID, "Über"))
	trash := add(NewIssue{Title: "Mistake", ProjectID: &gone.ID})
	must(s.DeleteIssue(ctx, trash.ID))
	must(s.DeleteProject(ctx, gone.ID))
	return s
}

// decodeView reads a view the way the CLI's --view does.
func decodeView(raw string) (query.View, bool) {
	v, err := query.ParseView([]byte(raw))
	return v, err == nil
}

// rejected reports whether err is a rejection a caller can act on: invalid
// naming the part of the view at fault, or for history a missing record.
func rejected(err error, notFound bool) bool {
	return (errors.Is(err, errs.Invalid) && errs.FieldOf(err) != "") || (notFound && errors.Is(err, errs.NotFound))
}

// limitSeeds are views at and just past each limit, built as values so the
// seeds stay exact.
func limitSeeds() []string {
	repeat := func(f query.Filter, n int) []query.Filter {
		out := make([]query.Filter, n)
		for i := range out {
			out[i] = f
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
	open := query.Is("status", "open")
	var out []string
	for _, v := range []query.View{
		{Filters: repeat(open, query.MaxFilters)},
		{Filters: repeat(open, query.MaxFilters+1)},
		{Filters: []query.Filter{query.IsAny("project_id", ids(query.MaxFilterValues))}},
		{Filters: []query.Filter{query.IsAny("project_id", ids(query.MaxFilterValues+1))}},
		{Filters: repeat(query.IsAny("parent_id", ids(query.MaxFilterValues)), query.MaxValues/query.MaxFilterValues+1)},
		{Search: strings.Repeat("é", query.MaxSearch)},
		{Search: strings.Repeat("é", query.MaxSearch+1)},
		{Search: "a\x00b"},
	} {
		b, err := json.Marshal(v)
		if err != nil {
			panic(err)
		}
		out = append(out, string(b))
	}
	return out
}

type lister struct {
	name     string
	notFound bool // whether naming a missing record is a not-found error
	list     func(ctx context.Context, v query.View) ([]int64, query.Page[struct{}], error)
}

func listers(s *Store) []lister {
	strip := func(total, page, perPage, pages int, v query.View) query.Page[struct{}] {
		return query.Page[struct{}]{Total: total, Page: page, PerPage: perPage, TotalPages: pages, View: v}
	}
	return []lister{
		{name: "issues", list: func(ctx context.Context, v query.View) ([]int64, query.Page[struct{}], error) {
			p, err := s.ListIssues(ctx, v)
			return ids(p.Items), strip(p.Total, p.Page, p.PerPage, p.TotalPages, p.View), err
		}},
		{name: "projects", list: func(ctx context.Context, v query.View) ([]int64, query.Page[struct{}], error) {
			p, err := s.ListProjects(ctx, v)
			out := make([]int64, len(p.Items))
			for i, x := range p.Items {
				out[i] = x.ID
			}
			return out, strip(p.Total, p.Page, p.PerPage, p.TotalPages, p.View), err
		}},
		{name: "history", notFound: true, list: func(ctx context.Context, v query.View) ([]int64, query.Page[struct{}], error) {
			p, err := s.History(ctx, v)
			out := make([]int64, len(p.Items))
			for i, x := range p.Items {
				out[i] = x.ID
			}
			return out, strip(p.Total, p.Page, p.PerPage, p.TotalPages, p.View), err
		}},
	}
}

// wantPages is the page count NewPage should give, worked out without
// overflow so a huge perPage cannot hide a wrong answer.
func wantPages(total, perPage int) int64 {
	switch {
	case total == 0:
		return 0
	case perPage == 0:
		return 1
	}
	n := new(big.Int).Add(big.NewInt(int64(total)), big.NewInt(int64(perPage)-1))
	return n.Div(n, big.NewInt(int64(perPage))).Int64()
}

// FuzzViews feeds arbitrary JSON views to every list. A view is user input
// on the command line and, later, from MCP, so no view may break the SQL
// the compiler builds, and the page it returns must agree with itself.
func FuzzViews(f *testing.F) {
	for _, s := range []string{
		`{}`,
		`{"search":"rebase"}`,
		`{"search":"%_\\"}`,
		`{"filters":[{"field":"status","operator":"isAny","value":["open","done"]}]}`,
		`{"filters":[{"field":"priority","operator":"isNone","value":["none"]}],"sort":{"field":"due_on","direction":"desc"}}`,
		`{"filters":[{"field":"labels","operator":"isAll","value":["review","billing"]}]}`,
		`{"filters":[{"field":"person","operator":"is","value":"qa"}]}`,
		`{"filters":[{"field":"link","operator":"is","value":"https://github.com/acme/repo/pull/12/files"}]}`,
		`{"filters":[{"field":"due_on","operator":"is","value":null}]}`,
		`{"filters":[{"field":"closed_at","operator":"on","value":"2026-10-14"}]}`,
		`{"filters":[{"field":"created_at","operator":"after","value":"2026-10-14T09:03:00Z"}]}`,
		`{"filters":[{"field":"deleted","operator":"is","value":true}]}`,
		`{"filters":[{"field":"blocked","operator":"is","value":true}]}`,
		`{"filters":[{"field":"parent_id","operator":"isAny","value":[1,2]}]}`,
		`{"filters":[{"field":"project_id","operator":"isNot","value":null}]}`,
		`{"filters":[{"field":"snoozed","operator":"isAny","value":[true,false]}]}`,
		`{"filters":[{"field":"issue_id","operator":"is","value":1}]}`,
		`{"filters":[{"field":"project_id","operator":"is","value":2}]}`,
		`{"filters":[{"field":"at","operator":"onInc","value":"2026-10-14"}]}`,
		`{"filters":[{"field":"target_on","operator":"before","value":"2026-12-01"}]}`,
		`{"sort":{"field":"title","direction":"asc"},"page":2,"perPage":2}`,
		`{"page":3,"perPage":1}`,
		`{"page":-1}`,
		// Paging that cannot be counted, keys in the wrong case or given
		// twice, a string id, and accented text to fold.
		`{"page":9223372036854775807,"perPage":2}`,
		`{"page":2,"perPage":9223372036854775807}`,
		`{"perPage":9223372036854775807}`,
		`{"PERPAGE":1}`,
		`{"perPage":2,"perPage":3}`,
		`{"filters":[{"field":"project_id","operator":"is","value":"1"}]}`,
		`{"filters":[{"field":"person","operator":"is","value":5}]}`,
		`{"search":"CAFÉ"}`,
		`{"filters":[{"field":"person","operator":"is","value":"ZOË"}]}`,
		`{"filters":[{"field":"labels","operator":"isAll","value":["über"]}],"sort":{"field":"title","direction":"desc"}}`,
		`{"search":"équipe","sort":{"field":"name","direction":"asc"}}`,
	} {
		f.Add(s)
	}
	for _, s := range limitSeeds() {
		f.Add(s)
	}
	s := fuzzStore(f)
	ctx := logging.ContextWithLogger(context.Background(), slog.New(slog.DiscardHandler))
	all := listers(s)

	f.Fuzz(func(t *testing.T, raw string) {
		v, err := query.ParseView([]byte(raw))
		if err != nil {
			if !rejected(err, false) {
				t.Fatalf("ParseView(%q): %v (code %s, field %q), want invalid naming a key", raw, err, errs.CodeOf(err), errs.FieldOf(err))
			}
			return
		}
		for _, l := range all {
			got, page, err := l.list(ctx, v)
			if err != nil {
				if rejected(err, l.notFound) {
					continue
				}
				t.Fatalf("%s %s: unexpected error %v (code %s)", l.name, raw, err, errs.CodeOf(err))
			}
			if len(got) > page.Total {
				t.Fatalf("%s %s: %d items but total %d", l.name, raw, len(got), page.Total)
			}
			if page.PerPage > 0 && len(got) > page.PerPage {
				t.Fatalf("%s %s: %d items but perPage %d", l.name, raw, len(got), page.PerPage)
			}
			if page.Page < 1 {
				t.Fatalf("%s %s: page %d is below 1", l.name, raw, page.Page)
			}
			if want := wantPages(page.Total, page.PerPage); int64(page.TotalPages) != want {
				t.Fatalf("%s %s: total pages %d, want %d for total %d and perPage %d", l.name, raw, page.TotalPages, want, page.Total, page.PerPage)
			}
			if int64(page.Page) > int64(page.TotalPages) && len(got) != 0 {
				t.Fatalf("%s %s: page %d of %d holds %d items, want none past the end", l.name, raw, page.Page, page.TotalPages, len(got))
			}

			// Every match on one page must agree with the page's total.
			whole := v
			whole.Page, whole.PerPage = 0, 0
			allIDs, allPage, err := l.list(ctx, whole)
			if err != nil {
				t.Fatalf("%s %s: the same view unpaged fails: %v", l.name, raw, err)
			}
			if allPage.Total != page.Total || len(allIDs) != allPage.Total {
				t.Fatalf("%s %s: paged total %d, unpaged total %d with %d items", l.name, raw, page.Total, allPage.Total, len(allIDs))
			}
			if len(got) > 0 && page.PerPage > 0 {
				start := (int64(page.Page) - 1) * int64(page.PerPage)
				if start < int64(len(allIDs)) && !slices.Equal(got, allIDs[start:min(start+int64(page.PerPage), int64(len(allIDs)))]) {
					t.Fatalf("%s %s: page %d is %v, but that slice of the unpaged list is %v", l.name, raw, page.Page, got, allIDs)
				}
			}

			// The applied view is shown to users to pass back with --view, so
			// it must read back as the same view and give the same page.
			b, err := json.Marshal(page.View)
			if err != nil {
				t.Fatalf("%s %s: applied view does not marshal: %v", l.name, raw, err)
			}
			back, ok := decodeView(string(b))
			if !ok {
				t.Fatalf("%s %s: applied view %s does not decode", l.name, raw, b)
			}
			again, againPage, err := l.list(ctx, back)
			if err != nil {
				t.Fatalf("%s %s: applied view %s fails: %v", l.name, raw, b, err)
			}
			if !slices.Equal(again, got) || againPage.Total != page.Total {
				t.Fatalf("%s %s: applied view %s gives %v of %d, first read %v of %d", l.name, raw, b, again, againPage.Total, got, page.Total)
			}
			b2, _ := json.Marshal(againPage.View)
			if string(b2) != string(b) {
				t.Fatalf("%s %s: applied view changes on a second pass: %s then %s", l.name, raw, b, b2)
			}
		}
	})
}

var (
	fuzzFields = []string{"status", "priority", "project_id", "parent_id", "labels", "person", "link", "due_on",
		"created_at", "updated_at", "closed_at", "snoozed", "blocked", "deleted", "target_on", "issue_id", "at",
		"name", "title", "id", ""}
	fuzzOps = []query.Operator{query.OpIs, query.OpIsNot, query.OpIsAny, query.OpIsNone, query.OpIsAll,
		query.OpBefore, query.OpAfter, query.OpBeforeInc, query.OpAfterInc, query.OpOn, "", "IS"}
	fuzzSorts = []string{"priority", "due_on", "created_at", "updated_at", "closed_at", "title", "id", "name",
		"target_on", "at", "labels", ""}
)

// fuzzValue reads val as JSON when it is JSON, so the fuzzer reaches lists,
// numbers, booleans and null as well as strings.
func fuzzValue(val string) any {
	dec := json.NewDecoder(strings.NewReader(val))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err == nil && !dec.More() {
		return v
	}
	return val
}

// FuzzViewParts builds views from real field, operator and sort names, which
// raw JSON mutation rarely reaches, and holds them to FuzzViews' checks.
func FuzzViewParts(f *testing.F) {
	f.Add(uint8(0), uint8(2), `["open","done"]`, uint8(13), uint8(0), `true`, uint8(0), false, int16(0), int16(0), "")
	f.Add(uint8(7), uint8(9), `"2026-10-20"`, uint8(4), uint8(4), `["review"]`, uint8(3), true, int16(2), int16(1), "re")
	f.Add(uint8(16), uint8(10), `"2026-10-14"`, uint8(15), uint8(0), `1`, uint8(9), false, int16(1), int16(5), "")
	f.Add(uint8(14), uint8(5), `"2026-12-01T00:00:00+02:00"`, uint8(11), uint8(2), `[true]`, uint8(8), true, int16(0), int16(2), "%")
	f.Add(uint8(5), uint8(0), `"ZOË"`, uint8(4), uint8(3), `["über"]`, uint8(5), true, int16(1), int16(1), "CAFÉ")
	s := fuzzStore(f)
	ctx := logging.ContextWithLogger(context.Background(), slog.New(slog.DiscardHandler))
	all := listers(s)

	f.Fuzz(func(t *testing.T, f1, o1 uint8, v1 string, f2, o2 uint8, v2 string, si uint8, desc bool, page, perPage int16, search string) {
		v := query.View{Search: search, Page: int(page), PerPage: int(perPage)}
		v.Filters = []query.Filter{
			{Field: fuzzFields[int(f1)%len(fuzzFields)], Operator: fuzzOps[int(o1)%len(fuzzOps)], Value: fuzzValue(v1)},
			{Field: fuzzFields[int(f2)%len(fuzzFields)], Operator: fuzzOps[int(o2)%len(fuzzOps)], Value: fuzzValue(v2)},
		}
		if sort := fuzzSorts[int(si)%len(fuzzSorts)]; sort != "" {
			v.Sort = &query.Sort{Field: sort, Direction: query.Asc}
			if desc {
				v.Sort.Direction = query.Desc
			}
		}
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range all {
			got, page, err := l.list(ctx, v)
			if err != nil {
				if rejected(err, l.notFound) {
					continue
				}
				t.Fatalf("%s %s: unexpected error %v (code %s)", l.name, raw, err, errs.CodeOf(err))
			}
			if len(got) > page.Total || (page.PerPage > 0 && len(got) > page.PerPage) {
				t.Fatalf("%s %s: %d items for total %d and perPage %d", l.name, raw, len(got), page.Total, page.PerPage)
			}
			if want := wantPages(page.Total, page.PerPage); int64(page.TotalPages) != want {
				t.Fatalf("%s %s: total pages %d, want %d", l.name, raw, page.TotalPages, want)
			}
			if page.Page > page.TotalPages && len(got) != 0 {
				t.Fatalf("%s %s: page %d of %d holds %d items", l.name, raw, page.Page, page.TotalPages, len(got))
			}
			whole := v
			whole.Page, whole.PerPage = 0, 0
			allIDs, allPage, err := l.list(ctx, whole)
			if err != nil || allPage.Total != page.Total || len(allIDs) != allPage.Total {
				t.Fatalf("%s %s: unpaged gives %d items of %d, %v; paged total %d", l.name, raw, len(allIDs), allPage.Total, err, page.Total)
			}
			b, _ := json.Marshal(page.View)
			back, ok := decodeView(string(b))
			if !ok {
				t.Fatalf("%s %s: applied view %s does not decode", l.name, raw, b)
			}
			again, againPage, err := l.list(ctx, back)
			if err != nil || !slices.Equal(again, got) || againPage.Total != page.Total {
				t.Fatalf("%s %s: applied view %s gives %v of %d, %v; first read %v of %d", l.name, raw, b, again, againPage.Total, err, got, page.Total)
			}
		}
	})
}
