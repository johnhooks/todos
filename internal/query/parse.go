package query

import (
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"todos/internal/errs"
)

// keepNumbers decodes a number in a filter value as json.Number, so decode
// can tell it from a string and an id keeps every digit.
var keepNumbers = jsonv2.UnmarshalFromFunc(func(dec *jsontext.Decoder, v *any) error {
	if dec.PeekKind() != '0' {
		return errors.ErrUnsupported
	}
	tok, err := dec.ReadToken()
	if err != nil {
		return err
	}
	*v = json.Number(tok.String())
	return nil
})

// ParseView reads a view from JSON. Keys must match exactly and appear once
// in their object, so a typo or a second value is refused rather than
// silently widening the list. A rejection is invalid and names the key.
func ParseView(data []byte) (View, error) {
	if len(strings.TrimSpace(string(data))) == 0 {
		return View{}, errs.Field("view", "The view is empty.")
	}
	var v View
	err := jsonv2.Unmarshal(data, &v, jsonv2.RejectUnknownMembers(true), jsonv2.WithUnmarshalers(keepNumbers))
	if err == nil {
		return v, zeroPerPage(data, v)
	}
	var sem *jsonv2.SemanticError
	var syn *jsontext.SyntacticError
	switch {
	case errors.As(err, &syn) && errors.Is(err, jsontext.ErrDuplicateName):
		return View{}, errs.Field(keyPath(syn.JSONPointer), fmt.Sprintf("The view gives %q more than once.", pointerPath(syn.JSONPointer)))
	case errors.As(err, &syn):
		return View{}, errs.Field("view", fmt.Sprintf("The view is not valid JSON at byte %d.", syn.ByteOffset+1))
	case errors.As(err, &sem) && errors.Is(err, jsonv2.ErrUnknownName):
		return View{}, errs.Field(keyPath(sem.JSONPointer), fmt.Sprintf("%q is not a view key; keys are matched with their case.", pointerPath(sem.JSONPointer)))
	case errors.As(err, &sem):
		key := keyPath(sem.JSONPointer)
		if key == "" {
			return View{}, errs.Field("view", "The view must be a JSON object.")
		}
		return View{}, errs.Field(key, fmt.Sprintf("%q in the view must be %s.", key, kindName(sem.GoType)))
	}
	return View{}, errs.Field("view", "The view is not valid JSON.")
}

// zeroPerPage refuses a per_page written as 0. A View holds 0 for a page size
// left out too, which is the default, so only the JSON tells them apart.
func zeroPerPage(data []byte, v View) error {
	if v.PerPage != 0 {
		return nil
	}
	var given struct {
		PerPage *int `json:"per_page"`
	}
	if err := jsonv2.Unmarshal(data, &given); err == nil && given.PerPage != nil {
		return errs.Field("per_page", perPageRule)
	}
	return nil
}

// keyPath writes a JSON pointer as /filters/0/field becomes filters[0].field.
// An empty key at the top has no path, so the view itself is named.
func keyPath(p jsontext.Pointer) string {
	if path := pointerPath(p); path != "" {
		return path
	}
	return "view"
}

func pointerPath(p jsontext.Pointer) string {
	var b strings.Builder
	for tok := range p.Tokens() {
		if _, err := strconv.Atoi(tok); err == nil && b.Len() > 0 {
			b.WriteString("[" + tok + "]")
			continue
		}
		if b.Len() > 0 {
			b.WriteByte('.')
		}
		b.WriteString(tok)
	}
	return b.String()
}

// kindName says in plain words what a view key holds, without the Go type.
func kindName(t reflect.Type) string {
	if t == nil {
		return "another type"
	}
	switch t.Kind() {
	case reflect.String:
		return "a string"
	case reflect.Int, reflect.Int64:
		return "a whole number"
	case reflect.Slice:
		return "a list"
	case reflect.Struct, reflect.Pointer:
		return "an object"
	}
	return "another type"
}
