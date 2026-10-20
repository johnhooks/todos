package query

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"todos/internal/errs"
)

// Field is one name a view may filter by. Column fields are compared
// directly; anything else, such as a subquery or a test against today, gives
// Where.
type Field struct {
	Kind     Kind
	Values   []string // the members of an Enum
	Ops      []Operator
	Nullable bool // is and is_not accept null, matching an empty field

	Column string           // the SQL compared, when Where is nil
	Encode func(string) any // an Enum member's stored value, when it differs

	// Where builds the clause for one filter from its decoded, encoded
	// values: one for is, is_not and the date operators, several for the list
	// operators, none for null.
	Where func(op Operator, vals []any) (string, []any)
}

// SortKey is how one field orders a list.
type SortKey struct {
	Expr  string   // what is sorted on
	Empty string   // SQL that is true when the value is empty; those rows go last
	Then  []string // fixed ascending orderings before the id
}

// Definition is everything a list allows. The store builds one per read, so
// Defaults and Where may close over the current day.
type Definition struct {
	Fields      map[string]Field
	Sorts       map[string]SortKey
	DefaultSort Sort
	ID          string // the id column, the last tiebreak of every sort

	Search   func(text string) (string, []any) // nil rejects a search
	Defaults func(v View) []Filter             // added for fields the view leaves out

	Location   *time.Location         // whose days DateTime dates mean
	FormatTime func(time.Time) string // how DateTime columns are stored
}

// The limits keep a view inside what SQLite runs: its expression depth,
// bound variables and LIKE pattern length. A view past one would otherwise
// fail inside the query as an internal error that cannot name the key.
const (
	MaxFilters      = 100
	MaxFilterValues = 500
	MaxValues       = 5000
	MaxSearch       = 500
)

// Compiled is a view turned into SQL for one Definition.
type Compiled struct {
	Where   string // conditions joined with AND; empty when none
	Args    []any
	OrderBy string
	Limit   int // 0 for no limit
	Offset  int
	View    View // as applied

	beyond bool // the offset is too large to count, so past every match
}

// Skip reports that the page asked for lies past every match: with no limit
// all matches are on page 1.
func (c Compiled) Skip() bool { return c.beyond || (c.Limit == 0 && c.View.Page > 1) }

func Compile(v View, d Definition) (Compiled, error) {
	var c Compiled
	var where []string
	if d.Location == nil {
		d.Location = time.Local
	}
	if err := checkLimits(v, d); err != nil {
		return c, err
	}

	if s := strings.TrimSpace(v.Search); s != "" {
		if d.Search == nil {
			return c, errs.Field("search", "This list cannot be searched.")
		}
		clause, args := d.Search(s)
		where, c.Args = append(where, clause), append(c.Args, args...)
	}

	applied := slices.Clone(v.Filters)
	present := map[string]bool{}
	for _, f := range v.Filters {
		present[f.Field] = true
	}
	if d.Defaults != nil {
		for _, f := range d.Defaults(v) {
			if !present[f.Field] {
				applied = append(applied, f)
			}
		}
	}
	for i, f := range applied {
		clause, args, err := d.filter(i, f)
		if err != nil {
			return c, err
		}
		where, c.Args = append(where, clause), append(c.Args, args...)
	}
	c.Where = strings.Join(where, " AND ")

	sort := d.DefaultSort
	if v.Sort != nil {
		sort = *v.Sort
		if sort.Direction == "" {
			sort.Direction = Asc
		}
	}
	key, ok := d.Sorts[sort.Field]
	if !ok {
		return c, errs.Field("sort", fmt.Sprintf("This list cannot be sorted by %s.", quote(sort.Field)))
	}
	if sort.Direction != Asc && sort.Direction != Desc {
		return c, errs.Field("sort", "The sort direction must be asc or desc.")
	}
	dir := " ASC"
	if sort.Direction == Desc {
		dir = " DESC"
	}
	var order []string
	if key.Empty != "" {
		order = append(order, key.Empty)
	}
	order = append(order, key.Expr+dir)
	order = append(order, key.Then...)
	c.OrderBy = strings.Join(append(order, d.ID+dir), ", ")

	switch {
	case v.PerPage < EveryMatch:
		return c, errs.Field("per_page", perPageRule)
	case v.Page < 0:
		return c, errs.Field("page", "page must be 1 or more.")
	}
	page := max(v.Page, 1)
	perPage := v.PerPage
	if perPage == 0 {
		perPage = DefaultPerPage
	}
	if perPage != EveryMatch {
		c.Limit = perPage
		if page-1 > math.MaxInt/perPage {
			c.beyond = true
		} else {
			c.Offset = (page - 1) * perPage
		}
	}

	c.View = View{Search: v.Search, Filters: applied, Sort: &sort, Page: page, PerPage: perPage}
	return c, nil
}

