package query

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Kind is the type of a field's values. A filter value arrives from JSON as
// string, float64, bool, nil or []any, and from Go as typed values; each kind
// decodes both.
type Kind int

const (
	Enum     Kind = iota // one of the field's Values
	ID                   // a positive integer
	Bool                 // true or false
	Date                 // YYYY-MM-DD
	DateTime             // a date, meaning that whole local day, or an RFC 3339 time
	Text                 // a non-empty string
)

var booleanValues = [...]bool{true, false}

const dateFormat = "2006-01-02"

// Moment is a decoded DateTime: a whole local day, or an instant, for which
// Start and End are the whole seconds at or before and at or after it, equal
// unless it falls within a second.
type Moment struct {
	Start, End time.Time
	Day        bool
}

// decode returns v as the field's kind: string for Enum, Date and Text,
// int64 for ID, bool for Bool and Moment for DateTime. The message says what
// was wrong, for the caller to place.
func (f Field) decode(v any, loc *time.Location) (any, string) {
	// A Go caller may pass a named string type, such as a status constant.
	// json.Number is one too, and stays a number so it cannot pass as text.
	if _, isNumber := v.(json.Number); !isNumber {
		if rv := reflect.ValueOf(v); rv.Kind() == reflect.String {
			v = rv.String()
		}
	}
	switch f.Kind {
	case ID:
		if id, ok := toID(v); ok {
			return id, ""
		}
		return nil, "must be a positive whole number"
	case Bool:
		if b, ok := v.(bool); ok && slices.Contains(booleanValues[:], b) {
			return b, ""
		}
		return nil, "must be true or false"
	case Enum:
		s, ok := v.(string)
		if ok {
			for _, m := range f.Values {
				if s == m {
					return s, ""
				}
			}
		}
		return nil, "must be " + orList(f.Values)
	case Text:
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s), ""
		}
		return nil, "must be a non-empty string"
	case Date:
		if s, ok := v.(string); ok {
			if _, err := time.Parse(dateFormat, s); err == nil {
				return s, ""
			}
		}
		return nil, "must be a date in YYYY-MM-DD form"
	case DateTime:
		if s, ok := v.(string); ok {
			if d, err := time.ParseInLocation(dateFormat, s, loc); err == nil {
				return Moment{Start: d, End: d.AddDate(0, 0, 1), Day: true}, ""
			}
			if t, err := time.Parse(time.RFC3339, s); err == nil {
				// Stored times are whole seconds, so an instant within a
				// second keeps the seconds on either side of it.
				whole := t.Truncate(time.Second)
				if whole.Equal(t) {
					return Moment{Start: t, End: t}, ""
				}
				return Moment{Start: whole, End: whole.Add(time.Second)}, ""
			}
		}
		return nil, "must be a date in YYYY-MM-DD form or an RFC 3339 time"
	}
	return nil, "has an unknown kind"
}

// ToID returns a filter value as an id, for callers that act on one before
// the query runs, such as checking that it exists.
func ToID(v any) (int64, bool) { return toID(v) }

func toID(v any) (int64, bool) {
	var n int64
	switch x := v.(type) {
	case int:
		n = int64(x)
	case int64:
		n = x
	case float64:
		if x != math.Trunc(x) || x >= math.MaxInt64 {
			return 0, false
		}
		n = int64(x)
	case json.Number:
		i, err := x.Int64()
		if err != nil {
			return 0, false
		}
		n = i
	default:
		return 0, false
	}
	return n, n > 0
}

// toList accepts a JSON array or a Go slice of the value types.
func toList(v any) ([]any, bool) {
	switch x := v.(type) {
	case []any:
		return x, true
	case []string:
		return each(x), true
	case []int64:
		return each(x), true
	case []int:
		return each(x), true
	case []bool:
		return each(x), true
	}
	// Slices of named types, such as []store.Status.
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice {
		return nil, false
	}
	out := make([]any, rv.Len())
	for i := range out {
		out[i] = rv.Index(i).Interface()
	}
	return out, true
}

func each[T any](xs []T) []any {
	out := make([]any, len(xs))
	for i, x := range xs {
		out[i] = x
	}
	return out
}

func orList(vs []string) string {
	switch len(vs) {
	case 0:
		return "nothing"
	case 1:
		return vs[0]
	}
	return strings.Join(vs[:len(vs)-1], ", ") + " or " + vs[len(vs)-1]
}

func quote(v any) string {
	if s, ok := v.(string); ok {
		return strconv.Quote(s)
	}
	return fmt.Sprint(v)
}
