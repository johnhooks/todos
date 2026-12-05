package web

import (
	"slices"
	"strings"

	"todos/internal/errs"
	"todos/internal/query"
	"todos/internal/store"
)

// ordering is one way a view can be ordered. The parser, the Display popover
// and the Display button's mark all read this table.
type ordering struct {
	Param, Name string
	// Store is the store's sort field behind the URL's word.
	Store string
	// Own is the direction the field reads best in, which a link leaves out.
	Own query.Direction
	// Asc and Desc name the two directions as the popover offers them.
	Asc, Desc string
	// only lists the views' paths that offer it; none means every view.
	only []string
}

// defaultOrder is every view's ordering without order, the store's own.
const defaultOrder = "priority"

// orderings are every ordering, in the popover's order.
var orderings = []ordering{
	{Param: "priority", Name: "Priority", Store: "priority", Own: query.Asc, Asc: "Urgent first", Desc: "Low first"},
	{Param: "due", Name: "Due date", Store: "due_on", Own: query.Asc, Asc: "Soonest first", Desc: "Latest first"},
	{Param: "created", Name: "Created", Store: "created_at", Own: query.Desc, Asc: "Oldest first", Desc: "Newest first"},
	{Param: "updated", Name: "Updated", Store: "updated_at", Own: query.Desc, Asc: "Oldest first", Desc: "Newest first"},
	{Param: "title", Name: "Title", Store: "title", Own: query.Asc, Asc: "A to Z", Desc: "Z to A"},
	// Only Issues lists closed issues, so elsewhere it would order by nothing.
	{Param: "closed", Name: "Closed", Store: "closed_at", Own: query.Desc, Asc: "Oldest first", Desc: "Newest first", only: []string{"/issues"}},
}

func orderingAt(param string) (ordering, bool) {
	for _, o := range orderings {
		if o.Param == param {
			return o, true
		}
	}
	return ordering{}, false
}

func (o ordering) offeredOn(at view) bool {
	return o.only == nil || slices.Contains(o.only, at.Path)
}

func (o ordering) named(d query.Direction) string {
	if d == query.Desc {
		return o.Desc
	}
	return o.Asc
}

func parseOrder(val string, at view) (string, error) {
	o, ok := orderingAt(val)
	if ok && o.offeredOn(at) {
		return val, nil
	}
	if ok {
		return "", errs.Field("order", "This view does not offer this ordering.")
	}
	var offered []string
	for _, o := range orderings {
		if o.offeredOn(at) {
			offered = append(offered, o.Param)
		}
	}
	return "", errs.Field("order", "Use one of "+strings.Join(offered, ", ")+".")
}

func parseDir(val string) (query.Direction, error) {
	if d := query.Direction(val); d == query.Asc || d == query.Desc {
		return d, nil
	}
	return "", errs.Field("dir", "Use asc or desc.")
}

// ordered is the ordering in effect: the request's, or the default field in its
// own direction.
func (f filterSet) ordered() (ordering, query.Direction) {
	o, _ := orderingAt(defaultOrder)
	if f.Order != "" {
		o, _ = orderingAt(f.Order)
	}
	if f.Dir != "" {
		return o, f.Dir
	}
	return o, o.Own
}

// sort is the store sort the set asks for, or nil for the store's default.
func (f filterSet) sort() *query.Sort {
	if f.Order == "" && f.Dir == "" {
		return nil
	}
	o, d := f.ordered()
	return &query.Sort{Field: o.Store, Direction: d}
}

// Reordered reports whether the ordering in effect is not the view's default.
func (f filterSet) Reordered() bool {
	o, d := f.ordered()
	return o.Param != defaultOrder || d != o.Own
}

// orderLink is the view ordered by o in direction d, every other parameter
// kept but page. The default field leaves order out, and its own direction
// leaves dir out, so the plain choice is the plain address.
func (f filterSet) orderLink(o ordering, d query.Direction) string {
	q := f.params()
	delete(q, "page")
	delete(q, "order")
	delete(q, "dir")
	if o.Param != defaultOrder {
		q["order"] = o.Param
	}
	if d != o.Own {
		q["dir"] = string(d)
	}
	return f.at.Path + encode(q)
}

// displayData is the Display popover's Ordering row: the field in effect,
// whose button opens the list of fields, and the link that reverses it.
type displayData struct {
	Field  string
	Fields []displayChoice
	// Direction names the direction in effect and Reverse the other, which
	// ReverseHref orders by; Desc picks the arrow.
	Direction, Reverse, ReverseHref string
	Desc                            bool
}

type displayChoice struct {
	Name, Href string
	Current    bool
}

