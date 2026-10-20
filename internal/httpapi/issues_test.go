package httpapi

import "testing"

func TestIssueRoutes(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.add(`{"title":"one"}`)
	a.add(`{"title":"two"}`)
	a.add(`{"title":"gone"}`)
	a.do("DELETE", "/api/issues/3", "")

	checkRoutes(t, a, []route{
		{"GET", "/api/issues" + q(`{"per_page":1}`), "", 200, func(t *testing.T, r reply) {
			if r.field("total").(float64) != 2 || len(r.field("items").([]any)) != 1 || r.field("per_page").(float64) != 1 {
				t.Errorf("page = %s", r.raw)
			}
		}},
		{"POST", "/api/issues", `{"title":"three","links":["https://github.com/acme/repo/pull/12"]}`, 201, func(t *testing.T, r reply) {
			if links := r.field("links").([]any); len(links) != 1 {
				t.Errorf("links = %v", links)
			}
		}},
		{"GET", "/api/issues/1", "", 200, nil},
		{"GET", "/api/issues/404", "", 404, nil},
		{"PATCH", "/api/issues/2", `{"priority":"high","reason":"asked"}`, 200, func(t *testing.T, r reply) {
			if r.field("priority") != "high" {
				t.Errorf("priority = %v", r.field("priority"))
			}
		}},
		{"DELETE", "/api/issues/2", "", 200, func(t *testing.T, r reply) {
			if r.field("deleted_at") == nil {
				t.Error("issue not deleted")
			}
		}},
		{"DELETE", "/api/issues/2", "", 409, nil},
		{"POST", "/api/issues/2/restore", "", 200, nil},
	})
}

func TestIssueScenarios(t *testing.T) {
	t.Parallel()
	a := newAPI(t)

	t.Run("adding an issue", func(t *testing.T) {
		r := a.do("POST", "/api/issues", `{"title":"  Write the plan ","priority":"high"}`)
		if r.status != 201 || r.field("title") != "Write the plan" || r.field("status") != "open" || r.field("priority") != "high" {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
		if r.field("parent_id") != nil || len(r.field("labels").([]any)) != 0 {
			t.Errorf("empty fields = %s", r.raw)
		}
	})

	t.Run("two filters", func(t *testing.T) {
		a.add(`{"title":"waiting high","status":"waiting","waiting_on":"QA","priority":"high"}`)
		a.add(`{"title":"waiting low","status":"waiting","waiting_on":"QA","priority":"low"}`)
		r := a.do("GET", "/api/issues"+q(`{"filters":[{"field":"status","operator":"is","value":"waiting"},{"field":"priority","operator":"is","value":"high"}]}`), "")
		items := r.field("items").([]any)
		if len(items) != 1 || items[0].(map[string]any)["title"] != "waiting high" {
			t.Errorf("items = %s", r.raw)
		}
	})

	t.Run("null status on creation", func(t *testing.T) {
		before := a.do("GET", "/api/history", "").field("total")
		r := a.do("POST", "/api/issues", `{"title":"x","status":null}`)
		if r.status != 400 || r.field("error.field") != "status" || r.field("error.message") != "status cannot be null; leave it out for the default." {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
		if after := a.do("GET", "/api/history", "").field("total"); after != before {
			t.Errorf("history total went from %v to %v", before, after)
		}
	})

	t.Run("purging an issue", func(t *testing.T) {
		id := a.add(`{"title":"doomed"}`)
		path := "/api/issues/" + itoa(id)
		a.do("DELETE", path, "")
		if r := a.do("POST", path+"/purge", ""); r.status != 204 || r.raw != "" {
			t.Errorf("purge = %d %q", r.status, r.raw)
		}
		if r := a.do("GET", path, ""); r.status != 404 {
			t.Errorf("after purge = %d", r.status)
		}
	})

	t.Run("clearing with null", func(t *testing.T) {
		parent := a.add(`{"title":"parent"}`)
		id := a.add(`{"title":"child","notes":"n","priority":"high","parent_id":` + itoa(parent) + `}`)
		r := a.do("PATCH", "/api/issues/"+itoa(id), `{"notes":null,"priority":null,"parent_id":null}`)
		if r.field("notes") != "" || r.field("priority") != "none" || r.field("parent_id") != nil || r.field("title") != "child" {
			t.Errorf("reply = %s", r.raw)
		}
	})

	t.Run("unsupported edit leaves the issue alone", func(t *testing.T) {
		id := a.add(`{"title":"original"}`)
		path := "/api/issues/" + itoa(id)
		if r := a.do("PATCH", path, `{"title":"changed","source":"x"}`); r.status != 400 || r.field("error.field") != "source" {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
		if r := a.do("GET", path, ""); r.field("title") != "original" {
			t.Errorf("title = %v", r.field("title"))
		}
		if r := a.do("GET", path+"/history", ""); r.field("total").(float64) != 1 {
			t.Errorf("history = %s", r.raw)
		}
	})

	t.Run("stale patch", func(t *testing.T) {
		id := a.add(`{"title":"read long ago"}`)
		path := "/api/issues/" + itoa(id)
		r := a.do("PATCH", path, `{"status":"done","if_updated_at":"2000-01-01T00:00:00Z"}`)
		if r.status != 409 || r.field("error.code") != "issue_stale" || r.field("error.field") != "if_updated_at" {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
		if r := a.do("GET", path, ""); r.field("status") != "open" {
			t.Errorf("status = %v", r.field("status"))
		}
		if r := a.do("GET", path+"/history", ""); r.field("total").(float64) != 1 {
			t.Errorf("history = %s", r.raw)
		}
	})

	t.Run("read time that is not a time", func(t *testing.T) {
		id := a.add(`{"title":"x"}`)
		for _, v := range []string{`"yesterday"`, `null`, `"2026-10-14T09:00:00"`} {
			r := a.do("PATCH", "/api/issues/"+itoa(id), `{"if_updated_at":`+v+`}`)
			if r.status != 400 || r.field("error.code") != "invalid" || r.field("error.field") != "if_updated_at" {
				t.Errorf("%s: reply = %d %s", v, r.status, r.raw)
			}
		}
	})
}
