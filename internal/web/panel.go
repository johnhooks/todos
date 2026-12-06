package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"todos/internal/errs"
	"todos/internal/links"
	"todos/internal/store"
)

// panelData is the issue panel: one issue whole, beside its view's list, or
// the issue page's content. Beside a list it is always there unless hidden,
// holding the issue selected on the page, else the view's remembered one,
// else the list's first; hidden, it is the empty slot a selection swaps.
type panelData struct {
	ID int64
	// ProjectID and ProjectName are the issue's project, for the issue page's
	// trail; none for no project.
	ProjectID   int64
	ProjectName string
	// Missing says the issue does not exist, and Deleted that it is deleted;
	// either draws only that, and Close. Empty is the panel of a list with no
	// issue to show.
	Missing, Deleted, Empty bool
	// Auto is the panel a page load draws, the remembered issue or the list's
	// first, not one chosen on the page; a phone leaves it out, as it would
	// push the list down. Selected is one chosen on the page, which the
	// extension names on every request so list swaps keep it.
	Auto, Selected bool
	// Row is the issue's actions as its row draws them, placed in the panel.
	Row        issueRow
	Title      string
	Status     store.Status
	Priority   store.Priority
	Properties []panelProperty
	Links      []linkRow
	Notes      string
	Parent     *panelIssue
	SubIssues  []panelIssue
	SubClosed  int
	Blocks     []panelIssue
	BlockedBy  []panelIssue
	Comments   []panelComment
	// PickedSince is the day it was picked when that is before today, which
	// the head says beside unpick, as a carried-over row does.
	PickedSince string
	// Close hides the panel, as the header's toggle does.
	Close panelToggle
	// Live is the page's own panel, with the id a selection targets; Inert
	// draws it from made-up data with nothing linked. Fragment is the panel
	// answered alone, whose heading takes focus.
	Live, Inert, Fragment bool
	// OOB carries the panel out of band in a list fragment. Page draws the
	// issue page's content instead of the panel beside a list.
	OOB, Page bool
}

// Shown reports whether the panel is drawn: an issue, found or not, or the
// empty list's.
func (d panelData) Shown() bool { return d.ID != 0 || d.Empty }

// Heading is the panel's heading and its name: the issue's title, or what
// became of it.
func (d panelData) Heading() string {
	switch {
	case d.Missing:
		return fmt.Sprintf("Issue %d was not found", d.ID)
	case d.Deleted:
		return fmt.Sprintf("Issue %d is deleted", d.ID)
	case d.Empty:
		return "No issue to show"
	}
	return d.Title
}

// more names what only the issue page holds, its notes and comments, for the
// panel's line pointing there; empty when it has neither.
func (d panelData) more() string {
	var parts []string
	if d.Notes != "" {
		parts = append(parts, "Notes")
	}
	switch n := len(d.Comments); {
	case n == 1:
		parts = append(parts, "1 comment")
	case n > 1:
		parts = append(parts, fmt.Sprintf("%d comments", n))
	}
	return strings.Join(parts, " and ")
}

// announcement is the panel read aloud once it is swapped in.
func (d panelData) announcement() string {
	switch {
	case !d.Shown():
		return "Issue panel hidden"
	case d.Missing || d.Deleted || d.Empty:
		return d.Heading()
	}
	return fmt.Sprintf("Issue %d, %s", d.ID, d.Title)
}

// panelProperty is one label and its value. Muted is a value saying the
// property has none; Kind marks it waiting or alert, as a row's detail.
type panelProperty struct {
	Label, Value string
	Muted        bool
	Kind         string
	Color        store.ProjectColor
}

// class marks a value that says there is none, or one that is waiting or
// needs attention.
func (pr panelProperty) class() string {
	switch {
	case pr.Muted:
		return "issue-panel__none"
	case pr.Kind != "":
		return "issue-panel__value--" + pr.Kind
	}
	return ""
}

