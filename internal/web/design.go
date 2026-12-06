package web

import (
	"bytes"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/a-h/templ"

	"todos/internal/links"
	"todos/internal/store"
)

// designData is the palette and every part the pages draw, by atomic level,
// each in its variations, and the experiments beside them.
type designData struct {
	Roles      []role
	Tokens     []tokenGroup
	Priorities []store.Priority
	Colors     []store.ProjectColor
	Day        string
	Bars       []barData
	Menu       issueRow
	Rows       []issueRow
	Picked     todayData
	Doing      todayData
	// Filters is a header with its menu open and chips naming a deleted and
	// a missing project.
	Filters headerData
	// Display is a header ordered by due date with its Display popover open,
	// and GroupDisplay a grouped Backlog's, with its Grouping row.
	Display      headerData
	GroupDisplay headerData
	// Grouped is a Backlog grouped by project.
	Grouped workListData
	Empty   todayData
	// Panel is an issue panel with every section filled, EmptyPanel one with
	// nothing but its title and status, and Page the full one's issue page.
	Panel, EmptyPanel, Page panelData
	Problem                 problemData
	Notice                  noticeData
	Confirm                 confirmData
	Experiments             []experiment
}

// experiment is a concept tried out before it becomes a part, with its styles
// inline and outside the design system's rules. It draws the design page's
// made-up data.
type experiment struct {
	Name  string
	Title string
	head  templ.Component
	page  func(designData) templ.Component
}

// experiments are the experiment_<name>.templ files, in name order.
var experiments = []experiment{
	{Name: "confirm", Title: "Confirm: ask before an action, with a comment", head: confirmHead(), page: confirmExperiment},
	{Name: "day-roll", Title: "Day roll: plan today like a piano roll", head: dayRollHead(), page: dayRoll},
	{Name: "mixer", Title: "Mixer: the people you wait on and owe", head: mixerHead(), page: mixer},
	{Name: "notice", Title: "Notice: a modal for a request that got no answer", head: noticeHead(), page: noticeExperiment},
	{Name: "priority", Title: "Priority menu: change a priority from a row", head: priorityHead(), page: priorityExperiment},
	{Name: "shell", Title: "Application shell: menu and issues", head: shellHead(), page: shellExperiment},
	{Name: "status", Title: "Status: a glyph on every row and its menu", head: statusHead(), page: statusExperiment},
	{Name: "timeline", Title: "Timeline: an arrangement of projects", head: timelineHead(), page: timeline},
	{Name: "work-lists", Title: "Work lists: backlog and possibilities", head: workListsHead(), page: workLists},
	{Name: "workspace", Title: "Workspace: the whole app", head: workspaceHead(), page: workspace},
}

// role is a colour role as the palette shows it.
type role struct {
	Name string
	Use  string
}

// palette is site.css's colour roles, in its order. design_test.go fails when
// one there has no swatch here.
var palette = []role{
	{"frame", "behind the panels"},
	{"surface", "the panel and the header bar"},
	{"view", "the list, where things are read"},
	{"control", "displays"},
	{"selected", "the row whose issue the issue panel holds"},
	{"line", "one-pixel borders and separators"},
	{"text", "text"},
	{"muted", "secondary text"},
	{"accent", "an urgent priority, and nothing else"},
	{"on-accent", "text on the accent"},
	{"focus", "the keyboard focus ring"},
	{"waiting", "a waiting issue's waiting detail and status letter"},
	{"doing", "a doing issue's status letter"},
	{"alert", "an overdue due date, and what blocks an issue"},
	{"canvas", "the design page's own background, which no part uses"},
	{"project-rose", "a project coloured rose"},
	{"project-orange", "a project coloured orange"},
	{"project-ochre", "a project coloured ochre"},
	{"project-yellow", "a project coloured yellow"},
	{"project-lime", "a project coloured lime"},
	{"project-green", "a project coloured green"},
	{"project-mint", "a project coloured mint"},
	{"project-aqua", "a project coloured aqua"},
	{"project-sky", "a project coloured sky"},
	{"project-blue", "a project coloured blue"},
	{"project-lavender", "a project coloured lavender"},
	{"project-violet", "a project coloured violet"},
	{"project-magenta", "a project coloured magenta"},
	{"project-white", "a project coloured white"},
}

// token is a type, spacing, size or border token as the design page shows it.
// Shape says how its sample is drawn; the sample's own rule in site.css reads
// the token, and design_test.go holds Value to the stylesheet's.
type token struct {
	Name   string
	Value  string
	Use    string
	Shape  string // text, bar, span (a bar on a row of its own), box, rule or ring
	Sample string // the text a text sample shows
}