// checkLimits judges only what the caller added. A list returns its view
// with the defaults written out, to be passed back, so one copy of each
// filter the definition would add for v is not counted; a second copy is.
func checkLimits(v View, d Definition) error {
	if n := utf8.RuneCountInString(v.Search); n > MaxSearch {
		return errs.Field("search", fmt.Sprintf("The search must be at most %d characters; it is %d.", MaxSearch, n))
	}
	if strings.ContainsRune(v.Search, 0) {
		return errs.Field("search", "The search must not hold a NUL character.")
	}
	var defaults []Filter
	if d.Defaults != nil {
		defaults = d.Defaults(v)
	}
	filters, total := 0, 0
	for i, f := range v.Filters {
		n := 1
		if list, ok := toList(f.Value); ok {
			n = len(list)
		}
		if n > MaxFilterValues {
			return errs.Field(fmt.Sprintf("filters[%d]", i), fmt.Sprintf("Filter %d: %s holds %d values; the most is %d.", i+1, f.Field, n, MaxFilterValues))
		}
		if j := slices.IndexFunc(defaults, func(def Filter) bool { return sameFilter(f, def) }); j >= 0 {
			defaults = slices.Delete(defaults, j, j+1)
			continue
		}
		filters, total = filters+1, total+n
	}
	if filters > MaxFilters {
		return errs.Field("filters", fmt.Sprintf("A view holds at most %d filters; this one has %d.", MaxFilters, filters))
	}
	if total > MaxValues {
		return errs.Field("filters", fmt.Sprintf("A view holds at most %d filter values in all; this one has %d.", MaxValues, total))
	}
	return nil
}

// sameFilter compares filters as JSON, since a view passed back holds the
// defaults' values as decoded JSON rather than their Go types.
func sameFilter(a, b Filter) bool {
	if a.Field != b.Field || a.Operator != b.Operator {
		return false
	}
	av, aerr := jsonv2.Marshal(a.Value, jsonv2.Deterministic(true), jsontext.AllowInvalidUTF8(true))
	bv, berr := jsonv2.Marshal(b.Value, jsonv2.Deterministic(true), jsontext.AllowInvalidUTF8(true))
	return aerr == nil && berr == nil && string(av) == string(bv)
}

// FilterError is the cause of an invalid filter. A caller that built the
// view from its own inputs, such as the CLI's flags, reads it to name the
// input instead of the filter.
type FilterError struct {
	Index  int    // the filter's place in the view, from 0
	Detail string // what was wrong, without the place
}

func (e *FilterError) Error() string { return fmt.Sprintf("filter %d: %s", e.Index+1, e.Detail) }

