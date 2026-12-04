package web

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"todos/internal/errs"
	"todos/internal/store"
)

// textPolicy is for a page that is not a page: text can load nothing.
const textPolicy = "default-src 'none'"

// issueContext serves an issue as the text a person pastes into a thread with
// an agent. A deleted issue is as gone as one that never was, since no page
// lists it.
func (p *pages) issueContext(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		render(w, r, http.StatusBadRequest, errorPage(problemData{Title: "Invalid issue", Message: "id: must be a positive whole number"}))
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
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Security-Policy", textPolicy)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write([]byte(contextText(d, p.now().Location())))
}

// contextText is d as markdown that reads on its own. Dates are days, never
// "3 days ago", since the paste outlives the click. Stored text goes in as
// written, and a part d lacks leaves no heading.
func contextText(d store.IssueDetail, loc *time.Location) string {
	var b strings.Builder
	day := func(t time.Time) string { return t.In(loc).Format(time.DateOnly) }
	fmt.Fprintf(&b, "# %s (#%d)\n\n", d.Title, d.ID)
	field := func(name, value string) {
		if value != "" {
			fmt.Fprintf(&b, "%s: %s\n", name, value)
		}
	}
	field("status", string(d.Status))
	if d.Priority != store.PriorityNone {
		field("priority", string(d.Priority))
	}
	field("project", d.ProjectName)
	field("labels", strings.Join(d.Labels, ", "))
	field("due", d.DueOn)
	field("snoozed until", d.SnoozedUntil)
	field("source", d.Source)
	field("waiting on", names(d.WaitingOn))
	field("owed to", names(d.OwedTo))

	section := func(title string) { fmt.Fprintf(&b, "\n## %s\n\n", title) }
	if d.Notes != "" {
		section("Notes")
		b.WriteString(d.Notes + "\n")
	}
	if d.Parent != nil {
		section("Parent")
		fmt.Fprintf(&b, "#%d %s (%s)\n", d.Parent.ID, d.Parent.Title, d.Parent.Status)
	}
	if len(d.SubIssues) > 0 {
		section("Sub-issues")
		for _, s := range d.SubIssues {
			fmt.Fprintf(&b, "- #%d %s (%s)\n", s.ID, s.Title, s.Status)
		}
	}
	if len(d.Links) > 0 {
		section("Links")
		for _, l := range d.Links {
			fmt.Fprintf(&b, "- %s %s", l.Kind, l.Ref)
			if l.URL != "" && l.URL != l.Ref {
				fmt.Fprintf(&b, " %s", l.URL)
			}
			if l.Title != "" {
				fmt.Fprintf(&b, " %q", l.Title)
			}
			if l.State != "" {
				fmt.Fprintf(&b, " (%s)", l.State)
			}
			b.WriteString("\n")
		}
	}
	if len(d.Relations) > 0 {
		section("Relations")
		for _, rel := range d.Relations {
			fmt.Fprintf(&b, "- %s #%d %s (%s)\n", rel.Kind, rel.IssueID, rel.Title, rel.Status)
		}
	}
	if len(d.Comments) > 0 {
		section("Comments")
		for i, c := range d.Comments {
			if i > 0 {
				b.WriteString("\n")
			}
			when := day(c.CreatedAt)
			if !c.EditedAt.IsZero() {
				when += ", edited " + day(c.EditedAt)
			}
			fmt.Fprintf(&b, "### %s\n\n%s\n", when, c.Body)
		}
	}
	fmt.Fprintf(&b, "\n---\ntodos issue %d, revision %d. Read it with get_todo and change it with update_todo.\n", d.ID, d.Revision)
	return b.String()
}