// display is the Ordering row for the view: each field linked in its own
// direction, and the field in effect linked in the other.
func (f filterSet) display() displayData {
	cur, dir := f.ordered()
	other := query.Desc
	if dir == query.Desc {
		other = query.Asc
	}
	d := displayData{Field: cur.Name, Direction: cur.named(dir), Reverse: cur.named(other), ReverseHref: f.orderLink(cur, other), Desc: dir == query.Desc}
	for _, o := range orderings {
		if o.offeredOn(f.at) {
			d.Fields = append(d.Fields, displayChoice{Name: o.Name, Href: f.orderLink(o, o.Own), Current: o.Param == cur.Param})
		}
	}
	return d
}

// reverseName names the direction link by what it shows now and what it
// switches to.
func (d displayData) reverseName() string {
	return d.Direction + "; show " + strings.ToLower(d.Reverse)
}

// orderName is the ordering in effect as the Display button names it.
func (f filterSet) orderName() string {
	o, d := f.ordered()
	return o.Name + ", " + strings.ToLower(o.named(d))
}

// changes names what differs from the view's defaults, as the Display
// button says it beside its mark.
func (f filterSet) changes() []string {
	var out []string
	if f.Reordered() {
		out = append(out, "ordered by "+f.orderName())
	}
	if f.subIssues() != show {
		out = append(out, "sub-issues hidden")
	}
	if f.at.Snoozed != "" && f.snoozed() != f.at.Snoozed {
		word := "snoozed shown"
		if f.snoozed() == hide {
			word = "snoozed hidden"
		}
		out = append(out, word)
	}
	if f.propsChanged() {
		out = append(out, "properties changed")
	}
	return out
}

// displayName names the Display button and what differs from the defaults,
// which the button's mark shows.
func (h headerData) displayName() string {
	if !h.Changed {
		return "Display"
	}
	return "Display, " + strings.Join(h.Changes, ", ")
}

// The two toggles' states.
const (
	show = "show"
	hide = "hide"
)

// rowProperty is one detail a row can show. The parser, the chips and the rows
// all read this table.
type rowProperty struct {
	Param, Name string
	// only lists the views' paths that offer it, and on the views' paths that
	// show it by default; nil means every view for only and none for on.
	only, on []string
}

var everyView = []string{"/today", "/backlog", "/someday", "/issues"}

// rowProperties are every property, in the chips' order, which is the order of
// the row: the parts it has now first, then the details no row showed before.
var rowProperties = []rowProperty{
	{Param: "id", Name: "ID", on: everyView},
	{Param: "status", Name: "Status", on: everyView},
	{Param: "priority", Name: "Priority", on: everyView},
	{Param: "due", Name: "Due date", on: everyView},
	{Param: "waiting", Name: "Waiting on", on: everyView},
	{Param: "owed", Name: "Owed to", on: everyView},
	{Param: "picked", Name: "Picked", on: everyView},
	{Param: "doing", Name: "Doing since", on: everyView},
	{Param: "project", Name: "Project", on: everyView},
	{Param: "labels", Name: "Labels", on: everyView},
	{Param: "blockers", Name: "Blocked by", on: everyView},
	// Someday showed what each row blocks before this was a choice.
	{Param: "blocks", Name: "Blocks", on: []string{"/someday"}},
	{Param: "links", Name: "Links", on: everyView},
	{Param: "notes", Name: "Notes", on: everyView},
	{Param: "subissues", Name: "Sub-issues"},
	{Param: "comments", Name: "Comments"},
	{Param: "snoozed", Name: "Snoozed until"},
	{Param: "created", Name: "Created"},
	{Param: "updated", Name: "Updated"},
	// Only Issues lists closed issues.
	{Param: "closed", Name: "Closed", only: []string{"/issues"}},
	{Param: "source", Name: "Source"},
}

func (p rowProperty) offeredOn(at view) bool {
	return p.only == nil || slices.Contains(p.only, at.Path)
}

// defaultProps is the words the view shows without props, in the table's order.
func defaultProps(at view) []string {
	var out []string
	for _, p := range rowProperties {
		if p.offeredOn(at) && slices.Contains(p.on, at.Path) {
			out = append(out, p.Param)
		}
	}
	return out
}

func parseProps(val string, at view) ([]string, error) {
	if val == "none" {
		return []string{}, nil
	}
	var out []string
	for _, w := range strings.Split(val, ",") {
		i := slices.IndexFunc(rowProperties, func(p rowProperty) bool { return p.Param == w })
		switch {
		case w == "none":
			return nil, errs.Field("props", "Use none on its own.")
		case i < 0:
			var offered []string
			for _, p := range rowProperties {
				if p.offeredOn(at) {
					offered = append(offered, p.Param)
				}
			}
			return nil, errs.Field("props", "Use none or some of "+strings.Join(offered, ", ")+".")
		case !rowProperties[i].offeredOn(at):
			return nil, errs.Field("props", "This view does not offer this property.")
		case slices.Contains(out, w):
			return nil, errs.Field("props", "Give each property once.")
		}
		out = append(out, w)
	}
	return out, nil
}

