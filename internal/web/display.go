package web

import (
	"slices"
	"strings"

	"todos/internal/errs"
	"todos/internal/query"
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

// displayName names the Display button and, while the ordering is not the
// default, the ordering in effect, which the button's mark shows.
func (h headerData) displayName() string {
	if !h.Reordered {
		return "Display"
	}
	return "Display, ordered by " + h.OrderName
}
