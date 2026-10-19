package httpapi

import "testing"

func TestHistoryScenarios(t *testing.T) {
	t.Parallel()
	a := newAPI(t)

	t.Run("issue history through a view, and entry points", func(t *testing.T) {
		a.add(`{"title":"other"}`)
		id := a.add(`{"title":"x","via":"cli"}`)
		path := "/api/issues/" + itoa(id)
		a.do("PATCH", path, `{"priority":"high","reason":"shipped"}`)
		r := a.do("GET", path+"/history"+q(`{"sort":{"field":"at","direction":"desc"},"perPage":1}`), "")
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
