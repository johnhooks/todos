package web

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"todos/internal/errs"
	"todos/internal/links"
	"todos/internal/query"
	"todos/internal/store"
)

type todayData struct {
	Day    string
	Issues []issueRow
}

// issueRow is one issue as the issue block shows it.
type issueRow struct {
	ID       int64
	Priority store.Priority // empty when it has none
	Title    string
	Carried  bool
	Details  []string
	Links    []linkRow
	Notes    string
}

type linkRow struct {
	Ref string
	URL string // empty for a file, which a page served over http cannot open
}

// today lists every pick at once, as todos today does: a Today long enough to
// page is a plan gone wrong. Each pick is read whole for its links.
func (p *pages) today(w http.ResponseWriter, r *http.Request) {
	v := query.View{Filters: []query.Filter{query.Is("today", true)}, PerPage: query.EveryMatch}
	picks, err := p.svc.ListIssues(r.Context(), v)
	if err != nil {
		fail(w, r, err)
		return
	}
	data := todayData{Day: p.now().Format(time.DateOnly)}
	for _, is := range picks.Items {
		d, err := p.svc.GetIssue(r.Context(), is.ID)
		// The list and the reads are not one snapshot, so a pick deleted or
		// purged in between is left out.
		if errors.Is(err, errs.IssueNotFound) || err == nil && !d.DeletedAt.IsZero() {
			continue
		}
		if err != nil {
			fail(w, r, err)
			return
		}
		data.Issues = append(data.Issues, newIssueRow(d, data.Day))
	}
	render(w, r, http.StatusOK, todayPage, data)
}

func newIssueRow(d store.IssueDetail, today string) issueRow {
	row := issueRow{ID: d.ID, Title: d.Title, Notes: d.Notes, Carried: d.TodaySince != "" && d.TodaySince < today}
	if d.Priority != store.PriorityNone {
		row.Priority = d.Priority
	}
	row.Details = details(d.Issue, row.Carried)
	for _, l := range d.Links {
		lr := linkRow{Ref: l.Ref}
		if l.Kind != links.File {
			lr.URL = l.URL
		}
		row.Links = append(row.Links, lr)
	}
	return row
}

// details are the command line's, in its order, with its status column as
// waiting. A pick's day shows only once it has carried over.
func details(is store.Issue, carried bool) []string {
	var d []string
	add := func(cond bool, format string, args ...any) {
		if cond {
			d = append(d, fmt.Sprintf(format, args...))
		}
	}
	add(is.Status == store.StatusWaiting && len(is.WaitingOn) == 0, "waiting")
	add(is.DueOn != "", "due %s", is.DueOn)
	add(len(is.WaitingOn) > 0, "waiting on %s", names(is.WaitingOn))
	add(len(is.OwedTo) > 0, "owed to %s", names(is.OwedTo))
	add(carried, "picked %s", is.TodaySince)
	add(is.ProjectName != "", "project %s", is.ProjectName)
	add(len(is.Labels) > 0, "labels %s", strings.Join(is.Labels, " "))
	return d
}

func names(refs []store.PersonRef) string {
	out := make([]string, len(refs))
	for i, r := range refs {
		out[i] = r.Name
	}
	return strings.Join(out, ", ")
}
