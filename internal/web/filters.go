package web

import (
	"math"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
	"todos/internal/store"
)

// choice is one value a field takes, as a submenu lists it.
type choice struct {
	Value, Name string
	// Word is the value as a chip reads it.
	Word     string
	Priority store.Priority
	Status   store.Status
	Color    store.ProjectColor
}

// fieldKind says where a field's values come from.
type fieldKind int

const (
	fixedValues fieldKind = iota
	projectIDs
	personIDs
	labelNames
)

// field is one filter a view can offer. The parser, the popover and the chips
// all read this table, so a field added later is one row.
type field struct {
	Param, Name string
	Many        bool
	Kind        fieldKind
	// Store is the store field a view's default filter on this field names.
	Store string
	// fixed lists the values of a fixedValues field; status is the view's own.
	fixed []choice
	// filters is the store filters chosen values become, on day.
	filters func(vals []string, day string) []query.Filter
}

var priorityFilterChoices = []choice{
	{Value: "urgent", Name: "Urgent", Word: "urgent", Priority: store.PriorityUrgent},
	{Value: "high", Name: "High", Word: "high", Priority: store.PriorityHigh},
	{Value: "medium", Name: "Medium", Word: "medium", Priority: store.PriorityMedium},
	{Value: "low", Name: "Low", Word: "low", Priority: store.PriorityLow},
	{Value: "none", Name: "No priority", Word: "no priority", Priority: store.PriorityNone},
}

var dueChoices = []choice{
	{Value: "overdue", Name: "Overdue", Word: "overdue"},
	{Value: "today", Name: "Due today", Word: "due today"},
	{Value: "week", Name: "Due within seven days", Word: "due within seven days"},
	{Value: "none", Name: "No due date", Word: "no due date"},
}

var blockedChoices = []choice{
	{Value: "yes", Name: "Blocked", Word: "yes"},
	{Value: "no", Name: "Not blocked", Word: "no"},
}

// fields are every filter, in the popover's order.
var fields = []field{
	{Param: "status", Name: "Status", Many: true, Store: "status",
		filters: func(vals []string, _ string) []query.Filter { return []query.Filter{query.IsAny("status", vals)} }},
	{Param: "priority", Name: "Priority", Many: true, fixed: priorityFilterChoices,
		filters: func(vals []string, _ string) []query.Filter { return []query.Filter{query.IsAny("priority", vals)} }},
	{Param: "project", Name: "Project", Many: true, Kind: projectIDs,
		filters: func(vals []string, _ string) []query.Filter {
			return []query.Filter{query.IsAny("project_id", ids(vals))}
		}},
	{Param: "label", Name: "Label", Many: true, Kind: labelNames,
		filters: func(vals []string, _ string) []query.Filter { return []query.Filter{query.IsAny("labels", vals)} }},
	{Param: "person", Name: "Person", Kind: personIDs,
		filters: func(vals []string, _ string) []query.Filter { return []query.Filter{query.Is("person", ids(vals)[0])} }},
	{Param: "due", Name: "Due date", fixed: dueChoices, filters: dueFilters},
	{Param: "blocked", Name: "Blocked", fixed: blockedChoices,
		filters: func(vals []string, _ string) []query.Filter {
			return []query.Filter{query.Is("blocked", vals[0] == "yes")}
		}},
}

// dueFilters reads the presets on day. Seven days from today needs no first
// day of the week to be decided.
func dueFilters(vals []string, day string) []query.Filter {
	switch vals[0] {
	case "overdue":
		return []query.Filter{query.Where("due_on", query.OpBefore, day)}
	case "today":
		return []query.Filter{query.Where("due_on", query.OpOn, day)}
	case "week":
		d, _ := time.Parse(time.DateOnly, day)
		return []query.Filter{query.Where("due_on", query.OpAfterInc, day), query.Where("due_on", query.OpBeforeInc, d.AddDate(0, 0, 6).Format(time.DateOnly))}
	default:
		return []query.Filter{query.Is("due_on", nil)}
	}
}

func ids(vals []string) []int64 {
	out := make([]int64, len(vals))
	for i, v := range vals {
		out[i], _ = strconv.ParseInt(v, 10, 64)
	}
	return out
}

func fieldAt(param string) (field, bool) {
	for _, f := range fields {
		if f.Param == param {
			return f, true
		}
	}
	return field{}, false
}

