package mcpserver

import (
	"context"
	"reflect"
	"testing"

	"todos/internal/store"
)

// history reads the trail from get_todo with history true.
func (e *env) history(id int64) []map[string]any {
	e.t.Helper()
	r := e.call("get_todo", `{"id":`+itoa(id)+`,"history":true}`)
	if r.isError {
		e.t.Fatalf("answered %s", r.text)
	}
	var out []map[string]any
	list, ok := r.get("history").([]any)
	if !ok {
		e.t.Fatalf("answered %s, want a history list", r.text)
	}
	for _, entry := range list {
		out = append(out, entry.(map[string]any))
	}
	return out
}

func kindsOf(entries []map[string]any) []any {
	out := []any{}
	for _, e := range entries {
		out = append(out, e["kind"])
	}
	return out
}

func TestIssueTrail(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := context.Background()

	t.Run("history only when asked", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "Reply on ABC-123"})
		if r := e.call("get_todo", `{"id":`+itoa(id)+`}`); r.isError || r.structured["history"] != nil {
			t.Errorf("answered %s, want no history", r.text)
		}
		if r := e.call("get_todo", `{"id":`+itoa(id)+`,"history":false}`); r.isError || r.structured["history"] != nil {
			t.Errorf("answered %s, want no history", r.text)
		}
		if got := e.history(id); len(got) != 1 || got[0]["kind"] != "created" {
			t.Errorf("history = %v, want the creation", got)
		}
	})

	t.Run("trail of a followed-up item", func(t *testing.T) {
		dana := e.person(store.NewPerson{Name: "Dana Cole"})
		added := e.call("add_todo", `{"title":"Release 2.7.0","source":"~/Projects/acme"}`)
		id := int64(added.get("id").(float64))
		commented := e.call("add_comment", `{"id":`+itoa(id)+`,"body":"PR opened","source":"~/Projects/acme"}`)
		at := int64(commented.get("revision").(float64))
		r := e.call("update_todo", `{"id":`+itoa(id)+`,"if_revision":`+itoa(at)+`,"status":"waiting","waiting_on":[`+itoa(dana)+`],`+
			`"reason":"merged","comment":"QA next","source":"~/Projects/acme"}`)
		if r.isError {
			t.Fatalf("answered %s", r.text)
		}
		got := e.history(id)
		if !reflect.DeepEqual(kindsOf(got), []any{"created", "comment", "changed"}) {
			t.Fatalf("history = %v, want created, comment, changed", got)
		}
		if got[0]["via"] != "mcp:~/Projects/acme" {
			t.Errorf("created via %v", got[0]["via"])
		}
		if c, _ := got[1]["comment"].(map[string]any); c["body"] != "PR opened" {
			t.Errorf("comment entry = %v", got[1])
		}
		changed := result{structured: got[2]}
		if changed.get("reason") != "merged" || !reflect.DeepEqual(changed.get("fields.status"), []any{"open", "waiting"}) ||
			changed.get("comment.body") != "QA next" {
			t.Errorf("changed entry = %v", got[2])
		}
	})

	t.Run("people by name", func(t *testing.T) {
		dana := e.person(store.NewPerson{Name: "Dana Cole Jr"})
		id := e.add(store.NewIssue{Title: "Review"})
		if _, err := e.st.UpdateIssue(ctx, id, store.IssuePatch{Status: ptr(store.StatusWaiting), WaitingOn: ptr([]int64{dana})}); err != nil {
			t.Fatal(err)
		}
		// Moving on to no one makes the trail look Dana up rather than read
		// her from the issue.
		if _, err := e.st.UpdateIssue(ctx, id, store.IssuePatch{Status: ptr(store.StatusOpen)}); err != nil {
			t.Fatal(err)
		}
		got := e.history(id)
		dc := map[string]any{"id": float64(dana), "name": "Dana Cole Jr"}
		want := []any{[]any{}, []any{dc}}
		if len(got) != 3 || !reflect.DeepEqual(result{structured: got[1]}.get("fields.waiting_on"), want) {
			t.Errorf("history = %v, want waiting_on %v", got, want)
		}
	})

	t.Run("notes edit named only", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "Plan"})
		if _, err := e.st.UpdateIssue(ctx, id, store.IssuePatch{Notes: ptr("a long private note")}); err != nil {
			t.Fatal(err)
		}
		got := e.history(id)
		last := got[len(got)-1]
		if last["kind"] != "changed" || !reflect.DeepEqual(last["other"], []any{"notes"}) || len(last["fields"].(map[string]any)) != 0 {
			t.Errorf("entry = %v, want notes named without text", last)
		}
	})

	t.Run("deleted comment left out", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "Plan"})
		c, err := e.st.AddComment(ctx, id, "wrong issue")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.st.EditComment(ctx, c.ID, store.CommentPatch{Body: "still the wrong issue"}); err != nil {
			t.Fatal(err)
		}
		if _, err := e.st.DeleteComment(ctx, c.ID); err != nil {
			t.Fatal(err)
		}
		if got := e.history(id); !reflect.DeepEqual(kindsOf(got), []any{"created"}) {
			t.Errorf("history = %v, want only the creation", got)
		}
	})

	t.Run("comment edit in the trail", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "QA"})
		c, err := e.st.AddComment(ctx, id, "QA on Thursday")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.st.EditComment(ctx, c.ID, store.CommentPatch{Body: "QA on Friday"}); err != nil {
			t.Fatal(err)
		}
		got := e.history(id)
		if !reflect.DeepEqual(kindsOf(got), []any{"created", "comment", "comment_edited"}) {
			t.Fatalf("history = %v", got)
		}
		if b := (result{structured: got[2]}).get("comment.body"); !reflect.DeepEqual(b, []any{"QA on Thursday", "QA on Friday"}) {
			t.Errorf("edit entry body = %v", b)
		}
		if b := (result{structured: got[1]}).get("comment.body"); b != "QA on Friday" {
			t.Errorf("comment entry body = %v, want it as it now reads", b)
		}
	})
}