type tokenGroup struct {
	Name   string
	Tokens []token
}

// tokens are site.css's tokens other than colours, grouped by what they size.
var tokens = []tokenGroup{
	{"Type", []token{
		{"font", `system-ui, -apple-system, "Segoe UI", sans-serif`, "the one typeface", "text", "Today 0123"},
		{"text-sm", "11px", "details, displays and notes", "text", "Today 0123"},
		{"text-md", "12px", "titles", "text", "Today 0123"},
		{"text-lg", "14px", "a page's name", "text", "Today 0123"},
		{"text-xl", "18px", "an issue page's title", "text", "Today 0123"},
		{"leading", "1.35", "the line height", "text", "Two lines\nof text"},
	}},
	{"Spacing", []token{
		{"space-1", "4px", "within a part", "bar", ""},
		{"space-2", "8px", "between parts, and the frame's inset", "bar", ""},
		{"space-3", "12px", "a row's and a bar's side padding", "bar", ""},
		{"space-4", "16px", "between groups", "bar", ""},
	}},
	{"Sizes", []token{
		{"control-height", "20px", "displays, the page's name and an icon's square", "box", ""},
		{"icon-size", "16px", "an icon", "box", ""},
		{"row-height", "28px", "the least a row takes", "box", ""},
		{"menu-width", "208px", "the desktop application menu", "span", ""},
		{"page-width", "720px", "the widest a panel gets", "span", ""},
		{"column-width", "400px", "the narrowest a column of panels gets", "span", ""},
		{"panel-width", "340px", "the issue panel beside a list", "span", ""},
	}},
	{"Borders", []token{
		{"radius-control", "2px", "a control's corners", "box", ""},
		{"radius-panel", "4px", "a panel's corners", "box", ""},
		{"line", "1px", "borders and separators", "rule", ""},
		{"focus-width", "2px", "the keyboard focus ring", "ring", ""},
	}},
}

// design draws the palette and the parts from made-up issues, so a change to
// a template or the stylesheet can be checked in one place. It reads nothing
// from the store, so it looks the same over any database.
func (p *pages) design(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusOK, designPage(p.designData()))
}

// designData is the made-up data the design page draws, which experiments get
// too, so a concept can draw the real parts.
func (p *pages) designData() designData {
	now := p.now()
	today := now.Format(time.DateOnly)
	data := designData{
		Roles:        palette,
		Tokens:       tokens,
		Priorities:   []store.Priority{store.PriorityNone, store.PriorityUrgent, store.PriorityHigh, store.PriorityMedium, store.PriorityLow},
		Colors:       store.ProjectColors(),
		Day:          today,
		Picked:       todayData{Day: today},
		Doing:        todayData{Day: today, Header: todayHeader(today)},
		Filters:      designHeader("/backlog", "priority=urgent,high&project=1,2,9", "priority"),
		Display:      designDisplay("/issues", "order=due", true),
		GroupDisplay: designDisplay("/backlog", "group=project", true),
		Empty:        todayData{Day: today},
		Problem:      problemData{Title: "Not found", Message: "Nothing is at /example."},
		Notice:       noticeData{Title: "Could not reach the server", Message: "The change was not sent. The issue may not have been updated.", Retry: true, Open: true},
		Confirm:      madeUpConfirm(true),
		Experiments:  p.experiments,
	}
	// The variations draw every state a row can be in, so they show every
	// property; the day's list shows Today's defaults, as Today draws it.
	for _, d := range variations(now) {
		data.Rows = append(data.Rows, newIssueRow(d, now, projectColors[d.ProjectName], func(string) bool { return true }))
	}
	todayView, _ := viewAt("/today")
	shows := must(parseFilters("", todayView)).Shows
	for i, d := range picks(now) {
		data.Picked.Issues = append(data.Picked.Issues, newIssueRow(d, now, projectColors[d.ProjectName], shows))
		// The same day with its first pick in hand.
		if i == 0 {
			d.Status, d.DoingSince = store.StatusDoing, at(now, 0, 9, 12)
		}
		data.Doing.Issues = append(data.Doing.Issues, newIssueRow(d, now, projectColors[d.ProjectName], shows))
	}
	// The same day with two issues wrapped up, its fold drawn open.
	data.Doing.Closed = []closedRow{{ID: 31, Title: "Send the invoice reminders", Status: store.StatusDone}, {ID: 32, Title: "Drop the old export script", Status: store.StatusDropped}}
	data.Doing.FoldOpen = true
	data.Bars = []barData{{Name: "Today"}, data.Picked.Bar()}
	data.Panel, data.EmptyPanel = madeUpPanels(now)
	data.Page = data.Panel
	data.Page.Page, data.Page.Row.Place = true, placePage
	// Its own row, so the menu's current choice does not depend on the rows'.
	data.Menu = issueRow{ID: 1, Priority: store.PriorityMedium, Status: store.StatusDoing, Inert: true}
	// The made-up ids can equal real ones, so no action here may write.
	for _, rows := range [][]issueRow{data.Rows, data.Picked.Issues, data.Doing.Issues} {
		for i := range rows {
			rows[i].Inert = true
		}
	}
	// After the rows are inert, as its groups hold copies of them.
	data.Grouped = madeUpGrouped(now, data.Picked.Issues)
	return data
}