// filter compiles filter i, naming it in any error by its place in the view.
func (d Definition) filter(i int, f Filter) (string, []any, error) {
	fail := func(format string, args ...any) (string, []any, error) {
		cause := &FilterError{Index: i, Detail: fmt.Sprintf(format, args...)}
		e := errs.Wrap(cause, errs.CodeInvalid, fmt.Sprintf("Filter %d: %s", i+1, cause.Detail))
		e.Field = fmt.Sprintf("filters[%d]", i)
		return "", nil, e
	}
	field, ok := d.Fields[f.Field]
	if !ok {
		return fail("%s is not a field this list can be filtered by.", quote(f.Field))
	}
	if !slices.Contains(field.Ops, f.Operator) {
		return fail("%s does not take the operator %s.", f.Field, quote(string(f.Operator)))
	}

	var vals []any
	switch f.Operator {
	case OpIsAny, OpIsNone, OpIsAll:
		list, ok := toList(f.Value)
		if !ok || len(list) == 0 {
			return fail("%s %s needs a list of one or more values.", f.Field, f.Operator)
		}
		limit := -1
		switch field.Kind {
		case Bool:
			limit = len(booleanValues)
		case Enum:
			limit = len(field.Values)
		}
		if limit >= 0 && len(list) > limit {
			return fail("%s %s accepts at most %d values.", f.Field, f.Operator, limit)
		}
		seen := make(map[any]bool)
		for _, x := range list {
			v, msg := field.decode(x, d.Location)
			if msg != "" {
				return fail("each %s value %s.", f.Field, msg)
			}
			if limit >= 0 {
				if seen[v] {
					return fail("%s %s needs distinct values.", f.Field, f.Operator)
				}
				seen[v] = true
			}
			vals = append(vals, v)
		}
	default:
		if f.Value == nil {
			if !field.Nullable || (f.Operator != OpIs && f.Operator != OpIsNot) {
				return fail("%s %s needs a value.", f.Field, f.Operator)
			}
			break
		}
		if (field.Kind == Date || field.Kind == DateTime) && (f.Operator == OpIs || f.Operator == OpIsNot) {
			return fail("%s %s takes only null; compare dates with before, after or on.", f.Field, f.Operator)
		}
		v, msg := field.decode(f.Value, d.Location)
		if msg != "" {
			return fail("%s %s.", f.Field, msg)
		}
		if m, ok := v.(Moment); ok && f.Operator == OpOn && !m.Day {
			return fail("%s on needs a date, not a time.", f.Field)
		}
		vals = []any{v}
	}

	for i, v := range vals {
		if s, ok := v.(string); ok && field.Encode != nil {
			vals[i] = field.Encode(s)
		}
	}
	if field.Where != nil {
		clause, args := field.Where(f.Operator, vals)
		return clause, args, nil
	}
	clause, args := d.column(field, f.Operator, vals)
	return clause, args, nil
}

// column compares a column field. is_not and is_none match an empty field, as
// it equals none of the values.
func (d Definition) column(field Field, op Operator, vals []any) (string, []any) {
	col := field.Column
	if len(vals) == 0 {
		if op == OpIs {
			return col + " IS NULL", nil
		}
		return col + " IS NOT NULL", nil
	}
	if m, ok := vals[0].(Moment); ok {
		return d.moment(col, op, m)
	}
	switch op {
	case OpIs:
		return col + " = ?", vals
	case OpIsNot:
		return "(" + col + " IS NULL OR " + col + " != ?)", vals
	case OpIsAny:
		return col + " IN (" + placeholders(len(vals)) + ")", vals
	case OpIsNone:
		return "(" + col + " IS NULL OR " + col + " NOT IN (" + placeholders(len(vals)) + "))", vals
	case OpBefore:
		return col + " < ?", vals
	case OpAfter:
		return col + " > ?", vals
	case OpBeforeInc:
		return col + " <= ?", vals
	case OpAfterInc:
		return col + " >= ?", vals
	case OpOn:
		return col + " = ?", vals
	}
	panic("query: operator " + string(op) + " has no column form")
}

// moment compares a stored time with a day or an instant. A day runs from
// Start to just before End. An instant within a second compares with the
// whole second that keeps the comparison exact: 09:00:00 is before
// 09:00:00.5, so before reads up to the next second and before_inc up to this
// one.
func (d Definition) moment(col string, op Operator, m Moment) (string, []any) {
	start, end := d.FormatTime(m.Start), d.FormatTime(m.End)
	switch op {
	case OpBefore:
		if m.Day {
			return col + " < ?", []any{start}
		}
		return col + " < ?", []any{end}
	case OpAfterInc:
		if m.Day {
			return col + " >= ?", []any{start}
		}
		return col + " >= ?", []any{end}
	case OpAfter:
		if m.Day {
			return col + " >= ?", []any{end}
		}
		return col + " > ?", []any{start}
	case OpBeforeInc:
		if m.Day {
			return col + " < ?", []any{end}
		}
		return col + " <= ?", []any{start}
	case OpOn:
		return "(" + col + " >= ? AND " + col + " < ?)", []any{start, end}
	}
	panic("query: operator " + string(op) + " has no time form")
}

func placeholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?, ", n), ", ")
}
