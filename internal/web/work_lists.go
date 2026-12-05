package web

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
	"todos/internal/store"
)

type selectOption struct{ ID, Name string }
type workListData struct {
	Path, Title, Search, Project, Person string
	Projects, People                     []selectOption
	Issues                               []issueRow
	Page, TotalPages, Total              int
	Prev, Next, First                    string
	// Live is the page's own panel; see todayData.
	Live bool
}

// Bar is the panel's bar: its name and how many issues the filters match.
func (d workListData) Bar() barData {
	return barData{Name: d.Title, Count: fmt.Sprintf("%d found", d.Total)}
}

// readWorkSelection accepts only the four public URL inputs. Fixed membership
// is constructed separately so a query string cannot replace it.
func readWorkSelection(r *http.Request) (workListData, query.View, error) {
	d := workListData{Path: r.URL.Path, Title: "Backlog", Page: 1, Live: true}
	status := store.StatusOpen
	if d.Path == "/someday" {
		d.Title = "Someday"
		status = store.StatusSomeday
	}
	v := query.View{Page: 1, PerPage: 30, Filters: []query.Filter{query.Is("status", status), query.Is("deleted", false), query.Is("snoozed", false)}}
	if status == store.StatusOpen {
		v.Filters = append(v.Filters, query.Is("today", false))
	}
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return d, v, errs.Field("query", "The query string is malformed.")
	}
	for key, vs := range values {
		if key != "q" && key != "project" && key != "person" && key != "page" {
			return d, v, errs.Field(key, "Unsupported filter.")
		}
		if len(vs) != 1 {
			return d, v, errs.Field(key, "Supply this input once.")
		}
		val := vs[0]
		switch key {
		case "q":
			d.Search = val
			v.Search = val
		case "project", "person":
			if val == "" {
				continue
			}
			id, e := positiveNumber(val)
			if e != nil {
				return d, v, errs.Field(key, "Use a positive integer ID.")
			}
			if key == "project" {
				d.Project = strconv.FormatInt(id, 10)
			} else {
				d.Person = strconv.FormatInt(id, 10)
			}
			field := key
			if key == "project" {
				field = "project_id"
			}
			v.Filters = append(v.Filters, query.Is(field, id))
		case "page":
			n, e := positiveNumber(val)
			if e != nil || n-1 > int64(math.MaxInt/30) {
				return d, v, errs.Field("page", "Use a positive page number within range.")
			}
			d.Page = int(n)
			v.Page = d.Page
		}
	}
	return d, v, nil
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

func (d workListData) pageURL(page int) string {
	q := url.Values{}
	if d.Search != "" {
		q.Set("q", d.Search)
	}
	if d.Project != "" {
		q.Set("project", d.Project)
	}
	if d.Person != "" {
		q.Set("person", d.Person)
	}
	q.Set("page", strconv.Itoa(page))
	return d.Path + "?" + q.Encode()
}

func (p *pages) workList(w http.ResponseWriter, r *http.Request) {
	d, v, err := readWorkSelection(r)
	if err != nil {
		workListError(w, r, err)
		return
	}
	found, err := p.svc.ListIssues(r.Context(), v)
	if err != nil {
		workListError(w, r, err)
		return
	}
	d.Total, d.TotalPages = found.Total, found.TotalPages
	// A pick can empty the last page, so the page a boosted form returns to may
	// no longer exist. An empty list has 0 pages and its page to show is 1.
	if last := max(d.TotalPages, 1); d.Page > last {
		http.Redirect(w, r, d.pageURL(last), http.StatusFound)
		return
	}
	d.First = d.pageURL(1)
	if d.Page > 1 {
		d.Prev = d.pageURL(d.Page - 1)
	}
	if d.Page < d.TotalPages {
		d.Next = d.pageURL(d.Page + 1)
	}
	if err = p.workOptions(r.Context(), &d); err != nil {
		fail(w, r, err)
		return
	}
	colors := map[int64]store.ProjectColor{}
	now := p.now()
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
		if !whole.DeletedAt.IsZero() {
			continue
		}
		if d.Path == "/someday" {
			if whole.Status != store.StatusSomeday {
				continue
			}
		} else if whole.Status != store.StatusOpen || whole.TodaySince != "" || whole.SnoozedUntil > now.Format(time.DateOnly) {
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
		row := newIssueRow(whole, now, colors[whole.ProjectID])
		if d.Path == "/someday" {
			for _, rel := range whole.Relations {
				if rel.Kind == store.RelationBlocks {
					row.Details = append(row.Details, detail{Text: fmt.Sprintf("blocks %d: %s", rel.IssueID, rel.Title), Kind: "alert"})
				}
			}
		}
		row.Return = r.URL.RequestURI()
		d.Issues = append(d.Issues, row)
	}
	if fragmentRequest(r) {
		render(w, r, http.StatusOK, workListFragment(d))
		return
	}
	render(w, r, http.StatusOK, workListPage(d))
}

func workListError(w http.ResponseWriter, r *http.Request, err error) {
	if !errors.Is(err, errs.Invalid) {
		fail(w, r, err)
		return
	}
	_, message := errs.Public(err)
	field := errs.FieldOf(err)
	if field == "search" {
		field = "q"
	}
	problemPage(w, r, http.StatusBadRequest, problemData{Title: "Invalid filter", Message: field + ": " + message})
}

// Options deliberately ask for every live entity, including closed projects.
// A selected tombstone or unknown ID remains selected without widening the list.
func (p *pages) workOptions(ctx context.Context, d *workListData) error {
	projects, err := p.svc.ListProjects(ctx, query.View{PerPage: query.EveryMatch, Filters: []query.Filter{query.IsAny("status", store.ProjectStatuses()), query.Is("deleted", false)}})
	if err != nil {
		return err
	}
	found := d.Project == ""
	for _, pr := range projects.Items {
		id := strconv.FormatInt(pr.ID, 10)
		d.Projects = append(d.Projects, selectOption{id, pr.Name})
		found = found || id == d.Project
	}
	if !found {
		id, _ := strconv.ParseInt(d.Project, 10, 64)
		pr, e := p.svc.GetProject(ctx, id)
		name := "Project #" + d.Project
		if e == nil {
			name = pr.Name
			if !pr.DeletedAt.IsZero() {
				name += " (deleted)"
			}
		} else if !errors.Is(e, errs.ProjectNotFound) {
			return e
		}
		d.Projects = append(d.Projects, selectOption{d.Project, name})
	}
	people, err := p.svc.ListPeople(ctx, query.View{PerPage: query.EveryMatch, Filters: []query.Filter{query.Is("deleted", false)}})
	if err != nil {
		return err
	}
	found = d.Person == ""
	for _, person := range people.Items {
		id := strconv.FormatInt(person.ID, 10)
		d.People = append(d.People, selectOption{id, person.Name})
		found = found || id == d.Person
	}
	if !found {
		id, _ := strconv.ParseInt(d.Person, 10, 64)
		person, e := p.svc.GetPerson(ctx, id)
		name := "Person #" + d.Person
		if e == nil {
			name = person.Name
			if !person.DeletedAt.IsZero() {
				name += " (deleted)"
			}
		} else if !errors.Is(e, errs.PersonNotFound) {
			return e
		}
		d.People = append(d.People, selectOption{d.Person, name})
	}
	return nil
}