// choices is the values f takes on view at, for the parser's fixed fields.
func (f field) choices(at view) []choice {
	if f.Param != "status" {
		return f.fixed
	}
	out := make([]choice, len(at.Statuses))
	for i, s := range at.Statuses {
		out[i] = choice{Value: string(s), Name: statusLabel(s), Word: string(s), Status: s}
	}
	return out
}

// defaulted reports the view's default filter on f, which `all` removes.
func (at view) defaulted(f field) (query.Filter, bool) {
	for _, d := range at.Defaults {
		if f.Store != "" && d.Field == f.Store {
			return d, true
		}
	}
	return query.Filter{}, false
}

// filterSet is a request's parameters as a view reads them.
type filterSet struct {
	at view
	// vals holds each filter parameter's values in the order given; status may
	// hold only "all".
	vals   map[string][]string
	Search string
	Page   int
	// Order and Dir are the request's ordering, empty where it leaves them out.
	Order string
	Dir   query.Direction
	// props is the request's properties, nil where it leaves them out and
	// empty for none; SubIssues and Snoozed its toggles, empty where it
	// leaves them out.
	props              []string
	SubIssues, Snoozed string
	// Issue is the issue opened in the panel, 0 for none. It is part of the
	// address, kept by every link, but not of the view's state.
	Issue int64
}

// parseFilters reads raw against the fields at offers. A value is unescaped
// and then split on commas, since a form sends a comma escaped; so a label
// whose name holds a comma cannot be filtered on.
func parseFilters(raw string, at view) (filterSet, error) {
	f := filterSet{at: at, vals: map[string][]string{}, Page: 1}
	seen := map[string]bool{}
	for _, pair := range strings.Split(raw, "&") {
		if pair == "" {
			continue
		}
		rawKey, rawVal, _ := strings.Cut(pair, "=")
		key, err := url.QueryUnescape(rawKey)
		val, err2 := url.QueryUnescape(rawVal)
		if err != nil || err2 != nil {
			return f, errs.Field("query", "The query string is malformed.")
		}
		if seen[key] {
			return f, errs.Field(key, "Supply this input once.")
		}
		seen[key] = true
		switch {
		case key == "q" && !at.NoSearch:
			f.Search = val
		case key == "page" && at.Paged:
			n, e := positiveNumber(val)
			if e != nil || n-1 > int64(math.MaxInt/30) {
				return f, errs.Field("page", "Use a positive page number within range.")
			}
			f.Page = int(n)
		case key == "issue":
			if f.Issue, err = positiveNumber(val); err != nil {
				return f, errs.Field("issue", "Use a positive issue id.")
			}
		case key == "order":
			if f.Order, err = parseOrder(val, at); err != nil {
				return f, err
			}
		case key == "dir":
			if f.Dir, err = parseDir(val); err != nil {
				return f, err
			}
		case key == "subissues" && at.Bare:
			return f, errs.Field(key, "This view does not offer display options.")
		case key == "q":
			return f, errs.Field(key, "This view does not offer a search.")
		case key == "props":
			if f.props, err = parseProps(val, at); err != nil {
				return f, err
			}
		case key == "subissues":
			if f.SubIssues, err = parseToggle(key, val); err != nil {
				return f, err
			}
		case key == "snoozed" && at.Snoozed != "":
			if f.Snoozed, err = parseToggle(key, val); err != nil {
				return f, err
			}
		case slices.Contains(at.Offers, key):
			vals, err := f.values(key, val)
			if err != nil {
				return f, err
			}
			if len(vals) > 0 {
				f.vals[key] = vals
			}
		default:
			if _, known := fieldAt(key); known || key == "page" || key == "snoozed" {
				return f, errs.Field(key, "This view does not offer this filter.")
			}
			return f, errs.Field(key, "Unsupported filter.")
		}
	}
	return f, nil
}

