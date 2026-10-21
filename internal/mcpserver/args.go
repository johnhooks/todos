package mcpserver

import (
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"todos/internal/errs"
)

// read decodes a tool's arguments into v. Unknown keys, a key given twice, a
// value of the wrong type and null are refused, naming the key, as request
// bodies and views are, so a typo never slips through as a smaller request.
// Only an optional argument takes null, to clear its field. Absent arguments
// are an empty object.
func read(args []byte, v any) error {
	if len(bytes.TrimSpace(args)) == 0 {
		return nil
	}
	return argError(jsonv2.Unmarshal(args, v, refuseNull, jsonv2.RejectUnknownMembers(true)))
}

var errNull = errors.New("null")

// refuseNull refuses null for any value but an optional one, which reads it
// itself. Without it, null reads as the zero value, as if it were left out.
var refuseNull = jsonv2.WithUnmarshalers(jsonv2.UnmarshalFromFunc(func(dec *jsontext.Decoder, v any) error {
	if _, ok := v.(clearable); ok || dec.PeekKind() != 'n' {
		return errors.ErrUnsupported
	}
	return errNull
}))

func argError(err error) error {
	if err == nil {
		return nil
	}
	var sem *jsonv2.SemanticError
	var syn *jsontext.SyntacticError
	switch {
	case errors.As(err, &sem) && errors.Is(err, errNull):
		key, path := keyOf(sem.JSONPointer)
		if key == "" {
			return errs.Field("arguments", "The arguments must be a JSON object.")
		}
		return errs.Field(key, fmt.Sprintf("%s cannot be null.", path))
	case errors.As(err, &syn) && errors.Is(err, jsontext.ErrDuplicateName):
		key, path := keyOf(syn.JSONPointer)
		return errs.Field(key, fmt.Sprintf("The arguments give %q more than once.", path))
	case errors.As(err, &sem) && errors.Is(err, jsonv2.ErrUnknownName):
		key, _ := keyOf(sem.JSONPointer)
		return errs.Field(key, fmt.Sprintf("%s is not an argument this tool takes.", key))
	case errors.As(err, &sem):
		key, path := keyOf(sem.JSONPointer)
		if key == "" {
			return errs.Field("arguments", "The arguments must be a JSON object.")
		}
		return errs.Field(key, fmt.Sprintf("%s must be %s.", path, kindName(sem.GoType)))
	}
	return errs.Field("arguments", "The arguments are not valid JSON.")
}

// keyOf returns the argument a JSON pointer starts at, and the pointer
// written as a path, such as view.filters[1].
func keyOf(p jsontext.Pointer) (key, path string) {
	var b strings.Builder
	for tok := range p.Tokens() {
		if key == "" {
			key = tok
			b.WriteString(tok)
			continue
		}
		if _, err := strconv.Atoi(tok); err == nil {
			b.WriteString("[" + tok + "]")
			continue
		}
		b.WriteString("." + tok)
	}
	return key, b.String()
}

func kindName(t reflect.Type) string {
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil {
		return "another type"
	}
	switch t.Kind() {
	case reflect.String:
		return "a string"
	case reflect.Int64:
		return "a whole number"
	case reflect.Slice:
		return "a list"
	}
	return "another type"
}

// recordID checks an id argument: required, and above 0.
func recordID(id *int64) (int64, error) {
	if id == nil {
		return 0, errs.Field("id", "id is required.")
	}
	if *id < 1 {
		return 0, errs.Field("id", "id must be a whole number above 0.")
	}
	return *id, nil
}

// readTime checks if_updated_at: required, and an RFC 3339 time. record is
// what it was read from, an issue or a person.
func readTime(v *string, record string) (time.Time, error) {
	if v == nil {
		return time.Time{}, errs.Field("if_updated_at", fmt.Sprintf("if_updated_at is required: the %s's updated_at as last read.", record))
	}
	t, err := time.Parse(time.RFC3339, *v)
	if err != nil {
		return time.Time{}, errs.Field("if_updated_at", "if_updated_at must be the updated_at read, an RFC 3339 time with an offset.")
	}
	return t, nil
}

// optional is an argument that can be absent, null or a value. An update
// needs all three: absent leaves a field alone and null clears it.
type optional[T any] struct {
	Set   bool
	Null  bool
	Value T
}

type clearable interface{ clearable() }

func (*optional[T]) clearable() {}

func (o *optional[T]) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	o.Set = true
	if dec.PeekKind() == 'n' {
		_, err := dec.ReadToken()
		o.Null = true
		return err
	}
	return jsonv2.UnmarshalDecode(dec, &o.Value)
}

// orClear returns a patch field: nil when absent, clear when null, and the
// value otherwise.
func (o optional[T]) orClear(clear T) *T {
	switch {
	case !o.Set:
		return nil
	case o.Null:
		return &clear
	}
	return &o.Value
}
