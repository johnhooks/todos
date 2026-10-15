package query

import (
	"encoding/json"
	"errors"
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
			"project_id": {Kind: ID, Ops: []Operator{OpIs, OpIsNot, OpIsAny}, Nullable: true, Column: "i.project_id"},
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
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"search":"rebase","filters":[{"field":"status","operator":"isAny","value":["done"]}],"sort":{"field":"due_on","direction":"desc"},"page":2,"perPage":20}`
	if string(b) != want {
		t.Fatalf("JSON = %s\nwant   %s", b, want)
	}
	var back View
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	again, _ := json.Marshal(back)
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
		{name: "id from a digit string", field: Field{Kind: ID}, in: "4", want: int64(4)},
		{name: "id from int64", field: Field{Kind: ID}, in: int64(4), want: int64(4)},
		{name: "id fraction", field: Field{Kind: ID}, in: 4.5, wantBad: true},
		{name: "id zero", field: Field{Kind: ID}, in: 0, wantBad: true},
		{name: "id negative", field: Field{Kind: ID}, in: "-3", wantBad: true},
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
		{name: "negative perPage", view: View{PerPage: -1}, wantField: "perPage"},
		{name: "negative page", view: View{Page: -1}, wantField: "page"},
		{name: "search where not allowed", view: View{Search: "x"}, noSearch: true, wantField: "search"},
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
			name:      "isNot matches empty",
			view:      View{Filters: []Filter{IsNot("project_id", 3.0)}},
			wantWhere: "(i.project_id IS NULL OR i.project_id != ?) AND i.status IN (?, ?)",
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
			wantWhere: "labels(isAll) AND i.status IN (?, ?)",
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
			if c.Limit != tt.wantLimit || c.Offset != tt.wantOffset {
				t.Errorf("limit %d offset %d, want %d and %d", c.Limit, c.Offset, tt.wantLimit, tt.wantOffset)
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

func TestDefaultsShown(t *testing.T) {
	c, err := Compile(View{}, testDefinition())
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(c.View)
	want := `{"filters":[{"field":"status","operator":"isAny","value":["open","waiting"]}],"sort":{"field":"priority","direction":"asc"},"page":1}`
	if string(b) != want {
		t.Errorf("applied view = %s\nwant           %s", b, want)
	}
}

func TestNoValueInSQL(t *testing.T) {
	evil := "x'); DROP TABLE issues; --"
	v := View{
		Search: evil,
		Filters: []Filter{
			IsAny("labels", []string{evil}),
			Is("project_id", "7"),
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
		{name: "everything on one page, none", total: 0, perPage: 0, wantPages: 0},
		{name: "everything on one page", total: 45, perPage: 0, wantPages: 1},
		{name: "exact", total: 40, perPage: 20, wantPages: 2},
		{name: "partial last", total: 45, perPage: 20, wantPages: 3},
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
	c, err := Compile(View{Page: 2}, testDefinition())
	if err != nil {
		t.Fatal(err)
	}
	if !c.Skip() {
		t.Error("page 2 with no limit should skip the query")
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
