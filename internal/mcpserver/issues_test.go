package mcpserver

import (
	"context"
	jsonv2 "encoding/json/v2"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
	"todos/internal/store"
)

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func (e *env) add(in store.NewIssue) int64 {
	e.t.Helper()
	is, err := e.st.AddIssue(context.Background(), in)
	if err != nil {
		e.t.Fatal(err)
	}
	return is.ID
}

func TestCaptureLookupIncludesClosedIssues(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	init, _ := e.initialize()
	for _, text := range []string{init["instructions"].(string), addTodoTool.Description} {
		if !strings.Contains(text, "status is_any [open, doing, waiting, someday, done, dropped]") || !strings.Contains(text, "snoozed is_any [true, false]") {
			t.Errorf("capture lookup must override status and snooze defaults: %s", text)
		}
	}
	for _, status := range []store.Status{store.StatusDoing, store.StatusSomeday, store.StatusDone, store.StatusDropped} {
		e.add(store.NewIssue{Title: "Existing follow-up", Status: status, Links: []string{"https://github.com/acme/repo/pull/12"}})
	}
	r := e.call("list_todos", `{"view":{"filters":[{"field":"link","operator":"is","value":"https://github.com/acme/repo/pull/12"},{"field":"status","operator":"is_any","value":["open","doing","waiting","someday","done","dropped"]},{"field":"snoozed","operator":"is_any","value":[true,false]}]}}`)
	items, _ := r.get("items").([]any)
	if r.isError || len(items) != 4 {
		t.Fatalf("lookup answered %s, want the doing issue and both closed ones", r.text)
	}
}

func TestGetTodoScenarios(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	e := newEnv(t)
	parent := e.add(store.NewIssue{Title: "Ship the release"})
	id := e.add(store.NewIssue{Title: "Reply on ABC-123", ParentID: parent, Links: []string{"https://github.com/acme/repo/pull/12"}})
	e.add(store.NewIssue{Title: "Draft the reply", ParentID: id})
	blocker := e.add(store.NewIssue{Title: "Wait for QA"})
	if _, err := e.st.AddComment(ctx, id, "Asked in the thread"); err != nil {
		t.Fatal(err)
	}
	if err := e.st.AddRelation(ctx, blocker, store.RelationBlocks, id); err != nil {
		t.Fatal(err)
	}

	t.Run("issue with its connections", func(t *testing.T) {
		r := e.call("get_todo", `{"id":`+itoa(id)+`}`)
		subs, _ := r.get("sub_issues").([]any)
		links, _ := r.get("links").([]any)
		comments, _ := r.get("comments").([]any)
		relations, _ := r.get("relations").([]any)
		if r.isError || r.get("parent.id") != float64(parent) || len(subs) != 1 || len(comments) != 1 ||
			len(links) != 1 || links[0].(map[string]any)["ref"] != "acme/repo#12" {
			t.Fatalf("answered %s", r.text)
		}
		if len(relations) != 1 || relations[0].(map[string]any)["kind"] != "blocked_by" ||
			relations[0].(map[string]any)["issue_id"] != float64(blocker) {
			t.Errorf("relations = %v", relations)
		}
	})

	t.Run("unknown issue", func(t *testing.T) {
		_, want := e.st.GetIssue(ctx, 99)
		r := e.call("get_todo", `{"id":99}`)
		refused(t, r, errs.IssueNotFound, "")
		if _, msg := errs.Public(want); r.get("error.message") != msg {
			t.Errorf("message = %v, want the store's %q", r.get("error.message"), msg)
		}
	})

	t.Run("id that is not a whole number above 0", func(t *testing.T) {
		for _, args := range []string{`{"id":0}`, `{"id":-1}`, `{"id":1.5}`, `{}`} {
			refused(t, e.call("get_todo", args), errs.Invalid, "id")
		}
	})

	t.Run("same answer as the http api", func(t *testing.T) {
		r := e.call("get_todo", `{"id":`+itoa(id)+`}`)
		var fromText, fromAPI map[string]any
		if err := jsonv2.Unmarshal([]byte(r.text), &fromText); err != nil {
			t.Fatal(err)
		}
		w := e.serve("GET", "/api/issues/"+itoa(id), "")
		if err := jsonv2.Unmarshal(w.Body.Bytes(), &fromAPI); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(r.structured, fromAPI) || !reflect.DeepEqual(fromText, fromAPI) {
			t.Errorf("tool answered %s, the API %s", r.text, w.Body)
		}
	})
}