func (f filterSet) values(param, raw string) ([]string, error) {
	if raw == "" {
		return nil, nil
	}
	fd, _ := fieldAt(param)
	var vals []string
	for _, v := range strings.Split(raw, ",") {
		if slices.Contains(vals, v) {
			return nil, errs.Field(param, "Give each value once.")
		}
		vals = append(vals, v)
	}
	if !fd.Many && len(vals) > 1 {
		return nil, errs.Field(param, "Choose one value.")
	}
	_, defaulted := f.at.defaulted(fd)
	for _, v := range vals {
		switch fd.Kind {
		case fixedValues:
			if v == "all" && defaulted {
				if len(vals) > 1 {
					return nil, errs.Field(param, "Use all on its own.")
				}
				continue
			}
			if !slices.ContainsFunc(fd.choices(f.at), func(c choice) bool { return c.Value == v }) {
				return nil, errs.Field(param, "Use one of "+words(fd.choices(f.at), defaulted)+".")
			}
		case projectIDs, personIDs:
			if _, err := positiveNumber(v); err != nil {
				return nil, errs.Field(param, "Use a positive integer ID.")
			}
		case labelNames:
			if strings.TrimSpace(v) == "" {
				return nil, errs.Field(param, "A label name cannot be blank.")
			}
		}
	}
	return vals, nil
}

func words(cs []choice, all bool) string {
	var out []string
	for _, c := range cs {
		out = append(out, c.Value)
	}
	if all {
		out = append(out, "all")
	}
	return strings.Join(out, ", ")
}

// view is the store view the set asks for: the locked filters, each default
// whose field the request leaves alone, and the chosen filters.
func (f filterSet) view(day string) query.View {
	v := query.View{Search: f.Search, PerPage: query.EveryMatch, Filters: append(slices.Clone(f.at.Locked), f.toggleFilters()...), Sort: f.sort()}
	if f.at.Paged {
		v.Page, v.PerPage = f.Page, 30
	}
	for _, d := range f.at.Defaults {
		if fd, ok := fieldOfStore(d.Field); !ok || f.vals[fd.Param] == nil {
			v.Filters = append(v.Filters, d)
		}
	}
	for _, fd := range fields {
		vals := f.vals[fd.Param]
		switch {
		case vals == nil:
		case vals[0] == "all":
			// Naming every value, not leaving the field out, so the store's own
			// default on it does not apply in the view's place.
			var every []string
			for _, c := range fd.choices(f.at) {
				every = append(every, c.Value)
			}
			v.Filters = append(v.Filters, fd.filters(every, day)...)
		default:
			v.Filters = append(v.Filters, fd.filters(vals, day)...)
		}
	}
	return v
}

// closedToday is what was marked done or dropped on day, picked or not,
// newest first, narrowed by the person filter in effect, as Today's fold
// lists it.
func (f filterSet) closedToday(day string) query.View {
	v := query.View{PerPage: query.EveryMatch, Sort: &query.Sort{Field: "closed_at", Direction: query.Desc}, Filters: []query.Filter{
		query.IsAny("status", []store.Status{store.StatusDone, store.StatusDropped}),
		query.Where("closed_at", query.OpOn, day),
		query.Is("deleted", false),
	}}
	if vals := f.vals["person"]; vals != nil {
		fd, _ := fieldAt("person")
		v.Filters = append(v.Filters, fd.filters(vals, day)...)
	}
	return v
}

func fieldOfStore(name string) (field, bool) {
	for _, f := range fields {
		if f.Store == name {
			return f, true
		}
	}
	return field{}, false
}

// Filtered reports whether anything narrows the view beyond its definition.
func (f filterSet) Filtered() bool { return len(f.vals) > 0 || f.Search != "" }

// link is the view's path with param set to vals, or left out when vals is
// empty, every other parameter kept but page, keys sorted.
func (f filterSet) link(param string, vals []string) string {
	q := f.params()
	delete(q, "page")
	if len(vals) == 0 {
		delete(q, param)
	} else {
		q[param] = strings.Join(vals, ",")
	}
	return f.at.Path + encode(q)
}

// pageURL is the view at page, every other parameter kept.
func (f filterSet) pageURL(page int) string {
	q := f.params()
	q["page"] = strconv.Itoa(page)
	return f.at.Path + encode(q)
}

// reset is the view without its filters or search, every other parameter kept.
func (f filterSet) reset() string {
	q := f.params()
	delete(q, "page")
	delete(q, "q")
	for _, fd := range fields {
		delete(q, fd.Param)
	}
	return f.at.Path + encode(q)
}

