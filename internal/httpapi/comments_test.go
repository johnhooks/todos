package httpapi

import "testing"

func TestCommentRoutes(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.add(`{"title":"one"}`)

	checkRoutes(t, a, []route{
		{"POST", "/api/issues/1/comments", `{"body":"second"}`, 201, func(t *testing.T, r reply) {
			if r.field("body") != "second" || r.field("issue_id").(float64) != 1 {
				t.Errorf("comment = %s", r.raw)
			}
		}},
	})
}

func TestCommentScenarios(t *testing.T) {
	t.Parallel()
	a := newAPI(t)

	t.Run("deleting a comment answers with the comment", func(t *testing.T) {
		id := a.add(`{"title":"commented"}`)
		path := "/api/issues/" + itoa(id)
		c := int64(a.do("POST", path+"/comments", `{"body":"note"}`).field("id").(float64))
		r := a.do("DELETE", "/api/comments/"+itoa(c), "")
		if r.status != 200 || r.field("id").(float64) != float64(c) || r.field("body") != "note" || r.field("issue_id").(float64) != float64(id) {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
		if comments := a.do("GET", path, "").field("comments").([]any); len(comments) != 0 {
			t.Errorf("comments after delete = %v", comments)
		}
	})

	t.Run("Free comment", func(t *testing.T) {
		id := a.add(`{"title":"pinged"}`)
		r := a.do("POST", "/api/issues/"+itoa(id)+"/comments", `{"body":"Pinged Sam","via":"cli"}`)
		if r.status != 201 || r.field("via") != "cli" || r.body["change"] != nil || r.field("edited_at") != nil {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
	})

	t.Run("Editing a comment over HTTP", func(t *testing.T) {
		id := a.add(`{"title":"qa"}`)
		c := int64(a.do("POST", "/api/issues/"+itoa(id)+"/comments", `{"body":"QA on Thursday"}`).field("id").(float64))
		r := a.do("PATCH", "/api/comments/"+itoa(c), `{"body":"QA on Friday"}`)
		if r.status != 200 || r.field("id").(float64) != float64(c) || r.field("body") != "QA on Friday" || r.field("edited_at") == nil {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
	})

	t.Run("Stale comment patch", func(t *testing.T) {
		id := a.add(`{"title":"qa"}`)
		path := "/api/issues/" + itoa(id)
		c := int64(a.do("POST", path+"/comments", `{"body":"QA on Thursday"}`).field("id").(float64))
		r := a.do("PATCH", "/api/comments/"+itoa(c), `{"body":"QA on Friday","if_revision":1}`)
		if r.status != 409 || r.field("error.code") != "issue_stale" || r.field("error.field") != "if_revision" {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
		comments := a.do("GET", path, "").field("comments").([]any)
		if (reply{body: comments[0].(map[string]any)}).field("body") != "QA on Thursday" {
			t.Errorf("comment = %v, want it unchanged", comments[0])
		}
	})
}