// panelIssue is another issue the panel names: its parent, a sub-issue or a
// relation, linked to its page and, beside a list, selecting it.
type panelIssue struct {
	ID     int64
	Title  string
	Status store.Status
}

type panelComment struct {
	Body, When string
}

// newPanel is d whole on now's day, its actions returning to ret and placed
// in the panel or, for the issue page, the page.
func newPanel(d store.IssueDetail, now time.Time, color store.ProjectColor, ret string, place string) panelData {
	p := panelData{ID: d.ID, ProjectID: d.ProjectID, ProjectName: d.ProjectName, Title: d.Title, Status: d.Status, Priority: d.Priority, Notes: d.Notes, Close: hideToggle(ret), Live: true, Page: place == placePage}
	p.Row = newIssueRow(d, now, color, func(string) bool { return false })
	p.Row.Return, p.Row.Place = ret, place
	p.Properties = panelProperties(d, now, color)
	if d.TodaySince != "" && d.TodaySince < now.Format(time.DateOnly) {
		p.PickedSince = d.TodaySince
	}
	for _, l := range d.Links {
		lr := linkRow{Ref: l.Ref}
		if l.Kind != links.File {
			lr.URL = l.URL
		}
		p.Links = append(p.Links, lr)
	}
	named := func(id int64, title string, status store.Status) panelIssue {
		return panelIssue{ID: id, Title: title, Status: status}
	}
	if d.Parent != nil && d.Parent.DeletedAt.IsZero() {
		pi := named(d.Parent.ID, d.Parent.Title, d.Parent.Status)
		p.Parent = &pi
	}
	for _, sub := range d.SubIssues {
		p.SubIssues = append(p.SubIssues, named(sub.ID, sub.Title, sub.Status))
		if sub.Status == store.StatusDone || sub.Status == store.StatusDropped {
			p.SubClosed++
		}
	}
	for _, rel := range d.Relations {
		switch {
		case rel.Kind == store.RelationBlocks:
			p.Blocks = append(p.Blocks, named(rel.IssueID, rel.Title, rel.Status))
		// A closed blocker no longer blocks, as BlockedBy leaves it out.
		case rel.Kind == store.RelationBlockedBy && rel.Status != store.StatusDone && rel.Status != store.StatusDropped:
			p.BlockedBy = append(p.BlockedBy, named(rel.IssueID, rel.Title, rel.Status))
		}
	}
	for _, c := range d.Comments {
		p.Comments = append(p.Comments, panelComment{Body: c.Body, When: moment(c.CreatedAt, now)})
	}
	return p
}

// panelProperties are the panel's labelled values, every one in its fixed order,
// whatever a row shows. A value the issue lacks says so. Status, priority and
// the pick are the head's, so they are not repeated here.
func panelProperties(d store.IssueDetail, now time.Time, color store.ProjectColor) []panelProperty {
	today := now.Format(time.DateOnly)
	var out []panelProperty
	add := func(label, value, none string) {
		if value == "" {
			out = append(out, panelProperty{Label: label, Value: none, Muted: true})
			return
		}
		out = append(out, panelProperty{Label: label, Value: value})
	}
	add("Project", d.ProjectName, "No project")
	out[len(out)-1].Color = color
	add("Labels", strings.Join(d.Labels, ", "), "No labels")
	switch {
	case len(d.WaitingOn) > 0:
		out = append(out, panelProperty{Label: "Waiting on", Value: names(d.WaitingOn), Kind: "waiting"})
	case d.Status == store.StatusWaiting:
		out = append(out, panelProperty{Label: "Waiting on", Value: "Waiting, on no one named", Kind: "waiting"})
	default:
		add("Waiting on", "", "No one")
	}
	add("Owed to", names(d.OwedTo), "No one")
	add("Due date", d.DueOn, "No due date")
	if d.DueOn != "" && d.DueOn < today {
		out[len(out)-1].Kind = "alert"
	}
	snoozed := ""
	if d.SnoozedUntil > today {
		snoozed = d.SnoozedUntil
	}
	add("Snoozed until", snoozed, "Not snoozed")
	doing := ""
	switch {
	case !d.DoingSince.IsZero():
		doing = since(d.DoingSince, now) + ", " + doingTime(d.DoingTime) + " in all"
	case d.DoingTime > 0:
		doing = "Not doing, " + doingTime(d.DoingTime) + " in all"
	}
	add("Doing since", doing, "Not doing")
	stamp := func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return moment(t, now)
	}
	add("Created", stamp(d.CreatedAt), "")
	add("Updated", stamp(d.UpdatedAt), "")
	add("Closed", stamp(d.ClosedAt), "Not closed")
	add("Source", d.Source, "No source")
	return out
}

