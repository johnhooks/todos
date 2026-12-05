package web

import (
	"errors"
	"net/http"

	"todos/internal/errs"
)

// issuePage is one issue whole at an address of its own, the one to share:
// the panel's parts as the page's content, with its actions returning here.
// A deleted issue has no page, as no page shows one.
func (p *pages) issuePage(w http.ResponseWriter, r *http.Request) {
	id, ok := issueID(w, r)
	if !ok {
		return
	}
	d, err := p.svc.GetIssue(r.Context(), id)
	if errors.Is(err, errs.IssueNotFound) || err == nil && !d.DeletedAt.IsZero() {
		notFound(w, r)
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	color, err := p.projectColor(r.Context(), d.ProjectID)
	if err != nil {
		fail(w, r, err)
		return
	}
	panel := newPanel(d, p.now(), color, issuePath(id), placePage)
	if fragmentRequest(r) {
		panel.Fragment = true
		render(w, r, http.StatusOK, issuePageFragment(panel))
		return
	}
	render(w, r, http.StatusOK, issuePageView(panel))
}
