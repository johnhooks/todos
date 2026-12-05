package web

import (
	"errors"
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
		problemPage(w, r, http.StatusBadRequest, problemData{Title: "Cannot change the priority", Message: "priority: must be given once, as urgent, high, medium, low or none"})
		return
	}
	ctx := store.WithVia(r.Context(), "web")
	chosen := store.Priority(given[0])
	_, err = p.svc.UpdateIssue(ctx, id, store.IssuePatch{Priority: &chosen})
	switch {
	case errors.Is(err, errs.IssueNotFound), errors.Is(err, errs.IssueDeleted):
		notFound(w, r)
	case errors.Is(err, errs.Invalid):
		_, message := errs.Public(err)
		problemPage(w, r, http.StatusBadRequest, problemData{Title: "Cannot change the priority", Message: errs.FieldOf(err) + ": " + message})
	case err != nil:
		fail(w, r, err)
	default:
		http.Redirect(w, r, returnPath(r.PostFormValue("next")), http.StatusSeeOther)
	}
}
