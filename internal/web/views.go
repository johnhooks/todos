package web

import (
	"strings"

	"todos/internal/query"
	"todos/internal/store"
)

// view is one of the pages' lists of issues. Locked filters define it and no
// query parameter reaches them; defaults apply until a control removes one.
type view struct {
	Name, Path string
	Locked     []query.Filter
	Defaults   []query.Filter
	// holds mirrors Locked on an issue read whole, on day, so a row that left
	// the view between the list read and its detail read is skipped; the
	// status and toggles in effect are checked beside it. Change it with the
	// filters it mirrors.
	holds func(d store.IssueDetail, day string) bool
	// Paged lists 30 a page and reads page.
	Paged bool
	// Offers is the filter parameters the page reads, in the popover's order,
	// and Statuses the values its status filter takes.
	Offers   []string
	Statuses []store.Status
	// Snoozed is whether the view lists snoozed issues by default, show or
	// hide, which the Show snoozed toggle replaces; empty offers no toggle.
	Snoozed string
	// NoSearch offers no search box, and Bare no toggles: a view set up in
	// advance, as Today is, whose rows can still show more properties.
	NoSearch, Bare bool
	// Groups offers grouping, which lists every match without paging.
	Groups bool
}

var (
	everyFilter  = []string{"status", "priority", "project", "label", "person", "due", "blocked"}
	allButStatus = everyFilter[1:]
	everyStatus  = []store.Status{store.StatusOpen, store.StatusDoing, store.StatusWaiting, store.StatusSomeday, store.StatusDone, store.StatusDropped}
)

var issueStatuses = []store.Status{store.StatusOpen, store.StatusDoing, store.StatusWaiting, store.StatusSomeday}

// views are the menu's destinations, in its order.
var views = []view{
	{
		Name:   "Today",
		Path:   "/today",
		Locked: []query.Filter{query.Is("today", true)},
		holds:  func(d store.IssueDetail, _ string) bool { return d.TodaySince != "" },
		// A plan for the day: who it involves and in what order, nothing to set
		// up. Doing and Next already split it by status.
		Offers:   []string{"person"},
		NoSearch: true,
		Bare:     true,
	},
	{
		Name:   "Backlog",
		Path:   "/backlog",
		Locked: []query.Filter{query.Is("status", store.StatusOpen), query.Is("today", false), query.Is("deleted", false)},
		holds: func(d store.IssueDetail, _ string) bool {
			return d.Status == store.StatusOpen && d.TodaySince == ""
		},
		Paged:   true,
		Offers:  allButStatus,
		Snoozed: hide,
		Groups:  true,
	},
	{
		Name:    "Someday",
		Path:    "/someday",
		Locked:  []query.Filter{query.Is("status", store.StatusSomeday), query.Is("deleted", false)},
		holds:   func(d store.IssueDetail, _ string) bool { return d.Status == store.StatusSomeday },
		Paged:   true,
		Offers:  allButStatus,
		Snoozed: hide,
		Groups:  true,
	},
	{
		Name:     "Issues",
		Path:     "/issues",
		Locked:   []query.Filter{query.Is("deleted", false)},
		Defaults: []query.Filter{query.IsAny("status", issueStatuses)},
		// The status in effect, its default or the request's, is checked
		// with the request; Issues locks nothing else.
		holds:    func(store.IssueDetail, string) bool { return true },
		Paged:    true,
		Offers:   everyFilter,
		Statuses: everyStatus,
		Snoozed:  show,
	},
}

func viewAt(path string) (view, bool) {
	for _, v := range views {
		if v.Path == path {
			return v, true
		}
	}
	return view{}, false
}

// returnPath is where to send the browser after an action: the view it came
// from, filters and all, or the issue page it came from. Anything else, an
// address elsewhere or another route under /issues/ included, goes to Today,
// so next is never an open redirect.
func returnPath(next string) string {
	for _, c := range next {
		if c < ' ' || c == 0x7f {
			return "/today"
		}
	}
	path, _, _ := strings.Cut(next, "?")
	if _, ok := viewAt(path); ok {
		return next
	}
	if isIssuePage(next) {
		return next
	}
	return "/today"
}

// isIssuePage reports whether path is an issue's page and nothing more.
func isIssuePage(path string) bool {
	id, ok := strings.CutPrefix(path, "/issues/")
	if !ok {
		return false
	}
	_, err := positiveNumber(id)
	return err == nil
}