// params is the request's accepted parameters by name, unescaped, a list's
// values joined by commas.
func (f filterSet) params() map[string]string {
	q := map[string]string{}
	for param, vals := range f.vals {
		q[param] = strings.Join(vals, ",")
	}
	if f.Search != "" {
		q["q"] = f.Search
	}
	if f.Page > 1 {
		q["page"] = strconv.Itoa(f.Page)
	}
	if f.Order != "" {
		q["order"] = f.Order
	}
	if f.Dir != "" {
		q["dir"] = string(f.Dir)
	}
	switch {
	case f.props == nil:
	case len(f.props) == 0:
		q["props"] = "none"
	default:
		q["props"] = strings.Join(f.props, ",")
	}
	if f.SubIssues != "" {
		q["subissues"] = f.SubIssues
	}
	if f.Snoozed != "" {
		q["snoozed"] = f.Snoozed
	}
	if f.Issue != 0 {
		q["issue"] = strconv.FormatInt(f.Issue, 10)
	}
	return q
}

// opened is the view with id opened in the panel, every other parameter kept,
// page included, so the list stays where it was.
func (f filterSet) opened(id int64) string {
	q := f.params()
	q["issue"] = strconv.FormatInt(id, 10)
	return f.at.Path + encode(q)
}

// closed is the view with no issue opened, every other parameter kept.
func (f filterSet) closed() string {
	q := f.params()
	delete(q, "issue")
	return f.at.Path + encode(q)
}

// encode is q as a query string with sorted keys. Commas stay commas, so a
// link reads priority=urgent,high.
func encode(q map[string]string) string {
	if len(q) == 0 {
		return ""
	}
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(url.QueryEscape(k) + "=" + strings.ReplaceAll(url.QueryEscape(q[k]), "%2C", ","))
	}
	return "?" + b.String()
}