// moment is t on the page's clock, to the minute.
func moment(t, now time.Time) string { return t.In(now.Location()).Format("2006-01-02 15:04") }

// doingTime is a span of doing to the minute.
func doingTime(d time.Duration) string {
	m := int(d.Minutes())
	switch {
	case m < 1:
		return "under a minute"
	case m < 60:
		return fmt.Sprintf("%dm", m)
	case m%60 == 0:
		return fmt.Sprintf("%dh", m/60)
	}
	return fmt.Sprintf("%dh %dm", m/60, m%60)
}

// panel reads issue id whole for a view's panel, its actions returning to
// ret. An issue that does not exist or is deleted is a panel saying so, not
// an error: a selection or a remembered one may be old.
func (p *pages) panel(ctx context.Context, id int64, ret string) (panelData, error) {
	d, err := p.svc.GetIssue(ctx, id)
	if errors.Is(err, errs.IssueNotFound) {
		return panelData{ID: id, Missing: true, Close: hideToggle(ret), Live: true}, nil
	}
	if err != nil {
		return panelData{}, err
	}
	if !d.DeletedAt.IsZero() {
		return panelData{ID: id, Deleted: true, Close: hideToggle(ret), Live: true}, nil
	}
	color, err := p.projectColor(ctx, d.ProjectID)
	if err != nil {
		return panelData{}, err
	}
	return newPanel(d, p.now(), color, ret, placePanel), nil
}

// projectColor is project id's colour, none for no project or one purged.
func (p *pages) projectColor(ctx context.Context, id int64) (store.ProjectColor, error) {
	if id == 0 {
		return "", nil
	}
	proj, err := p.svc.GetProject(ctx, id)
	if err != nil && !errors.Is(err, errs.ProjectNotFound) {
		return "", err
	}
	return proj.Color, nil
}

// selectedHeader names the issue selected on the page, which the extension
// sends with every request; 0 when it names none or is malformed, since it
// only chooses what to draw.
const selectedHeader = "Todos-Issue"

func selectedIssue(r *http.Request) int64 {
	id, err := positiveNumber(r.Header.Get(selectedHeader))
	if err != nil {
		return 0
	}
	return id
}

// selectionKey is the preference holding a view's remembered selection.
func selectionKey(at view) string { return "selected:" + at.Path }

// viewPanel is the panel a view draws beside rows: the issue selected on the
// page, shown even while the panel is hidden, since choosing it asked for it;
// else, unless hidden, the view's remembered issue while it exists, the
// first row's issue, or that there is none.
func (p *pages) viewPanel(ctx context.Context, r *http.Request, at view, rows []issueRow, ret string) (panelData, error) {
	if id := selectedIssue(r); id != 0 {
		d, err := p.panel(ctx, id, ret)
		d.Selected = true
		return d, err
	}
	hidden, err := p.panelHidden(ctx)
	switch {
	case err != nil:
		return panelData{}, err
	case hidden:
		return panelData{Live: true}, nil
	}
	if v, ok, err := p.prefs.Preference(ctx, selectionKey(at)); err != nil {
		return panelData{}, err
	} else if id, e := positiveNumber(v); ok && e == nil {
		d, err := p.panel(ctx, id, ret)
		if err != nil || !d.Missing && !d.Deleted {
			d.Auto = true
			return d, err
		}
	}
	if len(rows) == 0 {
		return panelData{Empty: true, Auto: true, Close: hideToggle(ret), Live: true}, nil
	}
	d, err := p.panel(ctx, rows[0].ID, ret)
	d.Auto = true
	return d, err
}

