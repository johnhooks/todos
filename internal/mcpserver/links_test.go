package mcpserver

import (
	"testing"

	"todos/internal/store"
)

func TestLinkScenarios(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	id := e.add(store.NewIssue{Title: "Review the pull request"})
	refs := func(r result) []string {
		var out []string
		links, _ := r.get("links").([]any)
		for _, l := range links {
			out = append(out, l.(map[string]any)["kind"].(string)+" "+l.(map[string]any)["ref"].(string))
		}
		return out
	}

	t.Run("adding a link", func(t *testing.T) {
		r := e.call("add_link", `{"id":`+itoa(id)+`,"url":"https://github.com/Acme/Repo/pull/12"}`)
		if got := refs(r); r.isError || len(got) != 1 || got[0] != "github_pr acme/repo#12" {
			t.Errorf("answered %s", r.text)
		}
	})

	t.Run("removing a link by its ref", func(t *testing.T) {
		r := e.call("remove_link", `{"id":`+itoa(id)+`,"link":"acme/repo#12"}`)
		if got := refs(r); r.isError || len(got) != 0 {
			t.Errorf("answered %s", r.text)
		}
	})
}