// madeUpGrouped is a Backlog grouped by project, from the day's made-up
// rows grouped by the real grouping.
func madeUpGrouped(now time.Time, rows []issueRow) workListData {
	g, _ := groupingAt("project")
	d := workListData{Path: "/backlog", Title: "Backlog", Header: designHeader("/backlog", "group=project", ""), Page: 1, TotalPages: 1, Total: len(rows), Issues: rows}
	d.Groups = group(g, rows, picks(now), now.Format(time.DateOnly))
	return d
}

// madeUpPanels are a full issue panel and an empty one, drawn inert from
// made-up issues by the real builder.
func madeUpPanels(now time.Time) (full, empty panelData) {
	day := func(days int) string { return now.AddDate(0, 0, days).Format(time.DateOnly) }
	d := store.IssueDetail{
		Issue: store.Issue{ID: 7, Title: "Draft the migration plan for moving every project's history", Status: store.StatusWaiting,
			Priority: store.PriorityMedium, ProjectName: "Launch", Labels: []string{"review"}, DueOn: day(-1), TodaySince: day(0),
			WaitingOn: []store.PersonRef{{ID: 1, Name: "Sam Lee"}}, OwedTo: []store.PersonRef{{ID: 2, Name: "Alex Kim"}},
			Source: "the weekly review", Notes: "Rollback steps per stage.\nSign-off: Sam for billing, Alex for the rest.",
			CreatedAt: at(now, -9, 10, 4), UpdatedAt: at(now, 0, 9, 12), BlockedBy: []int64{38}},
		Parent:    &store.Issue{ID: 3, Title: "Move to the new store", Status: store.StatusOpen},
		SubIssues: []store.Issue{{ID: 8, Title: "List every table that holds history", Status: store.StatusDone}, {ID: 9, Title: "Write the rollback for each stage", Status: store.StatusOpen}, {ID: 10, Title: "Book the sign-off", Status: store.StatusDropped}},
		Links:     []store.Link{link("https://github.com/acme/repo/pull/12"), link("/srv/notes/migration.md")},
		Comments:  []store.Comment{{Body: "Sam wants the billing stage first.", CreatedAt: at(now, -2, 16, 40)}},
		Relations: []store.Relation{{Kind: store.RelationBlocks, IssueID: 11, Title: "Switch the export over", Status: store.StatusOpen}, {Kind: store.RelationBlockedBy, IssueID: 38, Title: "Answer the pricing question", Status: store.StatusWaiting}},
		DoingTime: 2*time.Hour + 5*time.Minute,
	}
	full = newPanel(d, now, projectColors["Launch"], "", placePanel)
	empty = newPanel(store.IssueDetail{Issue: store.Issue{ID: 9, Title: "Write the rollback for each stage", Status: store.StatusOpen, CreatedAt: at(now, -3, 11, 0), UpdatedAt: at(now, -3, 11, 0)}}, now, "", "", placePanel)
	for _, p := range []*panelData{&full, &empty} {
		p.Live, p.Inert, p.Row.Inert = false, true, true
	}
	return full, empty
}

// madeUpConfirm is the confirm the design page draws and serves, inert so that
// it cannot write whatever ids it holds.
func madeUpConfirm(open bool) confirmData {
	id := "confirm-example"
	if !open {
		id = "confirm-loaded"
	}
	return confirmData{
		ID: id, Title: "Mark this issue done", Message: "It leaves every list. The comment is optional.",
		CommentLabel: "Comment, optional", ConfirmLabel: "Mark done", Inert: true, Open: open,
	}
}

// designConfirm answers the made-up confirm alone, for the design page's
// button to open as a modal. It writes nothing and reads nothing.
func (p *pages) designConfirm(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusOK, confirm(madeUpConfirm(false)))
}

