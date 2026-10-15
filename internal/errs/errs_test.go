package errs

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestIs(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		target error
		want   bool
	}{
		{name: "matches its own code", err: New(CodeNotFound, "Issue 9 does not exist."), target: NotFound, want: true},
		{name: "matches through fmt.Errorf", err: fmt.Errorf("could not get issue, %w", New(CodeNotFound, "x")), target: NotFound, want: true},
		{name: "field error is invalid", err: Field("title", "Title is required."), target: Invalid, want: true},
		{name: "unexpected is internal", err: Unexpected(errors.New("disk full")), target: Internal, want: true},
		{name: "different code does not match", err: New(CodeConflict, "x"), target: NotFound, want: false},
		{name: "foreign error does not match", err: errors.New("boom"), target: NotFound, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := errors.Is(tt.err, tt.target); got != tt.want {
				t.Errorf("errors.Is() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAsReachesCause(t *testing.T) {
	cause := errors.New("disk full")
	err := fmt.Errorf("could not update issue, %w", Unexpected(cause))

	var e *Error
	if !errors.As(err, &e) {
		t.Fatal("errors.As() found no *Error")
	}
	if !errors.Is(err, cause) {
		t.Error("errors.Is() did not reach the cause")
	}
}

func TestCodeAndField(t *testing.T) {
	tests := []struct {
		name      string
		err       error
		wantCode  string
		wantField string
	}{
		{name: "safe error", err: New(CodeConflict, "x"), wantCode: CodeConflict},
		{name: "field error through a wrap", err: fmt.Errorf("could not x, %w", Field("title", "Title is required.")), wantCode: CodeInvalid, wantField: "title"},
		{name: "unexpected error", err: Unexpected(errors.New("disk full")), wantCode: CodeInternal},
		{name: "foreign error is internal", err: errors.New("boom"), wantCode: CodeInternal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CodeOf(tt.err); got != tt.wantCode {
				t.Errorf("CodeOf() = %q, want %q", got, tt.wantCode)
			}
			if got := FieldOf(tt.err); got != tt.wantField {
				t.Errorf("FieldOf() = %q, want %q", got, tt.wantField)
			}
		})
	}
}

func TestPublic(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode string
		wantMsg  string
	}{
		{name: "safe error shows its message", err: New(CodeNotFound, "Issue 9 does not exist."), wantCode: CodeNotFound, wantMsg: "Issue 9 does not exist."},
		{name: "safe error through a wrap", err: fmt.Errorf("could not x, %w", Field("title", "Title is required.")), wantCode: CodeInvalid, wantMsg: "Title is required."},
		{name: "wrapped cause stays hidden", err: Wrap(errors.New("UNIQUE constraint failed: projects.name"), CodeConflict, "A project with that name exists."), wantCode: CodeConflict, wantMsg: "A project with that name exists."},
		{name: "unexpected error is generic", err: Unexpected(errors.New("open /Users/x/todos.db: permission denied")), wantCode: CodeInternal, wantMsg: InternalMessage},
		{name: "foreign error is generic", err: errors.New("SELECT * FROM issues"), wantCode: CodeInternal, wantMsg: InternalMessage},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, msg := Public(tt.err)
			if code != tt.wantCode || msg != tt.wantMsg {
				t.Errorf("Public() = %q, %q, want %q, %q", code, msg, tt.wantCode, tt.wantMsg)
			}
		})
	}
}

func TestLogValue(t *testing.T) {
	var buf bytes.Buffer
	l := slog.New(slog.NewJSONHandler(&buf, nil))
	err := Unexpected(errors.New("database is locked"), slog.String("op", "update_issue"), slog.Int64("issue", 4))

	l.Error("update failed", "err", err)

	var line struct {
		Err map[string]any `json:"err"`
	}
	if jerr := json.Unmarshal(buf.Bytes(), &line); jerr != nil {
		t.Fatalf("log line is not JSON: %v: %s", jerr, buf.String())
	}
	want := map[string]any{"code": "internal", "op": "update_issue", "issue": float64(4), "cause": "database is locked"}
	for k, v := range want {
		if line.Err[k] != v {
			t.Errorf("err.%s = %v, want %v (line %s)", k, line.Err[k], v, strings.TrimSpace(buf.String()))
		}
	}
}
