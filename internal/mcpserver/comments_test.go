package mcpserver

import (
	"context"
	jsonv2 "encoding/json/v2"
	"sync"
	"testing"

	"todos/internal/errs"
	"todos/internal/query"
	"todos/internal/store"
)

// comments reads an issue's comments from a tool's answer.
func comments(r result) []map[string]any {
	var out []map[string]any
	list, _ := r.get("comments").([]any)
	for _, c := range list {
		out = append(out, c.(map[string]any))
	}
	return out
}

func TestAddCommentScenarios(t *testing.T) {
	t.Parallel()
	e := newEnv(t)

	t.Run("recording an event", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "Reply on ABC-123", Notes: "the owner's notes"})
		before := e.call("get_todo", `{"id":`+itoa(id)+`}`)
		r := e.call("add_comment", `{"id":`+itoa(id)+`,"body":"Dec 3: acme/repo#12 merged. https://github.com/acme/repo/pull/12"}`)
		cs := comments(r)
		if r.isError || len(cs) != 1 || cs[0]["body"] != "Dec 3: acme/repo#12 merged. https://github.com/acme/repo/pull/12" || cs[0]["change"] != nil {
			t.Fatalf("answered %s, want the comment with no attached change", r.text)
		}
		if r.get("revision").(float64) <= before.get("revision").(float64) {
			t.Errorf("revision %v -> %v, want it greater", before.get("revision"), r.get("revision"))
		}
		if r.get("notes") != "the owner's notes" || r.get("status") != "open" {
			t.Errorf("answered %s, want its fields unchanged", r.text)
		}
	})

	t.Run("two sessions at once", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "Reply on ABC-123"})
		var wg sync.WaitGroup
		failed := make([]string, 2)
		for i := range 2 {
			wg.Go(func() {
				w := e.serve("POST", "/mcp", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"add_comment","arguments":{"id":`+itoa(id)+`,"body":"session `+itoa(int64(i))+`"}}}`)
				var msg struct {
					Result struct {
						IsError bool `json:"isError"`
					} `json:"result"`
				}
				if err := jsonv2.Unmarshal(w.Body.Bytes(), &msg); err != nil || msg.Result.IsError {
					failed[i] = w.Body.String()
				}
			})
		}
		wg.Wait()
		for i, f := range failed {
			if f != "" {
				t.Errorf("session %d answered %s", i, f)
			}
		}
		if d, _ := e.st.GetIssue(context.Background(), id); len(d.Comments) != 2 {
			t.Errorf("comments = %+v, want both", d.Comments)
		}
	})
}

func TestUpdateCommentScenarios(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := context.Background()

	setup := func(t *testing.T) (int64, int64, float64) {
		id := e.add(store.NewIssue{Title: "Run QA"})
		c, err := e.st.AddComment(ctx, id, "QA on Thursday")
		if err != nil {
			t.Fatal(err)
		}
		return id, c.ID, e.call("get_todo", `{"id":`+itoa(id)+`}`).get("revision").(float64)
	}

	t.Run("correcting a comment", func(t *testing.T) {
		_, c, at := setup(t)
		r := e.call("update_comment", `{"id":`+itoa(c)+`,"body":"QA on Friday","if_revision":`+itoa(int64(at))+`}`)
		cs := comments(r)
		if r.isError || len(cs) != 1 || cs[0]["body"] != "QA on Friday" || cs[0]["edited_at"] == nil {
			t.Fatalf("answered %s, want the edited comment", r.text)
		}
		if r.get("revision").(float64) <= at {
			t.Errorf("revision %v -> %v, want it greater", at, r.get("revision"))
		}
	})

	t.Run("comment edit from a stale read", func(t *testing.T) {
		id, c, at := setup(t)
		if _, err := e.st.AddComment(ctx, id, "another"); err != nil {
			t.Fatal(err)
		}
		refused(t, e.call("update_comment", `{"id":`+itoa(c)+`,"body":"QA on Friday","if_revision":`+itoa(int64(at))+`}`), errs.IssueStale, "if_revision")
		if d, _ := e.st.GetIssue(ctx, id); d.Comments[0].Body != "QA on Thursday" {
			t.Errorf("comment = %q, want it unchanged", d.Comments[0].Body)
		}
	})

	t.Run("precondition required", func(t *testing.T) {
		_, c, _ := setup(t)
		refused(t, e.call("update_comment", `{"id":`+itoa(c)+`,"body":"QA on Friday"}`), errs.Invalid, "if_revision")
	})
}

func TestCommentEntryPoint(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := context.Background()

	t.Run("entry point with the session's directory", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "Reply on ABC-123"})
		r := e.call("add_comment", `{"id":`+itoa(id)+`,"body":"note","source":"~/Projects/acme"}`)
		if cs := comments(r); r.isError || len(cs) != 1 || cs[0]["via"] != "mcp:~/Projects/acme" {
			t.Errorf("answered %s, want the comment from mcp:~/Projects/acme", r.text)
		}
		added := e.call("add_todo", `{"title":"Ship it","source":"~/Projects/acme"}`)
		p, err := e.st.History(ctx, query.View{Filters: []query.Filter{query.Is("issue_id", int64(added.get("id").(float64)))}})
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Items) != 1 || p.Items[0].Via != "mcp:~/Projects/acme" {
			t.Errorf("add_todo history = %+v, want entry point mcp:~/Projects/acme", p.Items)
		}
	})

	t.Run("source on more than one line", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "Reply on ABC-123"})
		refused(t, e.call("add_comment", `{"id":`+itoa(id)+`,"body":"note","source":"one\ntwo"}`), errs.Invalid, "source")
		if d, _ := e.st.GetIssue(ctx, id); len(d.Comments) != 0 {
			t.Errorf("comments = %+v, want none added", d.Comments)
		}
	})
}