func TestListTodosScenarios(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	e := newEnv(t)
	sam, alex := e.person(store.NewPerson{Name: "Sam Lee"}), e.person(store.NewPerson{Name: "Alex Kim"})
	open := e.add(store.NewIssue{Title: "Open", OwedTo: []int64{sam}})
	waitingOnSam := e.add(store.NewIssue{Title: "Waiting on Sam", Status: store.StatusWaiting, WaitingOn: []int64{sam}})
	e.add(store.NewIssue{Title: "Waiting on Alex", Status: store.StatusWaiting, WaitingOn: []int64{alex}})
	e.add(store.NewIssue{Title: "Done", Status: store.StatusDone})
	e.add(store.NewIssue{Title: "Snoozed", SnoozedUntil: "2099-01-01"})
	deleted := e.add(store.NewIssue{Title: "Deleted"})
	if err := e.st.DeleteIssue(ctx, deleted); err != nil {
		t.Fatal(err)
	}
	ids := func(r result) []int64 {
		var out []int64
		items, _ := r.get("items").([]any)
		for _, it := range items {
			out = append(out, int64(it.(map[string]any)["id"].(float64)))
		}
		slices.Sort(out)
		return out
	}

	t.Run("default list", func(t *testing.T) {
		r := e.call("list_todos", "")
		if got := ids(r); r.isError || len(got) != 3 || !slices.Contains(got, open) || !slices.Contains(got, waitingOnSam) {
			t.Fatalf("answered %s", r.text)
		}
		filters, _ := r.get("view.filters").([]any)
		var fields []string
		for _, f := range filters {
			fields = append(fields, f.(map[string]any)["field"].(string))
		}
		slices.Sort(fields)
		if !slices.Equal(fields, []string{"deleted", "snoozed", "status"}) || r.get("total") != float64(3) {
			t.Errorf("view as applied = %v, total %v", r.get("view"), r.get("total"))
		}
	})

	t.Run("two filters", func(t *testing.T) {
		r := e.call("list_todos", `{"view":{"filters":[
			{"field":"status","operator":"is","value":"waiting"},
			{"field":"person","operator":"is","value":`+itoa(sam)+`}]}}`)
		if got := ids(r); !slices.Equal(got, []int64{waitingOnSam}) {
			t.Errorf("answered %s", r.text)
		}
	})

	t.Run("every match through the schema", func(t *testing.T) {
		if r := e.call("list_todos", `{"view":{"per_page":-1}}`); r.isError || r.get("per_page") != float64(-1) {
			t.Errorf("answered %s", r.text)
		}
	})

	t.Run("error about a filter", func(t *testing.T) {
		r := e.call("list_todos", `{"view":{"filters":[
			{"field":"status","operator":"is","value":"open"},
			{"field":"priority","operator":"is","value":"critical"}]}}`)
		refused(t, r, errs.Invalid, "filters[1]")
		detail, _ := r.get("error.filter.detail").(string)
		if r.get("error.filter.index") != float64(1) || detail == "" || strings.HasPrefix(detail, "Filter 2") {
			t.Errorf("filter = %v", r.get("error.filter"))
		}
	})

	t.Run("fields named in the description", func(t *testing.T) {
		samples := map[string]any{
			"status": "open", "priority": "high", "project_id": 1, "parent_id": 1, "labels": "team",
			"person": sam, "link": "acme/repo#12", "due_on": "2026-10-20", "created_at": "2026-10-20",
			"updated_at": "2026-10-20", "closed_at": "2026-10-20", "snoozed": true, "today": true, "blocked": true, "deleted": true,
		}
		for _, f := range issueFields {
			if !strings.Contains(listTodosTool.Description, "- "+f.name+" (") {
				t.Errorf("the description does not name %s", f.name)
			}
			sample, ok := samples[f.name]
			if !ok {
				t.Errorf("no sample value for %s", f.name)
				continue
			}
			for _, op := range f.ops {
				value := sample
				switch {
				case op == query.OpIsAny || op == query.OpIsNone || op == query.OpIsAll:
					value = []any{sample}
				case slices.Contains(f.ops, query.OpOn) && (op == query.OpIs || op == query.OpIsNot):
					value = nil
				}
				v, _ := jsonv2.Marshal(map[string]any{"filters": []any{map[string]any{"field": f.name, "operator": op, "value": value}}})
				if r := e.call("list_todos", `{"view":`+string(v)+`}`); r.isError {
					t.Errorf("%s %s: %s", f.name, op, r.text)
				}
			}
		}
		for _, s := range issueSorts {
			if r := e.call("list_todos", `{"view":{"sort":{"field":"`+s+`"}}}`); r.isError {
				t.Errorf("sort by %s: %s", s, r.text)
			}
		}
	})
}

