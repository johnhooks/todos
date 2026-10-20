// Package errs is the error type every layer shares: a code callers branch on,
// a message safe to show a user, and detail that only ever goes to logs.
package errs

import (
	"errors"
	"log/slog"
)

// InternalMessage is what a user sees for any error that is not safe to show.
const InternalMessage = "Something went wrong."

type Error struct {
	Code  Code
	Msg   string // shown to a user; set only when Safe
	Safe  bool
	Field string // the input that led to the error
	Attrs []slog.Attr
	Err   error // the cause; never shown to a user
}

// New returns a safe error with no cause.
func New(code Code, msg string) *Error {
	return &Error{Code: code, Msg: msg, Safe: true}
}

// Wrap returns a safe error whose cause is err.
func Wrap(err error, code Code, msg string) *Error {
	return &Error{Code: code, Msg: msg, Safe: true, Err: err}
}

// NewField returns a safe error naming the input that led to it.
func NewField(code Code, field, msg string) *Error {
	return &Error{Code: code, Msg: msg, Safe: true, Field: field}
}

// Field returns a safe invalid-input error naming the field at fault.
func Field(field, msg string) *Error {
	return NewField(Invalid, field, msg)
}

// Unexpected returns an unsafe internal error; attrs carry the detail for logs.
func Unexpected(err error, attrs ...slog.Attr) *Error {
	return &Error{Code: Internal, Err: err, Attrs: attrs}
}

func (e *Error) Error() string {
	if e.Safe {
		return e.Msg
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return string(e.Code)
}

func (e *Error) Unwrap() error { return e.Err }

// Is matches its own code, so errors.Is(err, errs.IssueNotFound) works.
func (e *Error) Is(target error) bool {
	c, ok := target.(Code)
	return ok && c == e.Code
}

// LogValue gives a log line everything a user does not see.
func (e *Error) LogValue() slog.Value {
	attrs := []slog.Attr{slog.String("code", string(e.Code))}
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
func CodeOf(err error) Code {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return Internal
}

// FieldOf returns the field an error names, or "".
func FieldOf(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Field
	}
	return ""
}

// Public returns the code and message an API, page or MCP tool may show.
// Anything unsafe, or not made by this package, becomes a generic internal error.
func Public(err error) (code Code, msg string) {
	var e *Error
	if errors.As(err, &e) && e.Safe {
		return e.Code, e.Msg
	}
	return Internal, InternalMessage
}
