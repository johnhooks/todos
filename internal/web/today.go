package web

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"todos/internal/errs"
	"todos/internal/links"
	"todos/internal/store"
)

type todayData struct {
	Day    string
	Header headerData
	// Filtered counts the picks that match rather than every pick.
	Filtered bool
	Issues   []issueRow
	// Closed is what was marked done or dropped today, picked or not, newest
	// first: a record of the day, drawn folded under the picks.
	Closed []closedRow
	// FoldOpen draws the fold open, as the design page shows it.
	FoldOpen bool
	// Live is the page's own panel, which a dialog's form can name as its
	// target; the design page and experiments draw several, so none has the id.
	Live bool
	// Panel is the issue beside the list, or the empty slot.
	Panel panelData
}

// Bar is Today's bar: its name, the day and how many are picked.
func (d todayData) Bar() barData {
	count := fmt.Sprintf("%d picked", len(d.Issues))
	if d.Filtered {
		count = fmt.Sprintf("%d match", len(d.Issues))
	}
	return barData{Name: "Today", Day: d.Day, Count: count}
}

// doing and next are the picks of Today's Doing and Next groups, each in the
// store's order.
func (d todayData) doing() []issueRow {
	return slices.DeleteFunc(slices.Clone(d.Issues), func(r issueRow) bool { return !r.Doing })
}

func (d todayData) next() []issueRow {
	return slices.DeleteFunc(slices.Clone(d.Issues), func(r issueRow) bool { return r.Doing })
}

// closedRow is one issue closed today, as the fold lists it.
type closedRow struct {
	ID     int64
	Title  string
	Status store.Status
}

// issueRow is one issue as the issue block shows it.
type issueRow struct {
	ID       int64
	Priority store.Priority // empty when it has none
	Status   store.Status
	Title    string
	Doing    bool
	Details  []detail
	Links    []linkRow
	Notes    string
	// Pickable and Unpickable say which pick action the row offers, mirroring
	// what the store accepts so a button is not offered only to be refused.
	Pickable   bool
	Unpickable bool
	// Return is the page's own path and query, where an action sends the
	// browser back. Inert draws the actions disabled, for made-up issues.
	Return string
	Inert  bool
	// HideID, HideStatus and HidePriority leave out a part whose property is
	// off, so a row the design page makes up shows them all.
	HideID, HideStatus, HidePriority bool
	// Selectable makes the title select the issue on a view's page, and link
	// to its page without script; Opened marks the row whose issue the panel
	// holds.
	Selectable, Opened bool
	// Place draws the actions in the issue panel or on the issue page instead
	// of the row. Copy counts a row's earlier copies in a grouped list, where
	// an issue under two labels is listed twice, so each copy's menus have ids
	// of their own.
	Place string
	Copy  int
}

// Where a row's actions are drawn besides the row itself.
const (
	placePanel = "panel"
	placePage  = "page"
)

// priorityMenuID and statusMenuID name the row's menus; the panel's and the
// issue page's copies have their own, so none shares an id.
func (r issueRow) priorityMenuID() string { return priorityMenuID(r.ID) + r.suffix() }
func (r issueRow) statusMenuID() string   { return statusMenuID(r.ID) + r.suffix() }

func (r issueRow) suffix() string {
	s := ""
	if r.Place != "" {
		s = "-" + r.Place
	}
	if r.Copy > 0 {
		s += "-" + strconv.Itoa(r.Copy+1)
	}
	return s
}

// target is what an action's answer replaces: the row's own list panel; from
// the issue panel, which no section holds, the list by its id; and on the
// issue page, the page's issue.
func (r issueRow) target() string {
	switch r.Place {
	case placePanel:
		return "#list"
	case placePage:
		return "#issue"
	}
	return "closest section"
}

// issuePath is an issue's page.
func issuePath(id int64) string { return "/issues/" + strconv.FormatInt(id, 10) }

