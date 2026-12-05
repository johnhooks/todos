package web

import (
	"net/http"

	"todos/internal/errs"
	"todos/internal/store"
)

// setPriority is the pages' second write. The store decides what a priority
// may be and a refusal is shown as it words it; only a missing field is the
// handler's, because the store reads "" as none and an absent field must not
// clear a priority.
func (p *pages) setPriority(w http.ResponseWriter, r *http.Request) {
	id, ok := issueID(w, r)
	if !ok {
		return
	}
	err := r.ParseForm()
	given := r.PostForm["priority"]
	if err != nil || len(given) != 1 || given[0] == "" {
		refuse(w, r, "Cannot change the priority", errs.Field("priority", "Give the priority once, as urgent, high, medium, low or none."))
		return
	}
	ctx := store.WithVia(r.Context(), "web")
	chosen := store.Priority(given[0])
	if _, err = p.svc.UpdateIssue(ctx, id, store.IssuePatch{Priority: &chosen}); err != nil {
		refuse(w, r, "Cannot change the priority", err)
		return
	}
	http.Redirect(w, r, returnPath(r.PostFormValue("next")), http.StatusSeeOther)
}
