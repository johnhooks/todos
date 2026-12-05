package web

import (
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
		message := "Give the status once, as open, doing, someday, done or dropped."
		if len(given) == 1 && given[0] == string(store.StatusWaiting) {
			message = "Waiting needs someone to wait on, which this does not take."
		}
		refuse(w, r, "Cannot change the status", errs.Field("status", message))
		return
	}
	patch := store.IssuePatch{}
	chosen := store.Status(given[0])
	patch.Status = &chosen
	comments := r.PostForm["comment"]
	if len(comments) > 1 {
		refuse(w, r, "Cannot change the status", errs.Field("comment", "Give the comment at most once."))
		return
	}
	if len(comments) == 1 && strings.TrimSpace(comments[0]) != "" {
		patch.Comment = &comments[0]
	}
	ctx := store.WithVia(r.Context(), "web")
	if _, err = p.svc.UpdateIssue(ctx, id, patch); err != nil {
		refuse(w, r, "Cannot change the status", err)
		return
	}
	http.Redirect(w, r, returnPath(r.PostFormValue("next")), http.StatusSeeOther)
}

func statusChosen(s string) bool {
	for _, c := range statusChoices {
		if string(c) == s {
			return true
		}
	}
	return false
}

// confirmTarget is what a confirmed close swaps: the issue page's issue when
// it returns there, else the list.
func confirmTarget(next string) string {
	if isIssuePage(next) {
		return "#issue"
	}
	return "#list"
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
		refuse(w, r, "Cannot confirm", errs.Field("status", "Give the status once, as done or dropped."))
		return
	}
	d, err := p.svc.GetIssue(r.Context(), id)
	if err != nil {
		refuse(w, r, "Cannot confirm", err)
		return
	}
	// A read answers a deleted issue; no page asks to close one.
	if !d.DeletedAt.IsZero() {
		notFound(w, r)
		return
	}
	next := returnPath(r.URL.Query().Get("next"))
	c := confirmData{
		ID:           "confirm",
		Title:        "Mark this issue done",
		CommentLabel: "Comment, optional",
		Action:       fmt.Sprintf("/issues/%d/status", id),
		Fields:       []confirmField{{"status", given[0]}, {"next", next}},
		Target:       confirmTarget(next),
		ConfirmLabel: "Mark done",
	}
	if given[0] == string(store.StatusDropped) {
		c.Title, c.ConfirmLabel = "Drop this issue", "Drop"
	}
	c.Message = fmt.Sprintf("Issue %d, \"%s\", leaves every list.", id, d.Title)
	render(w, r, http.StatusOK, confirm(c))
}