// detail is one of a row's details. Kind marks it waiting or alert, and a
// project's detail carries the project's colour.
type detail struct {
	Text  string
	Kind  string
	Color store.ProjectColor
	// prop is the property that shows it.
	prop string
}

type linkRow struct {
	Ref string
	URL string // empty for a file, which a page served over http cannot open
}

// today lists every pick at once, as todos today does: a Today long enough to
// page is a plan gone wrong. Each pick is read whole for its links.
func (p *pages) today(w http.ResponseWriter, r *http.Request) {
	at, _ := viewAt("/today")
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
	picks, err := p.svc.ListIssues(r.Context(), f.view(now.Format(time.DateOnly)))
	if err != nil {
		workListError(w, r, err)
		return
	}
	options, err := p.filterOptions(r.Context(), f)
	if err != nil {
		fail(w, r, err)
		return
	}
	data := todayData{Day: now.Format(time.DateOnly), Live: true, Filtered: f.Filtered()}
	data.Header = f.header("Today", data.Day, options)
	colors := map[int64]store.ProjectColor{}
	for _, is := range picks.Items {
		d, err := p.svc.GetIssue(r.Context(), is.ID)
		// The list and detail reads are not one snapshot. Closing, snoozing
		// or unpicking clears TodaySince; leave those out too.
		if errors.Is(err, errs.IssueNotFound) || err == nil && (!d.DeletedAt.IsZero() || !at.holds(d, data.Day) || !f.keeps(d, data.Day)) {
			continue
		}
		if err != nil {
			fail(w, r, err)
			return
		}
		if _, read := colors[d.ProjectID]; d.ProjectID != 0 && !read {
			proj, err := p.svc.GetProject(r.Context(), d.ProjectID)
			// A project purged since the issue was read leaves the row without
			// a colour, as a pick gone since the list leaves no row.
			if err != nil && !errors.Is(err, errs.ProjectNotFound) {
				fail(w, r, err)
				return
			}
			colors[d.ProjectID] = proj.Color
		}
		data.Issues = append(data.Issues, newIssueRow(d, now, colors[d.ProjectID], f.Shows))
	}
	for i := range data.Issues {
		data.Issues[i].Return = r.URL.RequestURI()
		data.Issues[i].Selectable = true
	}
	if data.Panel, err = p.viewPanel(r.Context(), r, at, append(data.doing(), data.next()...), r.URL.RequestURI()); err != nil {
		fail(w, r, err)
		return
	}
	for i := range data.Issues {
		data.Issues[i].Opened = data.Issues[i].ID == data.Panel.ID
	}
	data.Header.Panel = toggleFor(data.Panel, r.URL.RequestURI())
	closed, err := p.svc.ListIssues(r.Context(), f.closedToday(data.Day))
	if err != nil {
		fail(w, r, err)
		return
	}
	for _, is := range closed.Items {
		data.Closed = append(data.Closed, closedRow{ID: is.ID, Title: is.Title, Status: is.Status})
	}
	if fragmentRequest(r) {
		render(w, r, http.StatusOK, todayFragment(data))
		return
	}
	render(w, r, http.StatusOK, todayPage(data))
}

// newIssueRow is d as a row on now's day with only the parts and details shows
// lets through, in the properties' order. A doing issue's details start with
// since when it has been doing.
func newIssueRow(d store.IssueDetail, now time.Time, color store.ProjectColor, shows func(string) bool) issueRow {
	row := issueRow{ID: d.ID, Title: d.Title, Status: d.Status, Doing: d.Status == store.StatusDoing,
		HideID: !shows("id"), HideStatus: !shows("status"), HidePriority: !shows("priority")}
	if !d.DoingSince.IsZero() && shows("doing") {
		row.Details = append(row.Details, detail{Text: "doing since " + since(d.DoingSince, now)})
	}
	for _, dt := range details(d, now, color) {
		if shows(dt.prop) {
			row.Details = append(row.Details, dt)
		}
	}
	if d.Priority != store.PriorityNone {
		row.Priority = d.Priority
	}
	row.Pickable = d.TodaySince == "" && (d.Status == store.StatusOpen || d.Status == store.StatusWaiting)
	row.Unpickable = d.TodaySince != "" && d.Status != store.StatusDoing
	if shows("links") {
		for _, l := range d.Links {
			lr := linkRow{Ref: l.Ref}
			if l.Kind != links.File {
				lr.URL = l.URL
			}
			row.Links = append(row.Links, lr)
		}
	}
	if shows("notes") {
		row.Notes = d.Notes
	}
	return row
}