// experiment serves one experiment with the policy that lets its styles be
// inline.
func (p *pages) experiment(w http.ResponseWriter, r *http.Request) {
	for _, e := range p.experiments {
		if e.Name != r.PathValue("name") {
			continue
		}
		var b bytes.Buffer
		if err := experimentPage(e, p.designData()).Render(renderContext(r), &b); err != nil {
			fail(w, r, fmt.Errorf("could not render the experiment, %w", err))
			return
		}
		write(w, http.StatusOK, experimentPolicy, b.Bytes())
		return
	}
	notFound(w, r)
}

// projectColors are the made-up projects' colours, as the store would have
// assigned them.
var projectColors = map[string]store.ProjectColor{"Launch": store.ColorRose, "Pricing": store.ColorOrange, "Admin": store.ColorOchre}

// variations are one row for each way a row can differ, each titled with what
// it shows. They go through newIssueRow as real picks do, so their details and
// links read as they would on Today.
func variations(now time.Time) []store.IssueDetail {
	day := func(days int) string { return now.AddDate(0, 0, days).Format(time.DateOnly) }
	doing := func(id int64, title string, days, hour, minute int) store.IssueDetail {
		return store.IssueDetail{Issue: store.Issue{ID: id, Title: title, Status: store.StatusDoing, TodaySince: day(days)}, DoingSince: at(now, days, hour, minute)}
	}
	return []store.IssueDetail{
		{Issue: store.Issue{ID: 1, Title: "No priority and nothing else"}},
		{Issue: store.Issue{ID: 2, Title: "Urgent", Priority: store.PriorityUrgent}},
		{Issue: store.Issue{ID: 3, Title: "High", Priority: store.PriorityHigh}},
		{Issue: store.Issue{ID: 4, Title: "Medium", Priority: store.PriorityMedium}},
		{Issue: store.Issue{ID: 5, Title: "Low", Priority: store.PriorityLow}},
		{Issue: store.Issue{ID: 6, Title: "Waiting, with no one named", Status: store.StatusWaiting}},
		{Issue: store.Issue{ID: 7, Title: "Waiting on someone", Status: store.StatusWaiting,
			WaitingOn: []store.PersonRef{{ID: 1, Name: "Sam Lee"}}}},
		{Issue: store.Issue{ID: 8, Title: "Owed to someone", OwedTo: []store.PersonRef{{ID: 2, Name: "Alex Kim"}}}},
		{Issue: store.Issue{ID: 9, Title: "Due on a date", DueOn: day(3)}},
		{Issue: store.Issue{ID: 14, Title: "Overdue", DueOn: day(-2)}},
		{Issue: store.Issue{ID: 15, Title: "Blocked by another issue", BlockedBy: []int64{9}}},
		{Issue: store.Issue{ID: 10, Title: "Picked on an earlier day", TodaySince: day(-1)}},
		doing(16, "Doing since this morning", 0, 9, 12),
		doing(17, "Doing since an earlier day", -1, 16, 10),
		{Issue: store.Issue{ID: 18, Title: "Someday, set aside", Status: store.StatusSomeday}},
		{Issue: store.Issue{ID: 11, Title: "In a project, with labels", ProjectName: "Launch", Labels: []string{"copy", "review"}}},
		{
			Issue: store.Issue{ID: 12, Title: "A web link and a file link"},
			Links: []store.Link{link("https://github.com/acme/repo/pull/12"), link("/srv/notes/release.md")},
		},
		{Issue: store.Issue{ID: 13, Title: "Notes, closed until opened", Notes: "Rebase onto main first.\nAfter the rebase it goes to QA."}},
		{Issue: store.Issue{ID: 104, Priority: store.PriorityMedium,
			Title: "A title long enough to wrap across two lines at the page's full width, so the priority icon and the id stay level with its first line"}},
	}
}

