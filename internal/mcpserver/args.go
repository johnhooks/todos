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

	"todos/internal/errs"
)

// read decodes a tool's arguments into v. Unknown keys, a key given twice and
// a value of the wrong type are refused, naming the key, as request bodies and
// views are, so a typo never slips through as a smaller request. Absent
// arguments are an empty object.
func read(args []byte, v any) error {
	trimmed := bytes.TrimSpace(args)
	if len(trimmed) == 0 {
		return nil
	}
	// Unmarshal reads null as nothing given, so it is refused here.
	if string(trimmed) == "null" {
		return errs.Field("arguments", "The arguments must be a JSON object.")
	}
	return argError(jsonv2.Unmarshal(args, v, jsonv2.RejectUnknownMembers(true)))
}

func argError(err error) error {
	if err == nil {
		return nil
	}
	var sem *jsonv2.SemanticError
	var syn *jsontext.SyntacticError
	switch {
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
	}
	return "another type"
}

// issueID checks an id argument: required, and above 0.
func issueID(id *int64) (int64, error) {
	if id == nil {
		return 0, errs.Field("id", "id is required.")
	}
	if *id < 1 {
		return 0, errs.Field("id", "id must be a whole number above 0.")
	}
	return *id, nil
}