// details are the command line's, in its order, with its status column as
// waiting, then the ones only a page shows: what it blocks, and the
// properties no row showed before. A pick's day shows only once it has carried
// over. Waiting is marked as waiting, and what needs attention, an overdue due
// date, a blocker or what it blocks, as alert. Each carries the property that
// shows it.
func details(is store.IssueDetail, now time.Time, color store.ProjectColor) []detail {
	today := now.Format(time.DateOnly)
	day := func(t time.Time) string { return t.In(now.Location()).Format(time.DateOnly) }
	var d []detail
	add := func(cond bool, prop, kind, format string, args ...any) {
		if cond {
			d = append(d, detail{Text: fmt.Sprintf(format, args...), Kind: kind, prop: prop})
		}
	}
	due := ""
	if is.DueOn < today {
		due = "alert"
	}
	blockers := make([]string, len(is.BlockedBy))
	for i, id := range is.BlockedBy {
		blockers[i] = strconv.FormatInt(id, 10)
	}
	add(is.Status == store.StatusWaiting && len(is.WaitingOn) == 0, "waiting", "waiting", "waiting")
	add(is.DueOn != "", "due", due, "due %s", is.DueOn)
	add(len(is.WaitingOn) > 0, "waiting", "waiting", "waiting on %s", names(is.WaitingOn))
	add(len(is.OwedTo) > 0, "owed", "", "owed to %s", names(is.OwedTo))
	add(is.TodaySince != "" && is.TodaySince < today, "picked", "", "picked %s", is.TodaySince)
	if is.ProjectName != "" {
		d = append(d, detail{Text: "project " + is.ProjectName, Color: color, prop: "project"})
	}
	add(len(is.Labels) > 0, "labels", "", "labels %s", strings.Join(is.Labels, " "))
	add(len(blockers) > 0, "blockers", "alert", "blocked by %s", strings.Join(blockers, " "))
	for _, rel := range is.Relations {
		add(rel.Kind == store.RelationBlocks, "blocks", "alert", "blocks %d: %s", rel.IssueID, rel.Title)
	}
	add(is.SubIssueCount > 0, "subissues", "", "sub-issues %d/%d", is.SubIssueClosedCount, is.SubIssueCount)
	add(is.CommentCount == 1, "comments", "", "1 comment")
	add(is.CommentCount > 1, "comments", "", "%d comments", is.CommentCount)
	add(is.SnoozedUntil > today, "snoozed", "", "snoozed until %s", is.SnoozedUntil)
	add(!is.CreatedAt.IsZero(), "created", "", "created %s", day(is.CreatedAt))
	add(!is.UpdatedAt.IsZero(), "updated", "", "updated %s", day(is.UpdatedAt))
	add(!is.ClosedAt.IsZero(), "closed", "", "closed %s", day(is.ClosedAt))
	add(is.Source != "", "source", "", "source %s", is.Source)
	return d
}

// since is t on the page's clock, with its date only when it is not now's.
func since(t, now time.Time) string {
	t = t.In(now.Location())
	if t.Format(time.DateOnly) == now.Format(time.DateOnly) {
		return t.Format("15:04")
	}
	return t.Format("2006-01-02 15:04")
}

func names(refs []store.PersonRef) string {
	out := make([]string, len(refs))
	for i, r := range refs {
		out[i] = r.Name
	}
	return strings.Join(out, ", ")
}