// picks are a realistic day's list, so the page also shows how the parts sit
// together.
func picks(now time.Time) []store.IssueDetail {
	day := func(days int) string { return now.AddDate(0, 0, days).Format(time.DateOnly) }
	return []store.IssueDetail{
		{
			Issue: store.Issue{ID: 1, Title: "Fix the release checklist before Friday", Priority: store.PriorityUrgent,
				ProjectName: "Launch", DueOn: day(3), Notes: "Rebase onto main first.\nAfter the rebase it goes to QA."},
			Links: []store.Link{link("https://github.com/acme/repo/pull/12"), link("/srv/notes/release.md")},
		},
		{Issue: store.Issue{ID: 12, Title: "Review the onboarding copy", Priority: store.PriorityHigh,
			ProjectName: "Launch", Labels: []string{"copy", "review"}}},
		{Issue: store.Issue{ID: 7, Priority: store.PriorityMedium, ProjectName: "Launch", BlockedBy: []int64{38},
			Title: "Draft the migration plan for moving every project's history into the new store, with the rollback steps and who signs off on each stage"}},
		{Issue: store.Issue{ID: 104, Title: "Renew the domain", Priority: store.PriorityLow, ProjectName: "Admin", DueOn: day(-4), TodaySince: day(-1)}},
		{Issue: store.Issue{ID: 38, Title: "Answer the pricing question", Status: store.StatusWaiting, ProjectName: "Pricing",
			WaitingOn: []store.PersonRef{{ID: 1, Name: "Sam Lee"}}}},
	}
}

// at is a time of day, days from now's, on now's clock.
func at(now time.Time, days, hour, minute int) time.Time {
	y, m, d := now.AddDate(0, 0, days).Date()
	return time.Date(y, m, d, hour, minute, 0, 0, now.Location())
}

// link is a made-up link as the store keeps it, parsed as a real one is.
func link(raw string) store.Link {
	l := must(links.Parse(raw))
	return store.Link{Kind: l.Kind, Ref: l.Ref, URL: l.URL}
}

// designOptions are made-up records for the design page's headers: a live
// project, a deleted one, a person and a label.
var designOptions = filterOptions{
	Projects: []choice{{Value: "1", Name: "Launch", Word: "Launch", Color: store.ColorRose}, {Value: "2", Name: "Old site (deleted)", Word: "Old site (deleted)", Color: store.ColorOchre}},
	People:   []choice{{Value: "1", Name: "Sam Lee", Word: "Sam Lee"}},
	Labels:   []choice{{Value: "review", Name: "review", Word: "review"}},
}

// todayHeader is a made-up Today's header with its day.
func todayHeader(day string) headerData {
	h := designHeader("/today", "", "")
	h.Day = day
	return h
}

// designHeader is a made-up view's header, its chips and menu drawn from raw
// by the real parser and drawn inert; open draws the menu open with that
// field's submenu.
func designHeader(path, raw, open string) headerData {
	at, _ := viewAt(path)
	f := must(parseFilters(raw, at))
	h := f.header(at.Name, "", designOptions)
	h.Live, h.Inert, h.OpenField = false, true, open
	return h
}

// designDisplay is a made-up view's header with its Display popover drawn open
// in the flow when open is set.
func designDisplay(path, raw string, open bool) headerData {
	h := designHeader(path, raw, "")
	h.OpenDisplay = open
	return h
}

// workExamples exercise the real controls and panels without store reads.
func workExamples(d designData) []workListData {
	rows := []issueRow{{ID: 50, Inert: true, Title: "Explore the next release", Notes: "A possibility, not yet a commitment.", Details: []detail{{Text: "blocks 51: Draft the release checklist", Kind: "alert"}, {Text: "blocks 52: Prepare a very long announcement with enough detail to wrap on a narrow screen", Kind: "alert"}}}}
	return []workListData{
		{Path: "/backlog", Title: "Backlog", Header: designHeader("/backlog", "", ""), Page: 1, TotalPages: 1, Total: 3, Issues: d.Picked.Issues[:3]},
		{Path: "/someday", Title: "Someday", Header: designHeader("/someday", "q=release&project=1&person=1", ""), Page: 2, TotalPages: 2, Total: 31, Issues: rows, Prev: "/someday?page=1&person=1&project=1&q=release", First: "/someday?page=1&person=1&project=1&q=release"},
		{Path: "/someday", Title: "Someday", Header: designHeader("/someday", "", ""), Page: 1},
		// Issues mixes the states the other views keep apart.
		{Path: "/issues", Title: "Issues", Header: designHeader("/issues", "", ""), Page: 1, TotalPages: 1, Total: 3, Issues: append(slices.Clip(d.Picked.Issues[:2]), rows...)},
	}
}

func longShellExample(d designData) workListData {
	list := workExamples(d)[1]
	list.Page, list.TotalPages, list.Total = 1, 2, 35
	list.Prev, list.First = "", ""
	list.Next = "/someday?q=release&project=1&person=1&page=2"
	for i := range 29 {
		row := d.Rows[i%len(d.Rows)]
		row.ID = int64(100 + i)
		list.Issues = append(list.Issues, row)
	}
	return list
}