func TestAddTodoScenarios(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	e := newEnv(t)

	t.Run("capture with a link", func(t *testing.T) {
		r := e.call("add_todo", `{"title":"Reply on ABC-123","source":"acme/repo","links":["https://linear.app/acme/issue/ABC-123"]}`)
		links, _ := r.get("links").([]any)
		if r.isError || r.get("status") != "open" || r.get("source") != "acme/repo" || len(links) != 1 {
			t.Fatalf("answered %s", r.text)
		}
		if l := links[0].(map[string]any); l["kind"] != "linear_issue" || l["ref"] != "ABC-123" {
			t.Errorf("link = %v", l)
		}
	})

	t.Run("Added for today", func(t *testing.T) {
		before := time.Now()
		r := e.call("add_todo", `{"title":"Reply on ABC-123","today":true}`)
		if day, _ := r.get("today_since").(string); r.isError || r.get("status") != "open" || !slices.Contains(spanDays(before), day) {
			t.Errorf("answered %s, want an open issue picked today", r.text)
		}
	})

	t.Run("Waiting on a person by id", func(t *testing.T) {
		sam := e.person(store.NewPerson{Name: "Sam Lee"})
		r := e.call("add_todo", `{"title":"Review acme/repo#12","status":"waiting","waiting_on":[`+itoa(sam)+`]}`)
		want := []any{map[string]any{"id": float64(sam), "name": "Sam Lee"}}
		if r.isError || r.get("status") != "waiting" || !reflect.DeepEqual(r.get("waiting_on"), want) {
			t.Errorf("answered %s, want waiting on %v", r.text, want)
		}
	})

	t.Run("unknown project", func(t *testing.T) {
		before, err := e.st.ListIssues(ctx, query.View{})
		if err != nil {
			t.Fatal(err)
		}
		refused(t, e.call("add_todo", `{"title":"Plan the launch","project":"Nowhere"}`), errs.ProjectNotFound, "project")
		if after, _ := e.st.ListIssues(ctx, query.View{}); after.Total != before.Total {
			t.Errorf("issues went from %d to %d", before.Total, after.Total)
		}
	})

	t.Run("deleted project", func(t *testing.T) {
		p, err := e.st.CreateProject(ctx, store.NewProject{Name: "Gone"})
		if err != nil {
			t.Fatal(err)
		}
		if err := e.st.DeleteProject(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		refused(t, e.call("add_todo", `{"title":"Plan the launch","project":"Gone"}`), errs.ProjectDeleted, "project")
	})
}

func TestUpdateTodoScenarios(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	e := newEnv(t)
	update := func(id int64, at float64, fields string) result {
		return e.call("update_todo", `{"id":`+itoa(id)+`,"if_revision":`+itoa(int64(at))+`,`+fields+`}`)
	}

	t.Run("done from the time read", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "Reply on ABC-123"})
		at := e.call("get_todo", `{"id":`+itoa(id)+`}`).get("revision").(float64)
		r := update(id, at, `"status":"done"`)
		if r.isError || r.get("id") != float64(id) || r.get("status") != "done" {
			t.Fatalf("answered %s", r.text)
		}
		if later, _ := r.get("revision").(float64); later <= at {
			t.Errorf("revision = %v, want greater than %v", later, at)
		}
	})

	t.Run("Picked from the time read", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "Reply on ABC-123"})
		at := e.call("get_todo", `{"id":`+itoa(id)+`}`).get("revision").(float64)
		before := time.Now()
		r := update(id, at, `"today":true`)
		if day, _ := r.get("today_since").(string); r.isError || !slices.Contains(spanDays(before), day) {
			t.Errorf("answered %s, want it picked today", r.text)
		}
		if r := update(id, r.get("revision").(float64), `"today":null`); !r.isError {
			t.Errorf("null today answered %s, want it refused", r.text)
		}
	})

	t.Run("changed since it was read", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "Reply on ABC-123"})
		at := e.call("get_todo", `{"id":`+itoa(id)+`}`).get("revision").(float64)
		if _, err := e.st.AddComment(ctx, id, "Asked again"); err != nil {
			t.Fatal(err)
		}
		refused(t, update(id, at, `"status":"done"`), errs.IssueStale, "if_revision")
		if is, _ := e.st.GetIssue(ctx, id); is.Status != store.StatusOpen {
			t.Errorf("status = %s, want it unchanged", is.Status)
		}
	})

	t.Run("Change with its context", func(t *testing.T) {
		dana := e.person(store.NewPerson{Name: "Dana Cole"})
		id := e.add(store.NewIssue{Title: "Release 2.7.0"})
		at := e.call("get_todo", `{"id":`+itoa(id)+`}`).get("revision").(float64)
		r := update(id, at, `"status":"waiting","waiting_on":[`+itoa(dana)+`],"reason":"PR merged; waiting on QA",`+
			`"comment":"Merged acme/repo#12. QA runs the test plan before release.","source":"~/Projects/acme"`)
		cs := comments(r)
		if r.isError || r.get("status") != "waiting" || len(cs) != 1 {
			t.Fatalf("answered %s, want it waiting with the comment", r.text)
		}
		c := result{structured: cs[0]}
		if c.get("body") != "Merged acme/repo#12. QA runs the test plan before release." || c.get("via") != "mcp:~/Projects/acme" ||
			c.get("change.reason") != "PR merged; waiting on QA" || !reflect.DeepEqual(c.get("change.fields.status"), []any{"open", "waiting"}) {
			t.Errorf("comment = %v, want it attached to the status change", cs[0])
		}
	})

	t.Run("read time missing", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "Reply on ABC-123"})
		refused(t, e.call("update_todo", `{"id":`+itoa(id)+`,"status":"done"}`), errs.Invalid, "if_revision")
	})

	t.Run("clearing with null", func(t *testing.T) {
		if _, err := e.st.CreateProject(ctx, store.NewProject{Name: "Launch"}); err != nil {
			t.Fatal(err)
		}
		sam := e.person(store.NewPerson{Name: "Sam Lee"})
		added := e.call("add_todo", `{"title":"Send the notes","notes":"Draft attached","owed_to":[`+itoa(sam)+`],"project":"Launch","priority":"high"}`)
		if owed, _ := added.get("owed_to").([]any); added.isError || added.get("project_id") == nil || len(owed) != 1 {
			t.Fatalf("answered %s", added.text)
		}
		id := int64(added.get("id").(float64))
		r := update(id, added.get("revision").(float64), `"owed_to":null,"project":null,"priority":null`)
		if owed, ok := r.get("owed_to").([]any); r.isError || !ok || len(owed) != 0 || r.get("project_id") != nil || r.get("priority") != "none" {
			t.Fatalf("answered %s", r.text)
		}
		if r.get("title") != "Send the notes" || r.get("notes") != "Draft attached" {
			t.Errorf("other fields changed: %s", r.text)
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
