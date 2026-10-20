// Package query is the view a list is asked for with, in a shape inspired by
// WordPress DataViews, and the compiler that turns a view into SQL from a
// fixed table of fields. Nothing in a view reaches SQL except as a bound
// argument.
package query

// Operator names are the same in every layer, so a view passes between them
// as is.
type Operator string

const (
	OpIs        Operator = "is"
	OpIsNot     Operator = "is_not"
	OpIsAny     Operator = "is_any"
	OpIsNone    Operator = "is_none"
	OpIsAll     Operator = "is_all"
	OpBefore    Operator = "before"
	OpAfter     Operator = "after"
	OpBeforeInc Operator = "before_inc"
	OpAfterInc  Operator = "after_inc"
	OpOn        Operator = "on"
)

type Direction string

const (
	Asc  Direction = "asc"
	Desc Direction = "desc"
)

type Filter struct {
	Field    string   `json:"field"`
	Operator Operator `json:"operator"`
	Value    any      `json:"value"`
}

type Sort struct {
	Field     string    `json:"field"`
	Direction Direction `json:"direction"`
}

// A view's page size is DefaultPerPage when it gives none, and EveryMatch
// asks for the whole list on one page, so a list that grows never comes back
// whole unless someone asked for it.
const (
	DefaultPerPage = 30
	EveryMatch     = -1
)

// perPageRule is the message for a page size a view cannot have.
const perPageRule = "per_page must be 1 or more, or -1 for every match."

// View asks for a list. Page 0 is the first page; PerPage 0 is DefaultPerPage.
type View struct {
	Search  string   `json:"search,omitempty"`
	Filters []Filter `json:"filters,omitempty"`
	Sort    *Sort    `json:"sort,omitempty"`
	Page    int      `json:"page,omitzero"`
	PerPage int      `json:"per_page,omitzero"`
}

// Page is one page of a list, with the view as it was applied: defaults
// filled in, the sort used and the page number.
type Page[T any] struct {
	Items      []T
	Total      int
	Page       int
	PerPage    int
	TotalPages int
	View       View
}

// NewPage builds the page result for items out of total matches under the
// applied view v.
func NewPage[T any](items []T, total int, v View) Page[T] {
	p := Page[T]{Items: items, Total: total, Page: v.Page, PerPage: v.PerPage, View: v}
	switch {
	case total == 0:
	// EveryMatch; an applied view never holds 0, which would divide by zero.
	case v.PerPage < 1:
		p.TotalPages = 1
	default:
		// Not (total+size-1)/size, which overflows for a huge page size.
		p.TotalPages = total / v.PerPage
		if total%v.PerPage != 0 {
			p.TotalPages++
		}
	}
	return p
}

// Is and the helpers below build filters for Go callers.
func Is(field string, value any) Filter     { return Filter{field, OpIs, value} }
func IsNot(field string, value any) Filter  { return Filter{field, OpIsNot, value} }
func IsAny(field string, values any) Filter { return Filter{field, OpIsAny, values} }
func IsNone(field string, values any) Filter {
	return Filter{field, OpIsNone, values}
}
func IsAll(field string, values any) Filter { return Filter{field, OpIsAll, values} }
func Where(field string, op Operator, value any) Filter {
	return Filter{field, op, value}
}
