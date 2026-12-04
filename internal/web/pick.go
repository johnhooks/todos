package web

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"todos/internal/errs"
	"todos/internal/store"
)

// issueID is the issue id in the path. A malformed one answers 400 here and
// reports false.
func issueID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		render(w, r, http.StatusBadRequest, errorPage(problemData{Title: "Invalid issue", Message: "id: must be a positive whole number"}))
		return 0, false
	}
	return id, true
}

func (p *pages) pick(w http.ResponseWriter, r *http.Request)   { p.setPick(w, r, true) }
func (p *pages) unpick(w http.ResponseWriter, r *http.Request) { p.setPick(w, r, false) }

// setPick is the pages' first write. The store decides what may be picked; a
// refusal is shown as the store words it. The request needs no revision: a pick
// is one flag, and writing the state it already has changes nothing.
func (p *pages) setPick(w http.ResponseWriter, r *http.Request, today bool) {
	id, ok := issueID(w, r)
	if !ok {
		return
	}
	ctx := store.WithVia(r.Context(), "web")
	_, err := p.svc.UpdateIssue(ctx, id, store.IssuePatch{Today: &today})
	switch {
	case errors.Is(err, errs.IssueNotFound), errors.Is(err, errs.IssueDeleted):
		notFound(w, r)
	case errors.Is(err, errs.Invalid):
		_, message := errs.Public(err)
		render(w, r, http.StatusBadRequest, errorPage(problemData{Title: "Cannot change the pick", Message: errs.FieldOf(err) + ": " + message}))
	case err != nil:
		fail(w, r, err)
	default:
		http.Redirect(w, r, returnPath(r.PostFormValue("next")), http.StatusSeeOther)
	}
}

// returnPath is where to send the browser after an action: the page it came
// from, filters and all, when next is one of the work pages. Anything else, an
// address elsewhere included, goes to Today, so next is never an open redirect.
func returnPath(next string) string {
	for _, c := range next {
		if c < ' ' || c == 0x7f {
			return "/today"
		}
	}
	for _, page := range []string{"/today", "/backlog", "/someday"} {
		if next == page || strings.HasPrefix(next, page+"?") {
			return next
		}
	}
	return "/today"
}
