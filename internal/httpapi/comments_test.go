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
}
