package web

import (
	"slices"
	"strings"
	"time"

	"todos/internal/errs"
	"todos/internal/store"
)

// grouping is one way a work list can be grouped. The parser, the Display
// popover and the handler all read this table.
type grouping struct {
	Param, Name string
	// keys are the groups an issue falls under on day: one for most, one per
	// label or person it is owed to, so an issue can be listed more than once.
	keys func(d store.IssueDetail, day string) []groupKey
}

// groupKey is one group: Order sorts the groups, Name heads it.
type groupKey struct {
	Order, Name string
}

// last sorts after every named group: no project, no label, no one.
const last = "￿"

var priorityGroups = map[store.Priority]groupKey{
	store.PriorityUrgent: {"0", "Urgent"}, store.PriorityHigh: {"1", "High"}, store.PriorityMedium: {"2", "Medium"},
	store.PriorityLow: {"3", "Low"}, store.PriorityNone: {"4", "No priority"},
}

// named is a group per name, sorted by name, or the none group when there are
// no names.
func named(names []string, none string) []groupKey {
	if len(names) == 0 {
		return []groupKey{{last, none}}
	}
	out := make([]groupKey, len(names))
	for i, n := range names {
		out[i] = groupKey{strings.ToLower(n) + "\x00" + n, n}
	}
	return out
}

func people(refs []store.PersonRef) []string {
	out := make([]string, len(refs))
	for i, r := range refs {
		out[i] = r.Name
	}
	return out
}

// groupings are every grouping, in the popover's order after No grouping.
var groupings = []grouping{
	{Param: "priority", Name: "Priority", keys: func(d store.IssueDetail, _ string) []groupKey {
		return []groupKey{priorityGroups[priorityKind(d.Priority)]}
	}},
	{Param: "project", Name: "Project", keys: func(d store.IssueDetail, _ string) []groupKey {
		var names []string
		if d.ProjectName != "" {
			names = []string{d.ProjectName}
		}
		return named(names, "No project")
	}},
	{Param: "label", Name: "Label", keys: func(d store.IssueDetail, _ string) []groupKey { return named(d.Labels, "No label") }},
	// No Waiting on: only a waiting issue waits on anyone, and neither view
	// that groups lists waiting issues.
	{Param: "owed", Name: "Owed to", keys: func(d store.IssueDetail, _ string) []groupKey {
		return named(people(d.OwedTo), "No one")
	}},
	{Param: "due", Name: "Due date", keys: dueGroup},
}

// dueGroup buckets a due date on day. This week is the six days after today,
// so it needs no first day of the week, as the due filter's preset does not.
func dueGroup(d store.IssueDetail, day string) []groupKey {
	t, _ := time.Parse(time.DateOnly, day)
	week := t.AddDate(0, 0, 6).Format(time.DateOnly)
	switch {
	case d.DueOn == "":
		return []groupKey{{"4", "No due date"}}
	case d.DueOn < day:
		return []groupKey{{"0", "Overdue"}}
	case d.DueOn == day:
		return []groupKey{{"1", "Today"}}
	case d.DueOn <= week:
		return []groupKey{{"2", "This week"}}
	}
	return []groupKey{{"3", "Later"}}
}

func groupingAt(param string) (grouping, bool) {
	for _, g := range groupings {
		if g.Param == param {
			return g, true
		}
	}
	return grouping{}, false
}

func parseGroup(val string, at view) (string, error) {
	if !at.Groups {
		return "", errs.Field("group", "This view does not offer grouping.")
	}
	if _, ok := groupingAt(val); ok {
		return val, nil
	}
	var offered []string
	for _, g := range groupings {
		offered = append(offered, g.Param)
	}
	return "", errs.Field("group", "Use one of "+strings.Join(offered, ", ")+".")
}

// issueGroup is one group of a grouped list: its heading and its rows.
type issueGroup struct {
	Name  string
	Count int
	Rows  []issueRow
}

// group puts each row under the keys its issue gives on day, keeping the rows'
// order within a group and ordering the groups by their keys; a group no row
// falls under is never made. A row listed under several groups is a copy with
// its own menu ids.
func group(g grouping, rows []issueRow, details []store.IssueDetail, day string) []issueGroup {
	index := map[groupKey]int{}
	var keys []groupKey
	var out []issueGroup
	for i, row := range rows {
		for n, k := range g.keys(details[i], day) {
			at, ok := index[k]
			if !ok {
				at = len(out)
				index[k] = at
				keys = append(keys, k)
				out = append(out, issueGroup{Name: k.Name})
			}
			row.Copy = n
			out[at].Rows = append(out[at].Rows, row)
			out[at].Count++
		}
	}
	order := make([]int, len(out))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return strings.Compare(keys[a].Order, keys[b].Order) })
	sorted := make([]issueGroup, len(out))
	for i, j := range order {
		sorted[i] = out[j]
	}
	return sorted
}

// groupLink is the view grouped by param, or not grouped when it is empty,
// every other parameter kept but page.
func (f filterSet) groupLink(param string) string {
	q := f.params()
	delete(q, "page")
	delete(q, "group")
	if param != "" {
		q["group"] = param
	}
	return f.at.Path + encode(q)
}

// groupingData is the Display popover's Grouping row: the grouping in effect,
// whose button opens the list of choices.
type groupingData struct {
	Field  string
	Fields []displayChoice
}

// groupingRow is the Grouping row for a view that offers it.
func (f filterSet) groupingRow() *groupingData {
	if !f.at.Groups {
		return nil
	}
	d := &groupingData{Field: "No grouping", Fields: []displayChoice{{Name: "No grouping", Href: f.groupLink(""), Current: f.Group == ""}}}
	for _, g := range groupings {
		if g.Param == f.Group {
			d.Field = g.Name
		}
		d.Fields = append(d.Fields, displayChoice{Name: g.Name, Href: f.groupLink(g.Param), Current: g.Param == f.Group})
	}
	return d
}
