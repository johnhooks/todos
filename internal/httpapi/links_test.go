package httpapi

import "testing"

func TestLinkRoutes(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.add(`{"title":"one"}`)
	a.do("POST", "/api/issues/1/links", `{"url":"https://linear.app/acme/issue/ABC-1"}`)

	checkRoutes(t, a, []route{
		{"DELETE", "/api/issues/1/links", `{"link":"abc-1"}`, 200, func(t *testing.T, r reply) {
			if r.field("ref") != "ABC-1" {
				t.Errorf("removed link = %s", r.raw)
			}
		}},
	})
}

func TestLinkScenarios(t *testing.T) {
	t.Parallel()
	a := newAPI(t)

	t.Run("adding a link answers with the link", func(t *testing.T) {
		id := a.add(`{"title":"linked"}`)
		r := a.do("POST", "/api/issues/"+itoa(id)+"/links", `{"url":"https://github.com/Acme/Repo/pull/12"}`)
		if r.status != 201 || r.field("kind") != "github_pr" || r.field("ref") != "acme/repo#12" {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
	})
}
