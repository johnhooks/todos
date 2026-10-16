package query

import (
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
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
	var v View
	err := jsonv2.Unmarshal(data, &v, jsonv2.RejectUnknownMembers(true), jsonv2.WithUnmarshalers(keepNumbers))
	if err == nil {
		return v, nil
	}
	var sem *jsonv2.SemanticError
	var syn *jsontext.SyntacticError
	switch {
	case errors.As(err, &syn) && errors.Is(err, jsontext.ErrDuplicateName):
		key := keyPath(syn.JSONPointer)
		return View{}, errs.Field(key, fmt.Sprintf("The view gives %q more than once.", key))
	case errors.As(err, &syn):
		return View{}, errs.Field("view", "The view is not valid JSON: "+strings.TrimPrefix(syn.Error(), "jsontext: "))
	case errors.As(err, &sem) && errors.Is(err, jsonv2.ErrUnknownName):
		key := keyPath(sem.JSONPointer)
		return View{}, errs.Field(key, fmt.Sprintf("%q is not a view key; keys are matched with their case.", key))
	case errors.As(err, &sem):
		key := keyPath(sem.JSONPointer)
		if key == "" {
			return View{}, errs.Field("view", "The view must be a JSON object.")
		}
		return View{}, errs.Field(key, fmt.Sprintf("The view's %q has the wrong type.", key))
	}
	return View{}, errs.Field("view", "The view is not valid JSON.")
}

// keyPath writes a JSON pointer as /filters/0/field becomes filters[0].field.
func keyPath(p jsontext.Pointer) string {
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