// selectIssue answers a selection: the issue's panel alone and the status
// text. Its actions return to the page it was asked from. A choice made on a
// view's page is remembered for that view.
func (p *pages) selectIssue(w http.ResponseWriter, r *http.Request) {
	id, ok := issueID(w, r)
	if !ok {
		return
	}
	ret := currentAddress(r)
	d, err := p.panel(r.Context(), id, ret)
	if err != nil {
		fail(w, r, err)
		return
	}
	d.Selected, d.Fragment = true, true
	p.rememberSelection(r, id)
	render(w, r, http.StatusOK, issuePanelFragment(d))
}

// currentAddress is the page the request was made from, where an action in
// its answer returns: htmx names it, and returnPath keeps it to our pages.
func currentAddress(r *http.Request) string {
	u, err := url.Parse(r.Header.Get("HX-Current-URL"))
	if err != nil {
		return returnPath("")
	}
	return returnPath(u.RequestURI())
}

// rememberSelection saves id as the selection of the view the request came
// from, only for a choice htmx made on a view's page, as remember saves a
// view's state. A failed write is the store's to log.
func (p *pages) rememberSelection(r *http.Request, id int64) {
	if !fragmentRequest(r) || r.Header.Get("Todos-View-Choice") != "true" {
		return
	}
	u, err := url.Parse(r.Header.Get("HX-Current-URL"))
	if err != nil {
		return
	}
	at, ok := viewAt(u.Path)
	if !ok {
		return
	}
	_ = p.prefs.SetPreference(r.Context(), selectionKey(at), strconv.FormatInt(id, 10))
}

// panelKey is the preference that hides the panel on every view.
const panelKey = "panel"

func (p *pages) panelHidden(ctx context.Context) (bool, error) {
	v, _, err := p.prefs.Preference(ctx, panelKey)
	return v == "hidden", err
}

// panelToggle is the form that hides or shows the panel, in the header and,
// as Close, in the panel. Next is the view it returns to.
type panelToggle struct {
	Hide bool
	Next string
}

// name says what the toggle does.
func (t panelToggle) name() string {
	if t.Hide {
		return "Hide the issue panel"
	}
	return "Show the issue panel"
}

func hideToggle(next string) panelToggle { return panelToggle{Hide: true, Next: next} }

// panelToolClass marks the header's toggle while the panel shows, as a set
// Filter or Display is marked.
func panelToolClass(t panelToggle) string {
	if t.Hide {
		return "tool tool--on"
	}
	return "tool"
}

// toggleFor is the header's toggle for a panel that is shown or hidden.
func toggleFor(panel panelData, ret string) panelToggle {
	if panel.Shown() {
		return hideToggle(ret)
	}
	return panelToggle{Next: ret}
}

// setPanel hides or shows the panel on every view and returns to next. It
// records no history: how the pages are set up is not a change to the list.
func (p *pages) setPanel(w http.ResponseWriter, r *http.Request) {
	value := ""
	switch r.PostFormValue("state") {
	case "hide":
		value = "hidden"
	case "show":
	default:
		refuse(w, r, "Could not change the panel", errs.Field("state", "Use hide or show."))
		return
	}
	if err := p.prefs.SetPreference(r.Context(), panelKey, value); err != nil {
		fail(w, r, err)
		return
	}
	http.Redirect(w, r, returnPath(r.PostFormValue("next")), http.StatusSeeOther)
}

// outOfBand is d carried in a list fragment, so a pick, a status or priority
// change or a filter refreshes the panel with the list.
func outOfBand(d panelData) panelData {
	d.OOB = true
	return d
}

func itoa(id int64) string { return strconv.FormatInt(id, 10) }