// hidden is the parameters the search form carries besides q and page.
func (f filterSet) hidden() []confirmField {
	var out []confirmField
	for k, v := range f.params() {
		if k != "q" && k != "page" {
			out = append(out, confirmField{Name: k, Value: v})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// current is the values in effect on fd: the request's, or the view's default
// while the request leaves fd alone. `all` is none.
func (f filterSet) current(fd field) []string {
	if vals, ok := f.vals[fd.Param]; ok {
		if vals[0] == "all" {
			return nil
		}
		return vals
	}
	if d, ok := f.at.defaulted(fd); ok {
		var out []string
		switch vs := d.Value.(type) {
		case []store.Status:
			for _, s := range vs {
				out = append(out, string(s))
			}
		case []string:
			out = vs
		}
		return out
	}
	return nil
}

// toggled is the link that turns value on or off on fd, or sets it on a field
// that takes one. Unchecking every value of a defaulted field is `all`, no
// filter, rather than the default again.
func (f filterSet) toggled(fd field, value string) string {
	cur := f.current(fd)
	var next []string
	switch {
	case !fd.Many && len(cur) == 1 && cur[0] == value:
	case !fd.Many:
		next = []string{value}
	case slices.Contains(cur, value):
		next = slices.DeleteFunc(slices.Clone(cur), func(v string) bool { return v == value })
	default:
		next = append(slices.Clone(cur), value)
	}
	if _, ok := f.at.defaulted(fd); ok && len(next) == 0 {
		next = []string{"all"}
	}
	return f.link(fd.Param, next)
}

// filterOptions are the records the popover lists and the chips name.
type filterOptions struct {
	Projects, People, Labels []choice
}

// menuField is one field of the popover with its submenu's values.
type menuField struct {
	Param, Name string
	Values      []menuValue
}

type menuValue struct {
	choice
	Href    string
	Current bool
}

type chipData struct {
	Param, Field, Values, Remove string
}

// menu is the popover's fields for the view, each value linked.
func (f filterSet) menu(o filterOptions) []menuField {
	var out []menuField
	for _, fd := range fields {
		if !slices.Contains(f.at.Offers, fd.Param) {
			continue
		}
		cur := f.current(fd)
		m := menuField{Param: fd.Param, Name: fd.Name}
		for _, c := range f.choicesFor(fd, o) {
			m.Values = append(m.Values, menuValue{choice: c, Href: f.toggled(fd, c.Value), Current: slices.Contains(cur, c.Value)})
		}
		out = append(out, m)
	}
	return out
}

// choicesFor lists fd's values: fixed ones, or every record plus any the
// request names that is deleted or missing, so it can be turned off again.
func (f filterSet) choicesFor(fd field, o filterOptions) []choice {
	var list []choice
	switch fd.Kind {
	case fixedValues:
		return fd.choices(f.at)
	case projectIDs:
		list = o.Projects
	case personIDs:
		list = o.People
	case labelNames:
		list = o.Labels
	}
	out := slices.Clone(list)
	for _, v := range f.vals[fd.Param] {
		if !slices.ContainsFunc(out, func(c choice) bool { return c.Value == v }) {
			out = append(out, f.named(fd, v, o))
		}
	}
	return out
}

// named is v as fd's chips and submenu name it.
func (f filterSet) named(fd field, v string, o filterOptions) choice {
	var list []choice
	switch fd.Kind {
	case fixedValues:
		list = fd.choices(f.at)
	case projectIDs:
		list = o.Projects
	case personIDs:
		list = o.People
	case labelNames:
		list = o.Labels
	}
	if i := slices.IndexFunc(list, func(c choice) bool { return c.Value == v }); i >= 0 {
		return list[i]
	}
	switch fd.Kind {
	case projectIDs:
		return choice{Value: v, Name: "Project #" + v, Word: "Project #" + v}
	case personIDs:
		return choice{Value: v, Name: "Person #" + v, Word: "Person #" + v}
	}
	return choice{Value: v, Name: v, Word: v}
}

// chips are the filters in effect from the request or a default, in the
// popover's order. Locked filters never show.
func (f filterSet) chips(o filterOptions) []chipData {
	var out []chipData
	for _, fd := range fields {
		cur := f.current(fd)
		if len(cur) == 0 {
			continue
		}
		var names []string
		for _, v := range cur {
			names = append(names, f.named(fd, v, o).Word)
		}
		remove := f.link(fd.Param, nil)
		if _, ok := f.at.defaulted(fd); ok {
			remove = f.link(fd.Param, []string{"all"})
		}
		out = append(out, chipData{Param: fd.Param, Field: fd.Name, Values: strings.Join(names, ", "), Remove: remove})
	}
	return out
}

// allows reports whether status is within the status filter in effect, so a
// row whose status changed between the list read and its detail read is left
// out as a locked filter's would be.
func (f filterSet) allows(status store.Status) bool {
	fd, _ := fieldAt("status")
	cur := f.current(fd)
	return len(cur) == 0 || slices.Contains(cur, string(status))
}

// headerData is the view header: its bar, the search box, the chips and the
// popover.
type headerData struct {
	Name, Day, Path string
	// Live is the page's own header, which a fragment refreshes by its id;
	// Inert draws it from made-up data with nothing linked.
	Live, Inert bool
	// OpenField draws the menu open in the flow with that field's submenu, as
	// the design page does; only an inert header has one.
	OpenField string
	// SearchBox draws the search box, which a view set up in advance lacks.
	SearchBox bool
	Search    string
	Hidden    []confirmField
	Chips     []chipData
	Reset     string
	Menu      []menuField
	// Display is the Display popover's Ordering row, Toggles its switch rows
	// and Props its property chips. Changed marks the button while any of
	// them differs from the view's defaults, and Changes names what does.
	Display displayData
	Toggles []displayToggle
	Props   []displayChip
	Changed bool
	Changes []string
	// DisplayReset puts the display back to the defaults; empty while it is.
	DisplayReset string
	// OpenDisplay draws the Display popover open in the flow; only an inert
	// header has it.
	OpenDisplay bool
	// Panel hides or shows the issue panel.
	Panel panelToggle
}

func (f filterSet) header(name, day string, o filterOptions) headerData {
	h := headerData{Name: name, Day: day, Path: f.at.Path, Live: true, SearchBox: !f.at.NoSearch, Search: f.Search, Hidden: f.hidden(), Chips: f.chips(o), Menu: f.menu(o),
		Display: f.display(), Toggles: f.toggles(), Props: f.propertyChips()}
	h.Changes = f.changes()
	h.Changed = len(h.Changes) > 0
	if h.Changed {
		h.DisplayReset = f.displayReset()
	}
	if f.Filtered() {
		h.Reset = f.reset()
	}
	return h
}
