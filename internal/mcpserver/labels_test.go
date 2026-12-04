package mcpserver

import (
	"encoding/json"
	"reflect"
	"testing"

	"todos/internal/errs"
	"todos/internal/store"
)

func labelsOf(r result) []any {
	l, _ := r.get("labels").([]any)
	return l
}

// labelNames reads every label's name from list_labels.
func (e *env) labelNames() []any {
	e.t.Helper()
	r := e.call("list_labels", "")
	if r.isError {
		e.t.Fatalf("answered %s", r.text)
	}
	out := []any{}
	for _, l := range r.get("labels").([]any) {
		out = append(out, l.(map[string]any)["name"])
	}
	return out
}

func (e *env) revision(id int64) float64 {
	e.t.Helper()
	return e.call("get_todo", `{"id":`+itoa(id)+`}`).get("revision").(float64)
}

func TestLabelTools(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	id := e.add(store.NewIssue{Title: "Reply on ABC-123"})

	t.Run("listing labels", func(t *testing.T) {
		e2 := newEnv(t)
		open := e2.add(store.NewIssue{Title: "a", Labels: []string{"review"}})
		_ = e2.add(store.NewIssue{Title: "b", Labels: []string{"review", "billing"}})
		done := e2.add(store.NewIssue{Title: "c", Labels: []string{"review"}})
		e2.call("update_todo", `{"id":`+itoa(done)+`,"if_revision":`+itoa(int64(e2.revision(done)))+`,"status":"done"}`)
		e2.call("update_todo", `{"id":`+itoa(open)+`,"if_revision":`+itoa(int64(e2.revision(open)))+`,"remove_labels":["billing"]}`)
		r := e2.call("list_labels", "")
		want := []any{
			map[string]any{"name": "billing", "open_issues": float64(1)},
			map[string]any{"name": "review", "open_issues": float64(2)},
		}
		if r.isError || !reflect.DeepEqual(r.get("labels"), want) {
			t.Errorf("answered %s, want %v", r.text, want)
		}
	})

	t.Run("same answer as the HTTP API", func(t *testing.T) {
		r := e.call("list_labels", "")
		w := e.serve("GET", "/api/labels", "")
		var api []any
		if err := json.Unmarshal(w.Body.Bytes(), &api); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(r.get("labels"), api) {
			t.Errorf("tool %v, API %v", r.get("labels"), api)
		}
	})

	t.Run("adding a label", func(t *testing.T) {
		r := e.call("add_label", `{"id":`+itoa(id)+`,"label":"follow-up"}`)
		if r.isError || !reflect.DeepEqual(labelsOf(r), []any{"follow-up"}) || !reflect.DeepEqual(e.labelNames(), []any{"follow-up"}) {
			t.Errorf("answered %s", r.text)
		}
	})

	t.Run("filtering after labelling", func(t *testing.T) {
		other := e.add(store.NewIssue{Title: "unlabelled"})
		_ = other
		r := e.call("list_todos", `{"view":{"filters":[{"field":"labels","operator":"is_any","value":["follow-up"]}]}}`)
		items, _ := r.get("items").([]any)
		if r.isError || len(items) != 1 || items[0].(map[string]any)["id"] != float64(id) {
			t.Errorf("answered %s, want only issue %d", r.text, id)
		}
	})

	t.Run("removing a label", func(t *testing.T) {
		r := e.call("remove_label", `{"id":`+itoa(id)+`,"label":"follow-up"}`)
		if r.isError || len(labelsOf(r)) != 0 || !reflect.DeepEqual(e.labelNames(), []any{"follow-up"}) {
			t.Errorf("answered %s, want no labels on the issue and the label kept", r.text)
		}
	})

	t.Run("unknown label to remove", func(t *testing.T) {
		r := e.call("remove_label", `{"id":`+itoa(id)+`,"label":"nowhere"}`)
		refused(t, r, errs.LabelNotFound, "label")
	})

	t.Run("malformed name", func(t *testing.T) {
		refused(t, e.call("add_label", `{"id":`+itoa(id)+`,"label":"two\nlines"}`), errs.Invalid, "label")
	})

	t.Run("arguments", func(t *testing.T) {
		refused(t, e.call("add_label", `{"id":`+itoa(id)+`}`), errs.Invalid, "label")
		refused(t, e.call("add_label", `{"id":`+itoa(id)+`,"label":null}`), errs.Invalid, "label")
		refused(t, e.call("remove_label", `{"label":"x"}`), errs.Invalid, "id")
	})
}

