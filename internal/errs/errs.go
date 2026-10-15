// Package errs is the error type every layer shares: a code callers branch on,
// a message safe to show a user, and detail that only ever goes to logs.
package errs

import (
	"errors"
	"log/slog"
)

// Codes. Callers branch on these with errors.Is, never on message text.
const (
	CodeNotFound = "not_found"
	CodeInvalid  = "invalid"
	CodeConflict = "conflict"
	CodeInternal = "internal"
)

// Targets for errors.Is.
var (
	NotFound = &Error{Code: CodeNotFound}
	Invalid  = &Error{Code: CodeInvalid}
	Conflict = &Error{Code: CodeConflict}
	Internal = &Error{Code: CodeInternal}
)

// InternalMessage is what a user sees for any error that is not safe to show.
const InternalMessage = "Something went wrong."

type Error struct {
	Code  string
	Msg   string // shown to a user; set only when Safe
	Safe  bool
	Field string // for invalid input, the field at fault
	Attrs []slog.Attr
	Err   error // the cause; never shown to a user
}

// New returns a safe error with no cause.
func New(code, msg string) *Error {
	return &Error{Code: code, Msg: msg, Safe: true}
}

// Wrap returns a safe error whose cause is err.
func Wrap(err error, code, msg string) *Error {
	return &Error{Code: code, Msg: msg, Safe: true, Err: err}
}

// Field returns a safe invalid-input error naming the field at fault.
func Field(field, msg string) *Error {
	return &Error{Code: CodeInvalid, Msg: msg, Safe: true, Field: field}
}

// Unexpected returns an unsafe internal error; attrs carry the detail for logs.
func Unexpected(err error, attrs ...slog.Attr) *Error {
	return &Error{Code: CodeInternal, Err: err, Attrs: attrs}
}

func (e *Error) Error() string {
	if e.Safe {
		return e.Msg
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Code
}

func (e *Error) Unwrap() error { return e.Err }

// Is matches any *Error with the same code, so errors.Is(err, errs.NotFound) works.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && t.Code == e.Code
}

// LogValue gives a log line everything a user does not see.
func (e *Error) LogValue() slog.Value {
	attrs := []slog.Attr{slog.String("code", e.Code)}
	if e.Msg != "" {
		attrs = append(attrs, slog.String("msg", e.Msg))
	}
	if e.Field != "" {
		attrs = append(attrs, slog.String("field", e.Field))
	}
	attrs = append(attrs, e.Attrs...)
	if e.Err != nil {
		attrs = append(attrs, slog.String("cause", e.Err.Error()))
	}
	return slog.GroupValue(attrs...)
}

// CodeOf returns err's code; an error not made by this package is internal.
func CodeOf(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return CodeInternal
}

// FieldOf returns the field an invalid-input error names, or "".
func FieldOf(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Field
	}
	return ""
}

// Public returns the code and message an API, page or MCP tool may show.
// Anything unsafe, or not made by this package, becomes a generic internal error.
func Public(err error) (code, msg string) {
	var e *Error
	if errors.As(err, &e) && e.Safe {
		return e.Code, e.Msg
	}
	return CodeInternal, InternalMessage
}
