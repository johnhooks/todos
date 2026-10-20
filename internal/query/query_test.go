package query

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"todos/internal/errs"
)

// mst is a fixed zone so day boundaries do not depend on the machine.
var mst = time.FixedZone("MST", -7*3600)

func testDefinition() Definition {
	return Definition{
		Fields: map[string]Field{
			"status": {Kind: Enum, Values: []string{"open", "waiting", "done", "dropped"},
				Ops: []Operator{OpIs, OpIsNot, OpIsAny, OpIsNone}, Column: "i.status"},
			"priority": {Kind: Enum, Values: []string{"urgent", "none"}, Ops: []Operator{OpIs, OpIsAny},
				Column: "i.priority", Encode: func(s string) any { return map[string]int{"urgent": 1, "none": 0}[s] }},
			"project_id": {Kind: ID, Ops: []Operator{OpIs, OpIsNot, OpIsAny, OpIsNone}, Nullable: true, Column: "i.project_id"},
			"labels": {Kind: Text, Ops: []Operator{OpIsAny, OpIsAll},
				Where: func(op Operator, vals []any) (string, []any) { return "labels(" + string(op) + ")", vals }},
			"due_on": {Kind: Date, Ops: []Operator{OpIs, OpIsNot, OpBefore, OpBeforeInc, OpAfter, OpAfterInc, OpOn},
				Nullable: true, Column: "i.due_on"},
			"closed_at": {Kind: DateTime, Ops: []Operator{OpIs, OpBefore, OpBeforeInc, OpAfter, OpAfterInc, OpOn},
				Nullable: true, Column: "i.closed_at"},
			"snoozed": {Kind: Bool, Ops: []Operator{OpIs, OpIsAny},
				Where: func(op Operator, vals []any) (string, []any) { return "snoozed(?)", vals[:1] }},
		},
		Sorts: map[string]SortKey{
			"priority": {Expr: "i.priority", Empty: "i.priority = 0", Then: []string{"i.created_at"}},
			"due_on":   {Expr: "i.due_on", Empty: "i.due_on IS NULL"},
			"id":       {Expr: "i.id"},
		},
		DefaultSort: Sort{"priority", Asc},
		ID:          "i.id",
		Search:      func(text string) (string, []any) { return "i.title LIKE ?", []any{"%" + text + "%"} },
		Defaults: func(View) []Filter {
			return []Filter{IsAny("status", []string{"open", "waiting"})}
		},
		Location:   mst,
		FormatTime: func(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05Z") },
	}
}

func TestViewJSON(t *testing.T) {
	v := View{
		Search:  "rebase",
		Filters: []Filter{IsAny("status", []string{"done"})},
		Sort:    &Sort{"due_on", Desc},
		Page:    2,
		PerPage: 20,
	}
	b, err := jsonv2.Marshal(v, jsonv2.Deterministic(true))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"search":"rebase","filters":[{"field":"status","operator":"is_any","value":["done"]}],"sort":{"field":"due_on","direction":"desc"},"page":2,"per_page":20}`
	if string(b) != want {
		t.Fatalf("JSON = %s\nwant   %s", b, want)
	}
	var back View
	if err := jsonv2.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	again, _ := jsonv2.Marshal(back, jsonv2.Deterministic(true))
	if string(again) != want {
		t.Errorf("round trip = %s", again)
	}
}

func TestDecode(t *testing.T) {
	tests := []struct {
		name    string
		field   Field
		in      any
		want    any
		wantBad bool
	}{
		{name: "id from a whole float", field: Field{Kind: ID}, in: 4.0, want: int64(4)},
		{name: "error on id from a digit string", field: Field{Kind: ID}, in: "4", wantBad: true},
		{name: "id from a JSON number", field: Field{Kind: ID}, in: json.Number("4"), want: int64(4)},
		{name: "error on id from a JSON fraction", field: Field{Kind: ID}, in: json.Number("4.5"), wantBad: true},
		{name: "error on id from a float past int64", field: Field{Kind: ID}, in: 9223372036854775807.0, wantBad: true},
		{name: "error on text from a JSON number", field: Field{Kind: Text}, in: json.Number("5"), wantBad: true},
		{name: "error on enum from a JSON number", field: Field{Kind: Enum, Values: []string{"5"}}, in: json.Number("5"), wantBad: true},
		{name: "id from int64", field: Field{Kind: ID}, in: int64(4), want: int64(4)},
		{name: "id fraction", field: Field{Kind: ID}, in: 4.5, wantBad: true},
		{name: "id zero", field: Field{Kind: ID}, in: 0, wantBad: true},
		{name: "id negative", field: Field{Kind: ID}, in: -3, wantBad: true},
		{name: "id word", field: Field{Kind: ID}, in: "four", wantBad: true},
		{name: "bool", field: Field{Kind: Bool}, in: true, want: true},
		{name: "bool from string", field: Field{Kind: Bool}, in: "true", wantBad: true},
		{name: "enum member", field: Field{Kind: Enum, Values: []string{"open"}}, in: "open", want: "open"},
		{name: "enum other", field: Field{Kind: Enum, Values: []string{"open"}}, in: "critical", wantBad: true},
		{name: "enum case", field: Field{Kind: Enum, Values: []string{"open"}}, in: "Open", wantBad: true},
		{name: "text trimmed", field: Field{Kind: Text}, in: " qa ", want: "qa"},
		{name: "text empty", field: Field{Kind: Text}, in: "  ", wantBad: true},
		{name: "date", field: Field{Kind: Date}, in: "2026-10-20", want: "2026-10-20"},
		{name: "date word", field: Field{Kind: Date}, in: "friday", wantBad: true},
		{name: "date time for date", field: Field{Kind: Date}, in: "2026-10-20T09:00:00Z", wantBad: true},
		{name: "day", field: Field{Kind: DateTime}, in: "2026-10-15", want: Moment{
			Start: time.Date(2026, 10, 15, 0, 0, 0, 0, mst), End: time.Date(2026, 10, 16, 0, 0, 0, 0, mst), Day: true}},
		{name: "instant", field: Field{Kind: DateTime}, in: "2026-10-15T09:00:00-07:00", want: Moment{
			Start: time.Date(2026, 10, 15, 9, 0, 0, 0, mst), End: time.Date(2026, 10, 15, 9, 0, 0, 0, mst)}},
		{name: "time without offset", field: Field{Kind: DateTime}, in: "2026-10-15T09:00:00", wantBad: true},
		{name: "instant within a second", field: Field{Kind: DateTime}, in: "2026-10-15T09:00:00.5-07:00", want: Moment{
			Start: time.Date(2026, 10, 15, 9, 0, 0, 0, mst), End: time.Date(2026, 10, 15, 9, 0, 1, 0, mst)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, msg := tt.field.decode(tt.in, mst)
			if (msg != "") != tt.wantBad {
				t.Fatalf("decode(%v) message %q, want bad %v", tt.in, msg, tt.wantBad)
			}
			if tt.wantBad {
				return
			}
			if m, ok := got.(Moment); ok {
				w := tt.want.(Moment)
				if !m.Start.Equal(w.Start) || !m.End.Equal(w.End) || m.Day != w.Day {
					t.Errorf("decode(%v) = %+v, want %+v", tt.in, m, w)
				}
				return
			}
			if got != tt.want {
				t.Errorf("decode(%v) = %#v, want %#v", tt.in, got, tt.want)
			}
		})
	}
}

func TestCompileErrors(t *testing.T) {
	tests := []struct {
		name      string
		view      View
		noSearch  bool
		wantField string
		wantMsg   string
	}{
		{name: "unknown field", view: View{Filters: []Filter{Is("assignee", "Sam")}},
			wantField: "filters[0]", wantMsg: `Filter 1: "assignee"`},
		{name: "second filter named", view: View{Filters: []Filter{Is("status", "done"), Is("assignee", "Sam")}},
			wantField: "filters[1]", wantMsg: "Filter 2:"},
		{name: "operator not allowed", view: View{Filters: []Filter{Where("status", OpBefore, "2026-10-20")}},
			wantField: "filters[0]", wantMsg: `status does not take the operator "before"`},
		{name: "unknown operator", view: View{Filters: []Filter{Where("status", "equals", "done")}},
			wantField: "filters[0]", wantMsg: `"equals"`},
		{name: "value not allowed", view: View{Filters: []Filter{Is("priority", "critical")}},
			wantField: "filters[0]", wantMsg: "priority must be urgent or none"},
		{name: "list value not allowed", view: View{Filters: []Filter{IsAny("status", []any{"done", "closed"})}},
			wantField: "filters[0]", wantMsg: "each status value must be"},
		{name: "repeated boolean", view: View{Filters: []Filter{IsAny("snoozed", []bool{false, false})}}, wantField: "filters[0]", wantMsg: "distinct"},
		{name: "too many booleans", view: View{Filters: []Filter{IsAny("snoozed", []bool{false, true, false})}}, wantField: "filters[0]", wantMsg: "at most 2"},
		{name: "repeated enum", view: View{Filters: []Filter{IsAny("status", []string{"open", "open"})}}, wantField: "filters[0]", wantMsg: "distinct"},
		{name: "too many enum members", view: View{Filters: []Filter{IsAny("priority", []string{"urgent", "none", "urgent"})}}, wantField: "filters[0]", wantMsg: "at most 2"},
		{name: "empty list value", view: View{Filters: []Filter{IsAny("status", []string{})}},
			wantField: "filters[0]", wantMsg: "needs a list of one or more values"},
		{name: "single value for a list operator", view: View{Filters: []Filter{IsAny("status", "done")}},
			wantField: "filters[0]", wantMsg: "needs a list"},
		{name: "null where not allowed", view: View{Filters: []Filter{Is("status", nil)}},
			wantField: "filters[0]", wantMsg: "needs a value"},
		{name: "date given to is", view: View{Filters: []Filter{Is("due_on", "2026-10-20")}},
			wantField: "filters[0]", wantMsg: "takes only null"},
		{name: "time given to on", view: View{Filters: []Filter{Where("closed_at", OpOn, "2026-10-15T09:00:00Z")}},
			wantField: "filters[0]", wantMsg: "needs a date, not a time"},
		{name: "unsortable field", view: View{Sort: &Sort{"labels", Asc}},
			wantField: "sort", wantMsg: `cannot be sorted by "labels"`},
		{name: "bad direction", view: View{Sort: &Sort{"id", "up"}}, wantField: "sort"},
		{name: "per_page below every match", view: View{PerPage: -2}, wantField: "per_page"},
		{name: "negative page", view: View{Page: -1}, wantField: "page"},
		{name: "search where not allowed", view: View{Search: "x"}, noSearch: true, wantField: "search"},
		{name: "too many filters", view: View{Filters: repeat(Is("status", "open"), MaxFilters+1)},
			wantField: "filters", wantMsg: "at most 100 filters"},
		{name: "too many values", view: View{Filters: []Filter{IsAny("project_id", ids(MaxFilterValues+1))}},
			wantField: "filters[0]", wantMsg: "project_id holds 501 values"},
		{name: "too many values in all", view: View{Filters: repeat(IsAny("project_id", ids(MaxFilterValues)), MaxValues/MaxFilterValues+1)},
			wantField: "filters", wantMsg: "at most 5000 filter values"},
		{name: "search too long", view: View{Search: strings.Repeat("é", MaxSearch+1)}, wantField: "search", wantMsg: "at most 500 characters"},
		{name: "NUL in a search", view: View{Search: "a\x00b"}, wantField: "search", wantMsg: "NUL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := testDefinition()
			if tt.noSearch {
				d.Search = nil
			}
			_, err := Compile(tt.view, d)
			if !errors.Is(err, errs.Invalid) {
				t.Fatalf("err = %v, want invalid", err)
			}
			if got := errs.FieldOf(err); got != tt.wantField {
				t.Errorf("field = %q, want %q", got, tt.wantField)
			}
			if _, msg := errs.Public(err); !strings.Contains(msg, tt.wantMsg) {
				t.Errorf("message = %q, want it to contain %q", msg, tt.wantMsg)
			}
		})
	}
}

func repeat(f Filter, n int) []Filter {
	out := make([]Filter, n)
	for i := range out {
		out[i] = f
	}
	return out
}

func ids(n int) []int64 {
	out := make([]int64, n)
	for i := range out {
		out[i] = int64(i + 1)
	}
	return out
}

func TestAtTheLimits(t *testing.T) {
	labels := make([]string, MaxFilterValues)
	for i := range labels {
		labels[i] = fmt.Sprintf("l%d", i)
	}
	filters := append(repeat(Is("status", "open"), MaxFilters-1), IsAll("labels", labels))
	c, err := Compile(View{Search: strings.Repeat("é", MaxSearch), Filters: filters}, testDefinition())
	if err != nil {
		t.Fatalf("Compile at the limits: %v", err)
	}
	if len(c.Args) != 1+MaxFilters-1+MaxFilterValues {
		t.Errorf("args = %d", len(c.Args))
	}
}

func TestDefaultsOutsideTheLimits(t *testing.T) {
	d := testDefinition()
	// On another field, so the status default is added.
	full := repeat(Is("priority", "urgent"), MaxFilters)
	c, err := Compile(View{Filters: full}, d)
	if err != nil {
		t.Fatal(err)
	}
	// The applied view adds the status default; passed back as JSON it must
	// run, its default counted once and not at all.
	b, err := jsonv2.Marshal(c.View, jsonv2.Deterministic(true))
	if err != nil {
		t.Fatal(err)
	}
	back, err := ParseView(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(back.Filters) != MaxFilters+1 {
		t.Fatalf("applied view holds %d filters, want %d", len(back.Filters), MaxFilters+1)
	}
	if _, err := Compile(back, d); err != nil {
		t.Errorf("applied view passed back: %v", err)
	}

	def := IsAny("status", []string{"open", "waiting"})
	tests := []struct {
		name      string
		filters   []Filter
		wantField string
	}{
		{name: "one copy of a default is free", filters: append(slices.Clone(full), def)},
		{name: "a second copy counts", filters: append(slices.Clone(full), def, def), wantField: "filters"},
		{name: "a default with other values counts", filters: append(slices.Clone(full), IsAny("status", []string{"done"})), wantField: "filters"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Compile(View{Filters: tt.filters}, d)
			if got := errs.FieldOf(err); got != tt.wantField || (tt.wantField != "" && !errors.Is(err, errs.Invalid)) {
				t.Errorf("err = %v (field %q), want field %q", err, got, tt.wantField)
			}
		})
	}
}

func TestCompile(t *testing.T) {
	tests := []struct {
		name        string
		view        View
		wantWhere   string
		wantArgs    []any
		wantOrder   string
		wantLimit   int
		wantOffset  int
		wantFilters []Filter
	}{
		{
			name:        "defaults shown",
			view:        View{},
			wantWhere:   "i.status IN (?, ?)",
			wantArgs:    []any{"open", "waiting"},
			wantOrder:   "i.priority = 0, i.priority ASC, i.created_at, i.id ASC",
			wantFilters: []Filter{IsAny("status", []string{"open", "waiting"})},
		},
		{
			name:        "replacing a default",
			view:        View{Filters: []Filter{IsAny("status", []string{"done", "dropped"})}},
			wantWhere:   "i.status IN (?, ?)",
			wantArgs:    []any{"done", "dropped"},
			wantFilters: []Filter{IsAny("status", []string{"done", "dropped"})},
		},
		{
			name:      "is_not matches empty",
			view:      View{Filters: []Filter{IsNot("project_id", 3.0)}},
			wantWhere: "(i.project_id IS NULL OR i.project_id != ?) AND i.status IN (?, ?)",
			wantArgs:  []any{int64(3), "open", "waiting"},
		},
		{
			name:      "is_none matches empty",
			view:      View{Filters: []Filter{IsNone("project_id", []int64{3})}},
			wantWhere: "(i.project_id IS NULL OR i.project_id NOT IN (?)) AND i.status IN (?, ?)",
			wantArgs:  []any{int64(3), "open", "waiting"},
		},
		{
			name:      "null",
			view:      View{Filters: []Filter{Is("project_id", nil)}},
			wantWhere: "i.project_id IS NULL AND i.status IN (?, ?)",
			wantArgs:  []any{"open", "waiting"},
		},
		{
			name:      "encoded enum",
			view:      View{Filters: []Filter{Is("priority", "none")}},
			wantWhere: "i.priority = ? AND i.status IN (?, ?)",
			wantArgs:  []any{0, "open", "waiting"},
		},
		{
			name:      "custom field",
			view:      View{Filters: []Filter{IsAll("labels", []string{"review", "ops"})}},
			wantWhere: "labels(is_all) AND i.status IN (?, ?)",
			wantArgs:  []any{"review", "ops", "open", "waiting"},
		},
		{
			name:      "due on or before",
			view:      View{Filters: []Filter{Where("due_on", OpBeforeInc, "2026-10-20")}},
			wantWhere: "i.due_on <= ? AND i.status IN (?, ?)",
			wantArgs:  []any{"2026-10-20", "open", "waiting"},
		},
		{
			name:      "closed on a local day",
			view:      View{Filters: []Filter{Where("closed_at", OpOn, "2026-10-15")}},
			wantWhere: "(i.closed_at >= ? AND i.closed_at < ?) AND i.status IN (?, ?)",
			wantArgs:  []any{"2026-10-15T07:00:00Z", "2026-10-16T07:00:00Z", "open", "waiting"},
		},
		{
			name:      "on or before a day runs to its end",
			view:      View{Filters: []Filter{Where("closed_at", OpBeforeInc, "2026-10-15")}},
			wantWhere: "i.closed_at < ? AND i.status IN (?, ?)",
			wantArgs:  []any{"2026-10-16T07:00:00Z", "open", "waiting"},
		},
		{
			name:      "after a day starts at its end",
			view:      View{Filters: []Filter{Where("closed_at", OpAfter, "2026-10-15")}},
			wantWhere: "i.closed_at >= ? AND i.status IN (?, ?)",
			wantArgs:  []any{"2026-10-16T07:00:00Z", "open", "waiting"},
		},
		{
			name:      "on or after an instant",
			view:      View{Filters: []Filter{Where("closed_at", OpAfterInc, "2026-10-15T09:00:00-07:00")}},
			wantWhere: "i.closed_at >= ? AND i.status IN (?, ?)",
			wantArgs:  []any{"2026-10-15T16:00:00Z", "open", "waiting"},
		},
		{
			name:      "before an instant within a second, up to the next second",
			view:      View{Filters: []Filter{Where("closed_at", OpBefore, "2026-10-15T09:00:00.5Z")}},
			wantWhere: "i.closed_at < ? AND i.status IN (?, ?)",
			wantArgs:  []any{"2026-10-15T09:00:01Z", "open", "waiting"},
		},
		{
			name:      "on or after an instant within a second, from the next second",
			view:      View{Filters: []Filter{Where("closed_at", OpAfterInc, "2026-10-15T09:00:00.5Z")}},
			wantWhere: "i.closed_at >= ? AND i.status IN (?, ?)",
			wantArgs:  []any{"2026-10-15T09:00:01Z", "open", "waiting"},
		},
		{
			name:      "after an instant within a second, past this second",
			view:      View{Filters: []Filter{Where("closed_at", OpAfter, "2026-10-15T09:00:00.5Z")}},
			wantWhere: "i.closed_at > ? AND i.status IN (?, ?)",
			wantArgs:  []any{"2026-10-15T09:00:00Z", "open", "waiting"},
		},
		{
			name:      "on or before an instant within a second, up to this second",
			view:      View{Filters: []Filter{Where("closed_at", OpBeforeInc, "2026-10-15T09:00:00.5Z")}},
			wantWhere: "i.closed_at <= ? AND i.status IN (?, ?)",
			wantArgs:  []any{"2026-10-15T09:00:00Z", "open", "waiting"},
		},
		{
			name:      "search",
			view:      View{Search: " rebase "},
			wantWhere: "i.title LIKE ? AND i.status IN (?, ?)",
			wantArgs:  []any{"%rebase%", "open", "waiting"},
		},
		{
			name:      "due date descending, empty last",
			view:      View{Sort: &Sort{"due_on", Desc}},
			wantOrder: "i.due_on IS NULL, i.due_on DESC, i.id DESC",
		},
		{
			name:      "direction defaults to ascending",
			view:      View{Sort: &Sort{Field: "id"}},
			wantOrder: "i.id ASC, i.id ASC",
		},
		{
			name:       "second page",
			view:       View{Page: 2, PerPage: 20},
			wantLimit:  20,
			wantOffset: 20,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := Compile(tt.view, testDefinition())
			if err != nil {
				t.Fatal(err)
			}
			if tt.wantWhere != "" && c.Where != tt.wantWhere {
				t.Errorf("where = %q\nwant    %q", c.Where, tt.wantWhere)
			}
			if tt.wantArgs != nil && !reflect.DeepEqual(c.Args, tt.wantArgs) {
				t.Errorf("args = %#v\nwant   %#v", c.Args, tt.wantArgs)
			}
			if tt.wantOrder != "" && c.OrderBy != tt.wantOrder {
				t.Errorf("order = %q\nwant    %q", c.OrderBy, tt.wantOrder)
			}
			// A view that gives no page size gets the default.
			wantLimit := tt.wantLimit
			if tt.view.PerPage == 0 {
				wantLimit = DefaultPerPage
			}
			if c.Limit != wantLimit || c.Offset != tt.wantOffset {
				t.Errorf("limit %d offset %d, want %d and %d", c.Limit, c.Offset, wantLimit, tt.wantOffset)
			}
			if tt.wantFilters != nil && !reflect.DeepEqual(c.View.Filters, tt.wantFilters) {
				t.Errorf("applied filters = %#v\nwant %#v", c.View.Filters, tt.wantFilters)
			}
			if c.View.Page < 1 || c.View.Sort == nil {
				t.Errorf("applied view %+v lacks its page or sort", c.View)
			}
		})
	}
}

func TestNoValueInSQL(t *testing.T) {
	evil := "x'); DROP TABLE issues; --"
	v := View{
		Search: evil,
		Filters: []Filter{
			IsAny("labels", []string{evil}),
			Is("project_id", int64(7)),
			Where("due_on", OpBefore, "2026-10-20"),
		},
	}
	c, err := Compile(v, testDefinition())
	if err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{c.Where, c.OrderBy} {
		for _, s := range []string{evil, "DROP", "2026-10-20", "7"} {
			if strings.Contains(sql, s) {
				t.Errorf("SQL %q contains the value %q", sql, s)
			}
		}
	}
	if !slices.Contains(c.Args, any("%"+evil+"%")) || !slices.Contains(c.Args, any(evil)) {
		t.Errorf("args %v lack the search and label", c.Args)
	}

	// A field or sort name is never SQL either.
	for _, bad := range []View{
		{Filters: []Filter{Is("1=1) OR (1", "x")}},
		{Sort: &Sort{"id; DROP TABLE issues", Asc}},
	} {
		if _, err := Compile(bad, testDefinition()); !errors.Is(err, errs.Invalid) {
			t.Errorf("Compile(%+v) err = %v, want invalid", bad, err)
		}
	}
}

func TestNewPage(t *testing.T) {
	tests := []struct {
		name      string
		total     int
		perPage   int
		wantPages int
	}{
		{name: "nothing", total: 0, perPage: 20, wantPages: 0},
		{name: "every match, none", total: 0, perPage: EveryMatch, wantPages: 0},
		{name: "every match", total: 45, perPage: EveryMatch, wantPages: 1},
		{name: "exact", total: 40, perPage: 20, wantPages: 2},
		{name: "partial last", total: 45, perPage: 20, wantPages: 3},
		{name: "huge per_page", total: 3, perPage: math.MaxInt, wantPages: 1},
		{name: "huge total and per_page", total: math.MaxInt, perPage: math.MaxInt - 1, wantPages: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewPage([]int{}, tt.total, View{Page: 1, PerPage: tt.perPage})
			if p.TotalPages != tt.wantPages || p.Total != tt.total {
				t.Errorf("pages %d total %d, want %d and %d", p.TotalPages, p.Total, tt.wantPages, tt.total)
			}
		})
	}
}

func TestSkip(t *testing.T) {
	tests := []struct {
		name       string
		view       View
		wantSkip   bool
		wantOffset int
	}{
		{name: "page 2 of every match", view: View{Page: 2, PerPage: EveryMatch}, wantSkip: true},
		{name: "page 2 of the default size", view: View{Page: 2}, wantOffset: DefaultPerPage},
		{name: "second page", view: View{Page: 2, PerPage: 20}, wantOffset: 20},
		{name: "page too far to count", view: View{Page: math.MaxInt, PerPage: 2}, wantSkip: true},
		{name: "last page that can be counted", view: View{Page: math.MaxInt, PerPage: 1}, wantOffset: math.MaxInt - 1},
		{name: "second page of a huge per_page", view: View{Page: 2, PerPage: math.MaxInt}, wantOffset: math.MaxInt},
		{name: "third page of a huge per_page", view: View{Page: 3, PerPage: math.MaxInt}, wantSkip: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := Compile(tt.view, testDefinition())
			if err != nil {
				t.Fatal(err)
			}
			if c.Skip() != tt.wantSkip || (!tt.wantSkip && c.Offset != tt.wantOffset) {
				t.Errorf("skip %v offset %d, want %v and %d", c.Skip(), c.Offset, tt.wantSkip, tt.wantOffset)
			}
		})
	}
}

func TestParseView(t *testing.T) {
	tests := []struct {
		name      string
		in        string
		want      View
		wantField string
		wantMsg   string
	}{
		{name: "empty view", in: `{}`},
		{name: "every part", in: `{"search":"rebase","filters":[{"field":"project_id","operator":"is_any","value":[1,2]},{"field":"status","operator":"is","value":"open"}],"sort":{"field":"due_on","direction":"desc"},"page":2,"per_page":20}`,
			want: View{Search: "rebase", Filters: []Filter{IsAny("project_id", []any{json.Number("1"), json.Number("2")}), Is("status", "open")},
				Sort: &Sort{"due_on", Desc}, Page: 2, PerPage: 20}},
		{name: "error on key in another case", in: `{"PER_PAGE":1}`, wantField: "PER_PAGE", wantMsg: `"PER_PAGE" is not a view key`},
		{name: "error on repeated key", in: `{"per_page":2,"per_page":3}`, wantField: "per_page", wantMsg: `gives "per_page" more than once`},
		{name: "page size of 0", in: `{"per_page":0}`, wantField: "per_page", wantMsg: "per_page must be 1 or more, or -1 for every match."},
		{name: "error on unknown key in a filter", in: `{"filters":[{"field":"status","Field":"x"}]}`, wantField: "filters[0].Field"},
		{name: "error on repeated key in a filter", in: `{"filters":[{},{"value":1,"value":2}]}`, wantField: "filters[1].value"},
		{name: "error on unknown key in the sort", in: `{"sort":{"field":"id","dir":"asc"}}`, wantField: "sort.dir"},
		{name: "error on wrong type", in: `{"page":"2"}`, wantField: "page", wantMsg: `"page" in the view must be a whole number.`},
		{name: "error on a string where a list goes", in: `{"filters":"x"}`, wantField: "filters", wantMsg: "must be a list"},
		{name: "error on empty input", in: ` `, wantField: "view", wantMsg: "The view is empty."},
		{name: "error on not an object", in: `[]`, wantField: "view"},
		{name: "error on an empty key", in: `{"":1}`, wantField: "view", wantMsg: `"" is not a view key`},
		{name: "error on a repeated empty key", in: `{"":1,"":2}`, wantField: "view", wantMsg: `"" is not a view key`},
		{name: "error on two values", in: `{} {}`, wantField: "view", wantMsg: "not valid JSON"},
		{name: "error on bad JSON", in: `{"page":`, wantField: "view", wantMsg: "not valid JSON"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseView([]byte(tt.in))
			if tt.wantField == "" {
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, tt.want) {
					t.Errorf("ParseView = %#v\nwant %#v", got, tt.want)
				}
				b, _ := jsonv2.Marshal(got, jsonv2.Deterministic(true))
				if again, err := ParseView(b); err != nil || !reflect.DeepEqual(again, got) {
					t.Errorf("round trip = %#v, %v", again, err)
				}
				return
			}
			if !errors.Is(err, errs.Invalid) || errs.FieldOf(err) != tt.wantField {
				t.Fatalf("err = %v field %q, want invalid naming %q", err, errs.FieldOf(err), tt.wantField)
			}
			if _, msg := errs.Public(err); !strings.Contains(msg, tt.wantMsg) {
				t.Errorf("message = %q, want it to contain %q", msg, tt.wantMsg)
			}
		})
	}
}

// status stands in for a caller's named string type, such as store.Status.
type status string

func TestNamedTypes(t *testing.T) {
	v := View{Filters: []Filter{IsAny("status", []status{"done", "dropped"}), IsNot("status", status("open"))}}
	c, err := Compile(v, testDefinition())
	if err != nil {
		t.Fatal(err)
	}
	if want := []any{"done", "dropped", "open"}; !reflect.DeepEqual(c.Args, want) {
		t.Errorf("args = %#v, want %#v", c.Args, want)
	}
}

func TestFilterErrorCause(t *testing.T) {
	_, err := Compile(View{Filters: []Filter{Is("status", "done"), Is("priority", "critical")}}, testDefinition())
	var fe *FilterError
	if !errors.As(err, &fe) {
		t.Fatalf("err = %v, want a FilterError cause", err)
	}
	if fe.Index != 1 || fe.Detail != "priority must be urgent or none." {
		t.Errorf("cause = %+v, want index 1 and the detail without its place", fe)
	}
	if _, msg := errs.Public(err); msg != "Filter 2: priority must be urgent or none." {
		t.Errorf("message = %q", msg)
	}
}