func TestLabelsInIssueTools(t *testing.T) {
	t.Parallel()
	e := newEnv(t)

	t.Run("added with labels", func(t *testing.T) {
		r := e.call("add_todo", `{"title":"Reply on ABC-123","labels":["review","billing"]}`)
		if r.isError || !reflect.DeepEqual(labelsOf(r), []any{"billing", "review"}) || !reflect.DeepEqual(e.labelNames(), []any{"billing", "review"}) {
			t.Errorf("answered %s", r.text)
		}
	})

	t.Run("labels with a change", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "Release", Labels: []string{"review"}})
		before := e.revision(id)
		r := e.call("update_todo", `{"id":`+itoa(id)+`,"if_revision":`+itoa(int64(before))+`,"status":"open","title":"Release 2","add_labels":["follow-up"],"remove_labels":["review"]}`)
		if r.isError || !reflect.DeepEqual(labelsOf(r), []any{"follow-up"}) || r.get("title") != "Release 2" || r.get("revision") != before+1 {
			t.Fatalf("answered %s, want the new title, follow-up only and revision %v", r.text, before+1)
		}
		trail := e.history(id)
		last := trail[len(trail)-1]
		if last["kind"] != "changed" || !reflect.DeepEqual(last["labels"], map[string]any{"added": []any{"follow-up"}, "removed": []any{"review"}}) {
			t.Errorf("last trail entry = %v, want one changed entry carrying both label changes", last)
		}
	})

	t.Run("a bad label changes nothing", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "Keep open"})
		r := e.call("update_todo", `{"id":`+itoa(id)+`,"if_revision":`+itoa(int64(e.revision(id)))+`,"status":"done","add_labels":["half-done"],"remove_labels":["nowhere"]}`)
		refused(t, r, errs.LabelNotFound, "remove_labels")
		if got := e.call("get_todo", `{"id":`+itoa(id)+`}`); got.get("status") != "open" || len(labelsOf(got)) != 0 {
			t.Errorf("answered %s, want the issue open and unlabelled", got.text)
		}
	})

	t.Run("null lists are refused", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "No clearing"})
		for _, key := range []string{"add_labels", "remove_labels"} {
			r := e.call("update_todo", `{"id":`+itoa(id)+`,"if_revision":`+itoa(int64(e.revision(id)))+`,"`+key+`":null}`)
			refused(t, r, errs.Invalid, key)
		}
		refused(t, e.call("add_todo", `{"title":"x","labels":null}`), errs.Invalid, "labels")
	})
}

func TestLabelTrail(t *testing.T) {
	t.Parallel()
	e := newEnv(t)

	t.Run("label change in the trail", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "Reply on ABC-123"})
		e.call("add_label", `{"id":`+itoa(id)+`,"label":"billing"}`)
		trail := e.history(id)
		last := trail[len(trail)-1]
		if last["kind"] != "labels" || !reflect.DeepEqual(last["labels"], map[string]any{"added": []any{"billing"}, "removed": []any{}}) {
			t.Errorf("trail = %v, want a labels entry last", trail)
		}
		if last["fields"] != nil {
			t.Errorf("entry = %v, want no fields on a labels entry", last)
		}
	})

	t.Run("a created entry carries its labels", func(t *testing.T) {
		r := e.call("add_todo", `{"title":"With labels","labels":["review"]}`)
		trail := e.history(int64(r.get("id").(float64)))
		if len(trail) != 1 || trail[0]["kind"] != "created" || !reflect.DeepEqual(trail[0]["labels"], map[string]any{"added": []any{"review"}, "removed": []any{}}) {
			t.Errorf("trail = %v, want one created entry carrying review", trail)
		}
	})
}
