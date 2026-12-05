package errs

import (
	"bytes"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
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
		{name: "matches its own code", err: New(IssueNotFound, "Issue 9 does not exist."), target: IssueNotFound, want: true},
		{name: "matches through fmt.Errorf", err: fmt.Errorf("could not get issue, %w", New(IssueDeleted, "x")), target: IssueDeleted, want: true},
		{name: "different code does not match", err: New(IssueNotDeleted, "x"), target: IssueDeleted, want: false},
		{name: "foreign error does not match", err: errors.New("boom"), target: IssueNotFound, want: false},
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
		wantCode  Code
		wantField string
	}{
		{name: "safe error", err: New(IssueStale, "x"), wantCode: IssueStale},
		{name: "field error through a wrap", err: fmt.Errorf("could not x, %w", Field("title", "Title is required.")), wantCode: Invalid, wantField: "title"},
		{name: "unexpected error", err: Unexpected(errors.New("disk full")), wantCode: Internal},
		{name: "foreign error is internal", err: errors.New("boom"), wantCode: Internal},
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
		wantCode Code
		wantMsg  string
	}{
		{name: "safe error shows its message", err: New(IssueNotFound, "Issue 9 does not exist."), wantCode: IssueNotFound, wantMsg: "Issue 9 does not exist."},
		{name: "safe error through a wrap", err: fmt.Errorf("could not x, %w", Field("title", "Title is required.")), wantCode: Invalid, wantMsg: "Title is required."},
		{name: "wrapped cause stays hidden", err: Wrap(errors.New("UNIQUE constraint failed: projects.name"), ProjectExists, "A project with that name exists."), wantCode: ProjectExists, wantMsg: "A project with that name exists."},
		{name: "unexpected error is generic", err: Unexpected(errors.New("open /Users/x/todos.db: permission denied")), wantCode: Internal, wantMsg: InternalMessage},
		{name: "foreign error is generic", err: errors.New("SELECT * FROM issues"), wantCode: Internal, wantMsg: InternalMessage},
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
	if jerr := jsonv2.Unmarshal(buf.Bytes(), &line); jerr != nil {
		t.Fatalf("log line is not JSON: %v: %s", jerr, buf.String())
	}
	want := map[string]any{"code": "internal", "op": "update_issue", "issue": float64(4), "cause": "database is locked"}
	for k, v := range want {
		if line.Err[k] != v {
			t.Errorf("err.%s = %v, want %v (line %s)", k, line.Err[k], v, strings.TrimSpace(buf.String()))
		}
	}
}

// TestEveryCodeHasAStatus fails when a code is added whose kind has no
// status, which would answer 500. internal is meant to; the others arise
// only outside a request.
func TestEveryCodeHasAStatus(t *testing.T) {
	t.Parallel()
	outside := []Code{Internal, Usage, AddressInUse, UpgradeNeeded}
	for _, code := range Codes {
		if !slices.Contains(outside, code) && Status(code) == http.StatusInternalServerError {
			t.Errorf("%s answers 500", code)
		}
	}
}
