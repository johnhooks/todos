package web

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"todos/internal/errs"
	"todos/internal/store"
)

// statusChoices are the statuses a row's menu can set. Waiting is left out: it
// needs a person, which the waiting dialog asks for.
var statusChoices = []store.Status{store.StatusOpen, store.StatusDoing, store.StatusSomeday, store.StatusDone, store.StatusDropped}

// setStatus is the pages' third write. The store decides what a status may be
// and a refusal is shown as it words it; only a missing field is the handler's,
// and a blank comment, which the store refuses but a confirm with nothing typed
// must not turn into an error.
func (p *pages) setStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := issueID(w, r)
	if !ok {
		return
	}
	err := r.ParseForm()
	given := r.PostForm["status"]
	if err != nil || len(given) != 1 || !statusChosen(given[0]) {
		message := "status: must be given once, as open, doing, someday, done or dropped"
		if len(given) == 1 && given[0] == string(store.StatusWaiting) {
			message = "status: waiting needs someone to wait on, which this does not take"
		}
		problemPage(w, r, http.StatusBadRequest, problemData{Title: "Cannot change the status", Message: message})
		return
	}
	patch := store.IssuePatch{}
	chosen := store.Status(given[0])
	patch.Status = &chosen
	comments := r.PostForm["comment"]
	if len(comments) > 1 {
		problemPage(w, r, http.StatusBadRequest, problemData{Title: "Cannot change the status", Message: "comment: must be given at most once"})
		return
	}
	if len(comments) == 1 && strings.TrimSpace(comments[0]) != "" {
		patch.Comment = &comments[0]
	}
	ctx := store.WithVia(r.Context(), "web")
	_, err = p.svc.UpdateIssue(ctx, id, patch)
	switch {
	case errors.Is(err, errs.IssueNotFound), errors.Is(err, errs.IssueDeleted):
		notFound(w, r)
	case errors.Is(err, errs.Invalid):
		_, message := errs.Public(err)
		problemPage(w, r, http.StatusBadRequest, problemData{Title: "Cannot change the status", Message: errs.FieldOf(err) + ": " + message})
	case err != nil:
		fail(w, r, err)
	default:
		http.Redirect(w, r, returnPath(r.PostFormValue("next")), http.StatusSeeOther)
	}
}

func statusChosen(s string) bool {
	for _, c := range statusChoices {
		if string(c) == s {
			return true
		}
	}
	return false
}

// issueConfirm answers the confirm dialog for closing an issue, to be loaded
// into the modal dock. It reads and writes nothing else, so a stale page can
// ask without changing anything.
func (p *pages) issueConfirm(w http.ResponseWriter, r *http.Request) {
	id, ok := issueID(w, r)
	if !ok {
		return
	}
	given := r.URL.Query()["status"]
	if len(given) != 1 || (given[0] != string(store.StatusDone) && given[0] != string(store.StatusDropped)) {
		problemPage(w, r, http.StatusBadRequest, problemData{Title: "Cannot confirm", Message: "status: must be given once, as done or dropped"})
		return
	}
	d, err := p.svc.GetIssue(r.Context(), id)
	switch {
	case errors.Is(err, errs.IssueNotFound), errors.Is(err, errs.IssueDeleted):
		notFound(w, r)
		return
	case err != nil:
		fail(w, r, err)
		return
	}
	next := returnPath(r.URL.Query().Get("next"))
	c := confirmData{
		ID:           "confirm",
		Title:        "Mark this issue done",
		CommentLabel: "Comment, optional",
		Action:       fmt.Sprintf("/issues/%d/status", id),
		Fields:       []confirmField{{"status", given[0]}, {"next", next}},
		Target:       "#list",
		ConfirmLabel: "Mark done",
	}
	if given[0] == string(store.StatusDropped) {
		c.Title, c.ConfirmLabel = "Drop this issue", "Drop"
	}
	c.Message = fmt.Sprintf("Issue %d, \"%s\", leaves every list.", id, d.Title)
	render(w, r, http.StatusOK, confirm(c))
}