func parseToggle(param, val string) (string, error) {
	if val == show || val == hide {
		return val, nil
	}
	return "", errs.Field(param, "Use show or hide.")
}

// shown is the properties in effect: the request's, or the view's defaults.
func (f filterSet) shown() []string {
	if f.props != nil {
		return f.props
	}
	return defaultProps(f.at)
}

// Shows reports whether the row shows the property named by word.
func (f filterSet) Shows(word string) bool { return slices.Contains(f.shown(), word) }

// propsChanged reports whether the properties in effect are not the defaults,
// in any order.
func (f filterSet) propsChanged() bool {
	cur, def := slices.Clone(f.shown()), defaultProps(f.at)
	slices.Sort(cur)
	slices.Sort(def)
	return !slices.Equal(cur, def)
}

// subIssues and snoozed are the toggles in effect.
func (f filterSet) subIssues() string {
	if f.SubIssues != "" {
		return f.SubIssues
	}
	return show
}

func (f filterSet) snoozed() string {
	if f.Snoozed != "" {
		return f.Snoozed
	}
	return f.at.Snoozed
}

// toggleFilters are the store filters the toggles in effect ask for. Showing
// snoozed names both states, since leaving the field out would let the
// store's own default hide them.
func (f filterSet) toggleFilters() []query.Filter {
	var out []query.Filter
	if f.subIssues() == hide {
		out = append(out, query.Is("parent_id", nil))
	}
	switch f.snoozed() {
	case hide:
		out = append(out, query.Is("snoozed", false))
	case show:
		out = append(out, query.IsAny("snoozed", []bool{true, false}))
	}
	return out
}

// keeps reports whether an issue read whole after the list read is still
// within the status and toggles in effect, on day.
func (f filterSet) keeps(d store.IssueDetail, day string) bool {
	if !f.allows(d.Status) {
		return false
	}
	if f.subIssues() == hide && d.ParentID != 0 {
		return false
	}
	return f.snoozed() != hide || d.SnoozedUntil <= day
}

// propLink is the view with word turned on or off, every other parameter kept
// but page; props is left out when the result is the view's defaults.
func (f filterSet) propLink(word string) string {
	on := f.shown()
	var next []string
	for _, p := range rowProperties {
		has := slices.Contains(on, p.Param)
		if p.Param == word {
			has = !has
		}
		if has && p.offeredOn(f.at) {
			next = append(next, p.Param)
		}
	}
	q := f.params()
	delete(q, "page")
	switch {
	case slices.Equal(next, defaultProps(f.at)):
		delete(q, "props")
	case len(next) == 0:
		q["props"] = "none"
	default:
		q["props"] = strings.Join(next, ",")
	}
	return f.at.Path + encode(q)
}

// displayReset is the view with its display back to the defaults, every
// filter and the search kept, as the filters' Reset keeps the display.
func (f filterSet) displayReset() string {
	q := f.params()
	for _, k := range []string{"page", "order", "dir", "subissues", "snoozed", "props"} {
		delete(q, k)
	}
	return f.at.Path + encode(q)
}

// toggleLink is the view with param set to state, left out where state is the
// view's default, every other parameter kept but page.
func (f filterSet) toggleLink(param, state, def string) string {
	q := f.params()
	delete(q, "page")
	if state == def {
		delete(q, param)
	} else {
		q[param] = state
	}
	return f.at.Path + encode(q)
}

// displayToggle is one of the popover's switch rows.
type displayToggle struct {
	Name, Href string
	On         bool
}

// displayChip is one Display properties chip.
type displayChip struct {
	Name, Href string
	On         bool
}

// toggles are the switch rows the view offers, each linked to its other state.
func (f filterSet) toggles() []displayToggle {
	if f.at.Bare {
		return nil
	}
	out := []displayToggle{f.toggle("Show sub-issues", "subissues", f.subIssues(), show)}
	if f.at.Snoozed != "" {
		out = append(out, f.toggle("Show snoozed", "snoozed", f.snoozed(), f.at.Snoozed))
	}
	return out
}

func (f filterSet) toggle(name, param, state, def string) displayToggle {
	other := show
	if state == show {
		other = hide
	}
	return displayToggle{Name: name, On: state == show, Href: f.toggleLink(param, other, def)}
}

// propertyChips are the Display properties chips the view offers.
func (f filterSet) propertyChips() []displayChip {
	var out []displayChip
	for _, p := range rowProperties {
		if p.offeredOn(f.at) {
			out = append(out, displayChip{Name: p.Name, On: f.Shows(p.Param), Href: f.propLink(p.Param)})
		}
	}
	return out
}

// switchName is a switch's name with its state, as its knob shows it.
func switchName(t displayToggle) string {
	if t.On {
		return t.Name + ": on"
	}
	return t.Name + ": off"
}

// chipState is what a chip's edge says, in words.
func chipState(c displayChip) string {
	if c.On {
		return ", shown"
	}
	return ", hidden"
}
