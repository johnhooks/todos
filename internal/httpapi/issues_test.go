package httpapi

import (
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"
)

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

	t.Run("Adding an issue", func(t *testing.T) {
		r := a.do("POST", "/api/issues", `{"title":"  Write the plan ","priority":"high"}`)
		if r.status != 201 || r.field("title") != "Write the plan" || r.field("status") != "open" || r.field("priority") != "high" {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
		if r.field("parent_id") != nil {
			t.Errorf("parent_id = %v", r.field("parent_id"))
		}
		for _, key := range []string{"labels", "waiting_on", "owed_to"} {
			if v, ok := r.field(key).([]any); !ok || len(v) != 0 {
				t.Errorf("%s = %v, want an empty array", key, r.field(key))
			}
		}
		if r.field("comment_count") != float64(0) {
			t.Errorf("comment_count = %v, want 0", r.field("comment_count"))
		}
		if r.field("today_since") != "" {
			t.Errorf("today_since = %v, want an empty string", r.field("today_since"))
		}
	})

	t.Run("Picking with a patch", func(t *testing.T) {
		id := itoa(a.add(`{"title":"Reply on ABC-123"}`))
		before := time.Now()
		r := a.do("PATCH", "/api/issues/"+id, `{"today":true}`)
		if day, _ := r.field("today_since").(string); r.status != 200 || !slices.Contains(spanDays(before), day) {
			t.Errorf("reply = %d %s, want today_since today", r.status, r.raw)
		}
	})

	t.Run("Null for today", func(t *testing.T) {
		id := itoa(a.add(`{"title":"Reply on ABC-123"}`))
		before := a.do("GET", "/api/history", "").field("total")
		for _, tt := range []struct{ method, path, body, field string }{
			{"PATCH", "/api/issues/" + id, `{"today":null}`, "today"},
			{"POST", "/api/issues", `{"title":"Send the notes","today":null}`, "today"},
		} {
			r := a.do(tt.method, tt.path, tt.body)
			if r.status != 400 || r.field("error.code") != "invalid" || r.field("error.field") != tt.field {
				t.Errorf("%s %s = %d %s, want invalid naming %s", tt.method, tt.body, r.status, r.raw, tt.field)
			}
		}
		if after := a.do("GET", "/api/history", "").field("total"); after != before {
			t.Errorf("history total %v, then %v; want no write", before, after)
		}
	})

	qa := a.person("QA")

	t.Run("People by id", func(t *testing.T) {
		sam := a.person("Sam Lee")
		r := a.do("POST", "/api/issues", `{"title":"Review acme/repo#12","status":"waiting","waiting_on":[`+itoa(sam)+`]}`)
		want := []any{map[string]any{"id": float64(sam), "name": "Sam Lee"}}
		if r.status != 201 || !reflect.DeepEqual(r.field("waiting_on"), want) {
			t.Errorf("reply = %d %s, want waiting_on %v", r.status, r.raw, want)
		}
	})

	t.Run("Person by name in a body", func(t *testing.T) {
		before := a.do("GET", "/api/history", "").field("total")
		r := a.do("POST", "/api/issues", `{"title":"Send the notes","owed_to":["Sam Lee"]}`)
		if r.status != 400 || r.field("error.code") != "invalid" || r.field("error.field") != "owed_to" {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
		if after := a.do("GET", "/api/history", "").field("total"); after != before {
			t.Errorf("history total went from %v to %v", before, after)
		}
	})

	t.Run("two filters", func(t *testing.T) {
		a.add(`{"title":"waiting high","status":"waiting","waiting_on":[` + itoa(qa) + `],"priority":"high"}`)
		a.add(`{"title":"waiting low","status":"waiting","waiting_on":[` + itoa(qa) + `],"priority":"low"}`)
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
		r := a.do("PATCH", path, `{"status":"done","if_revision":9000}`)
		if r.status != 409 || r.field("error.code") != "issue_stale" || r.field("error.field") != "if_revision" {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
		if r := a.do("GET", path, ""); r.field("status") != "open" {
			t.Errorf("status = %v", r.field("status"))
		}
		if r := a.do("GET", path+"/history", ""); r.field("total").(float64) != 1 {
			t.Errorf("history = %s", r.raw)
		}
	})

	t.Run("Patch with a comment", func(t *testing.T) {
		id := a.add(`{"title":"release"}`)
		r := a.do("PATCH", "/api/issues/"+itoa(id), `{"status":"done","comment":"Shipped in 2.7.0","reason":"released"}`)
		comments, _ := r.field("comments").([]any)
		if r.status != 200 || r.field("status") != "done" || len(comments) != 1 {
			t.Fatalf("reply = %d %s", r.status, r.raw)
		}
		c := reply{body: comments[0].(map[string]any)}
		if c.field("body") != "Shipped in 2.7.0" || c.field("change.reason") != "released" || c.field("via") != "api" {
			t.Errorf("comment = %v, want the body with a change whose reason is released", comments[0])
		}
	})

	t.Run("Comment when adding", func(t *testing.T) {
		before := a.do("GET", "/api/issues", "").field("total")
		r := a.do("POST", "/api/issues", `{"title":"a","comment":"b"}`)
		if r.status != 400 || r.field("error.code") != "invalid" || r.field("error.field") != "comment" {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
		if after := a.do("GET", "/api/issues", "").field("total"); after != before {
			t.Errorf("issues %v -> %v, want nothing added", before, after)
		}
	})

	t.Run("null comment", func(t *testing.T) {
		id := a.add(`{"title":"a"}`)
		r := a.do("PATCH", "/api/issues/"+itoa(id), `{"comment":null}`)
		if r.status != 400 || r.field("error.code") != "invalid" || r.field("error.field") != "comment" {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
	})

	t.Run("Labels on add", func(t *testing.T) {
		r := a.do("POST", "/api/issues", `{"title":"Review acme/repo#12","labels":["review"]}`)
		if r.status != 201 || !reflect.DeepEqual(r.field("labels"), []any{"review"}) {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
	})

	t.Run("Labels on patch", func(t *testing.T) {
		id := a.add(`{"title":"a","labels":["review"]}`)
		path := "/api/issues/" + itoa(id)
		rev := a.do("GET", path, "").field("revision")
		r := a.do("PATCH", path, `{"add_labels":["billing"],"remove_labels":["review"],"if_revision":`+strconv.Itoa(int(rev.(float64)))+`}`)
		if r.status != 200 || !reflect.DeepEqual(r.field("labels"), []any{"billing"}) || r.field("revision") != rev.(float64)+1 {
			t.Errorf("reply = %d %s, want billing only and the next revision", r.status, r.raw)
		}
	})

	t.Run("Not an array", func(t *testing.T) {
		for body, field := range map[string]string{
			`{"title":"a","labels":"review"}`: "labels",
			`{"title":"a","labels":null}`:     "labels",
		} {
			r := a.do("POST", "/api/issues", body)
			if r.status != 400 || r.field("error.code") != "invalid" || r.field("error.field") != field {
				t.Errorf("%s: reply = %d %s", body, r.status, r.raw)
			}
		}
		id := a.add(`{"title":"a"}`)
		r := a.do("PATCH", "/api/issues/"+itoa(id), `{"remove_labels":null}`)
		if r.status != 400 || r.field("error.field") != "remove_labels" {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
	})

	t.Run("Wrong route", func(t *testing.T) {
		project := a.do("POST", "/api/projects", `{"name":"P"}`)
		r := a.do("PATCH", "/api/projects/"+itoa(int64(project.field("id").(float64))), `{"add_labels":["review"]}`)
		if r.status != 400 || r.field("error.code") != "invalid" || r.field("error.field") != "add_labels" {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
	})
}

// spanDays lists the local dates from before to now: one, or two when the
// clock crossed midnight in between, so a test of the day a write records
// cannot fail on the stroke of it.
func spanDays(before time.Time) []string {
	days := []string{before.Format(time.DateOnly)}
	if now := time.Now().Format(time.DateOnly); now != days[0] {
		days = append(days, now)
	}
	return days
}

// Invalid revision on the wire; Legacy precondition rejected.
func TestRevisionArguments(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	id := a.add(`{"title":"issue"}`)
	person := a.do("POST", "/api/people", `{"name":"Sam Lee"}`)
	comment := a.do("POST", "/api/issues/"+itoa(id)+"/comments", `{"body":"note"}`)
	// A comment patch needs its body, so the precondition is the field refused.
	for path, rest := range map[string]string{
		"/api/issues/" + itoa(id):                                     "",
		"/api/people/" + itoa(int64(person.field("id").(float64))):    "",
		"/api/comments/" + itoa(int64(comment.field("id").(float64))): `"body":"edited",`,
	} {
		for _, v := range []string{`"1"`, `null`, `true`, `1.5`, `0`, `-1`, `9007199254740992`, `9223372036854775808`} {
			r := a.do("PATCH", path, `{`+rest+`"if_revision":`+v+`}`)
			if r.status != 400 || r.field("error.code") != "invalid" || r.field("error.field") != "if_revision" {
				t.Errorf("%s %s: %d %s", path, v, r.status, r.raw)
			}
		}
		// Read time that is not a time is now rejected as an unsupported field.
		for _, body := range []string{`{"if_updated_at":"yesterday"}`, `{"if_revision":1,"if_updated_at":"2026-10-14T09:00:00Z"}`} {
			r := a.do("PATCH", path, body)
			if r.status != 400 || r.field("error.code") != "invalid" || r.field("error.field") != "if_updated_at" {
				t.Errorf("%s: %d %s", path, r.status, r.raw)
			}
		}
	}
}
