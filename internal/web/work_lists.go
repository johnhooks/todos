package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
	"todos/internal/store"
)

type workListData struct {
	Path, Title             string
	Header                  headerData
	Issues                  []issueRow
	Page, TotalPages, Total int
	Prev, Next, First       string
	// Groups is a grouped list's groups, which offers no paging; nil when the
	// list is not grouped.
	Groups []issueGroup
	// Live is the page's own panel; see todayData.
	Live bool
	// Panel is the issue beside the list, or the empty slot.
	Panel panelData
}

// Bar is the panel's bar: its name and how many issues the filters match. The
// name is read out with a swap; the header shows it.
func (d workListData) Bar() barData {
	return barData{Name: d.Title, Count: fmt.Sprintf("%d found", d.Total)}
}

func positiveNumber(s string) (int64, error) {
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, errs.Field("number", "Use digits only.")
		}
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 1 {
		return 0, errs.Field("number", "Use a positive integer.")
	}
	return n, nil
}

func (p *pages) workList(w http.ResponseWriter, r *http.Request) {
	at, _ := viewAt(r.URL.Path)
	if p.restore(w, r, at) {
		return
	}
	f, err := parseFilters(r.URL.RawQuery, at)
	if err != nil {
		workListError(w, r, err)
		return
	}
	p.remember(r, at, f)
	now := p.now()
	day := now.Format(time.DateOnly)
	d := workListData{Path: at.Path, Title: at.Name, Page: f.Page, Live: true}
	found, err := p.svc.ListIssues(r.Context(), f.view(day))
	if err != nil {
		workListError(w, r, err)
		return
	}
	d.Total, d.TotalPages = found.Total, found.TotalPages
	// A pick can empty the last page, so the page a boosted form returns to may
	// no longer exist. An empty list has 0 pages and its page to show is 1.
	if last := max(d.TotalPages, 1); d.Page > last {
		http.Redirect(w, r, f.pageURL(last), http.StatusFound)
		return
	}
	if f.Group == "" {
		d.First = f.pageURL(1)
		if d.Page > 1 {
			d.Prev = f.pageURL(d.Page - 1)
		}
		if d.Page < d.TotalPages {
			d.Next = f.pageURL(d.Page + 1)
		}
	}
	options, err := p.filterOptions(r.Context(), f)
	if err != nil {
		fail(w, r, err)
		return
	}
	d.Header = f.header(at.Name, "", options)
	colors := map[int64]store.ProjectColor{}
	var details []store.IssueDetail
	for _, is := range found.Items {
		whole, e := p.svc.GetIssue(r.Context(), is.ID)
		if errors.Is(e, errs.IssueNotFound) {
			continue
		}
		if e != nil {
			fail(w, r, e)
			return
		}
		// The detail read may be newer than the list. Do not show work that has
		// moved out of this list in the meantime. Totals describe the list read.
		if !whole.DeletedAt.IsZero() || !at.holds(whole, day) || !f.keeps(whole, day) {
			continue
		}
		if whole.ProjectID != 0 {
			if _, ok := colors[whole.ProjectID]; !ok {
				proj, e := p.svc.GetProject(r.Context(), whole.ProjectID)
				if e != nil && !errors.Is(e, errs.ProjectNotFound) {
					fail(w, r, e)
					return
				}
				colors[whole.ProjectID] = proj.Color
			}
		}
		row := newIssueRow(whole, now, colors[whole.ProjectID], f.Shows)
		row.Return = r.URL.RequestURI()
		row.Selectable = true
		d.Issues = append(d.Issues, row)
		details = append(details, whole)
	}
	drawn := d.Issues
	if g, ok := groupingAt(f.Group); ok {
		d.Groups = group(g, d.Issues, details, day)
		drawn = nil
		for _, gr := range d.Groups {
			drawn = append(drawn, gr.Rows...)
		}
	}
	if d.Panel, err = p.viewPanel(r.Context(), r, at, drawn, r.URL.RequestURI()); err != nil {
		fail(w, r, err)
		return
	}
	for i := range d.Issues {
		d.Issues[i].Opened = d.Issues[i].ID == d.Panel.ID
	}
	for _, gr := range d.Groups {
		for i := range gr.Rows {
			gr.Rows[i].Opened = gr.Rows[i].ID == d.Panel.ID
		}
	}
	d.Header.Panel = toggleFor(d.Panel, r.URL.RequestURI())
	if fragmentRequest(r) {
		render(w, r, http.StatusOK, workListFragment(d))
		return
	}
	render(w, r, http.StatusOK, workListPage(d))
}

// workListError names the search by its URL input, q, which the view calls
// search.
func workListError(w http.ResponseWriter, r *http.Request, err error) {
	if code, message := errs.Public(err); code == errs.Invalid && errs.FieldOf(err) == "search" {
		err = errs.Field("q", message)
	}
	refuse(w, r, "Invalid filter", err)
}

// filterOptions reads every project and person that is not deleted, and every
// label, for the popover. A project or person the request names that is
// deleted keeps its name, marked so; one that does not exist is named by its
// id where it is drawn.
func (p *pages) filterOptions(ctx context.Context, f filterSet) (filterOptions, error) {
	var o filterOptions
	projects, err := p.svc.ListProjects(ctx, query.View{PerPage: query.EveryMatch, Filters: []query.Filter{query.IsAny("status", store.ProjectStatuses()), query.Is("deleted", false)}})
	if err != nil {
		return o, err
	}
	for _, pr := range projects.Items {
		o.Projects = append(o.Projects, choice{Value: strconv.FormatInt(pr.ID, 10), Name: pr.Name, Word: pr.Name, Color: pr.Color})
	}
	people, err := p.svc.ListPeople(ctx, query.View{PerPage: query.EveryMatch, Filters: []query.Filter{query.Is("deleted", false)}})
	if err != nil {
		return o, err
	}
	for _, person := range people.Items {
		o.People = append(o.People, choice{Value: strconv.FormatInt(person.ID, 10), Name: person.Name, Word: person.Name})
	}
	labels, err := p.svc.ListLabels(ctx)
	if err != nil {
		return o, err
	}
	for _, l := range labels {
		o.Labels = append(o.Labels, choice{Value: l.Name, Name: l.Name, Word: l.Name})
	}
	for _, v := range f.vals["project"] {
		if known(o.Projects, v) {
			continue
		}
		pr, e := p.svc.GetProject(ctx, ids([]string{v})[0])
		if errors.Is(e, errs.ProjectNotFound) {
			continue
		}
		if e != nil {
			return o, e
		}
		name := pr.Name
		if !pr.DeletedAt.IsZero() {
			name += " (deleted)"
		}
		o.Projects = append(o.Projects, choice{Value: v, Name: name, Word: name, Color: pr.Color})
	}
	for _, v := range f.vals["person"] {
		if known(o.People, v) {
			continue
		}
		person, e := p.svc.GetPerson(ctx, ids([]string{v})[0])
		if errors.Is(e, errs.PersonNotFound) {
			continue
		}
		if e != nil {
			return o, e
		}
		name := person.Name
		if !person.DeletedAt.IsZero() {
			name += " (deleted)"
		}
		o.People = append(o.People, choice{Value: v, Name: name, Word: name})
	}
	return o, nil
}

func known(cs []choice, v string) bool {
	for _, c := range cs {
		if c.Value == v {
			return true
		}
	}
	return false
}
