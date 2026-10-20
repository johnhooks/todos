package httpapi

import (
	jsonv2 "encoding/json/v2"
	"strings"
	"testing"
)

func TestHistoryScenarios(t *testing.T) {
	t.Parallel()
	a := newAPI(t)

	t.Run("issue history through a view, and entry points", func(t *testing.T) {
		a.add(`{"title":"other"}`)
		id := a.add(`{"title":"x","via":"cli"}`)
		path := "/api/issues/" + itoa(id)
		a.do("PATCH", path, `{"priority":"high","reason":"shipped"}`)
		r := a.do("GET", path+"/history"+q(`{"sort":{"field":"at","direction":"desc"},"per_page":1}`), "")
		items := r.field("items").([]any)
		if r.field("total").(float64) != 2 || r.field("total_pages").(float64) != 2 || len(items) != 1 {
			t.Fatalf("page = %s", r.raw)
		}
		newest := items[0].(map[string]any)
		if newest["op"] != "update_issue" || newest["via"] != "api" || newest["reason"] != "shipped" {
			t.Errorf("newest = %v", newest)
		}
		all := a.do("GET", path+"/history", "").field("items").([]any)
		if first := all[0].(map[string]any); first["via"] != "cli" {
			t.Errorf("first via = %v", first["via"])
		}
	})
}

func TestHistoryViewReplay(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	id := a.add(`{"title":"x"}`)
	path := "/api/issues/" + itoa(id)
	a.do("PATCH", path, `{"notes":"changed"}`)
	other := a.add(`{"title":"other"}`)
	for _, n := range []int{0, 99, 100} {
		t.Run(itoa(int64(n))+" filters", func(t *testing.T) {
			filters := make([]string, n)
			for i := range filters {
				filters[i] = `{"field":"issue_id","operator":"is","value":` + itoa(id) + `}`
			}
			view := `{"per_page":1,"filters":[` + strings.Join(filters, ",") + `]}`
			first := a.do("GET", path+"/history"+q(view), "")
			if first.status != 200 {
				t.Fatalf("first: %d %s", first.status, first.raw)
			}
			applied := first.field("view").(map[string]any)
			count := len(applied["filters"].([]any))
			applied["page"] = 2
			raw, err := jsonv2.Marshal(applied)
			if err != nil {
				t.Fatal(err)
			}
			next := a.do("GET", path+"/history"+q(string(raw)), "")
			if next.status != 200 {
				t.Fatalf("replay: %d %s", next.status, next.raw)
			}
			if got := len(next.field("view").(map[string]any)["filters"].([]any)); got != count {
				t.Errorf("filter count grew from %d to %d", count, got)
			}
			if next.field("total") != float64(2) || len(next.field("items").([]any)) != 1 {
				t.Errorf("page=%s", next.raw)
			}
		})
	}
	// A conflicting caller filter remains an intersection, never replaces the path constraint.
	r := a.do("GET", path+"/history"+q(`{"filters":[{"field":"issue_id","operator":"is","value":`+itoa(other)+`}]}`), "")
	if r.status != 200 || r.field("total") != float64(0) {
		t.Errorf("conflicting filter escaped scope: %s", r.raw)
	}
}
