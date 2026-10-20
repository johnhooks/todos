package cli

import (
	"encoding/json/jsontext"
	"strings"
	"testing"

	"todos/internal/errs"
)

// oneJSONObject fails unless s is exactly one JSON object on one line.
func oneJSONObject(t *testing.T, s string) map[string]jsontext.Value {
	t.Helper()
	if strings.Count(s, "\n") != 1 || !strings.HasSuffix(s, "\n") {
		t.Fatalf("stderr is not one line: %q", s)
	}
	return decode[map[string]jsontext.Value](t, s)
}

func TestJSONAnywhere(t *testing.T) {
	tests := []struct {
		name     string
		argv     []string
		wantCode int
		wantMsg  string
	}{
		{name: "flag error before --json", argv: []string{"list", "--bogus", "--json"}, wantCode: 2, wantMsg: "--bogus"},
		{name: "bad number before --json", argv: []string{"list", "--per-page", "x", "--json"}, wantCode: 2, wantMsg: "--per-page"},
		{name: "bad relate id before --json", argv: []string{"relate", "1", "--blocks", "abc", "--json"}, wantCode: 2, wantMsg: `"abc" is not an issue id`},
		{name: "--json=true", argv: []string{"list", "--bogus", "--json=true"}, wantCode: 2, wantMsg: "--bogus"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newDB(t)
			r := run(t, tt.argv...)
			if r.code != tt.wantCode {
				t.Fatalf("exit = %d, want %d; stderr %s", r.code, tt.wantCode, r.stderr)
			}
			oneJSONObject(t, r.stderr)
			body := decode[struct {
				Error errorBody `json:"error"`
			}](t, r.stderr)
			if body.Error.Code != "usage" || !strings.Contains(body.Error.Message, tt.wantMsg) {
				t.Errorf("error = %+v, want usage naming %q", body.Error, tt.wantMsg)
			}
		})
	}

	t.Run("after a lone --", func(t *testing.T) {
		newDB(t)
		r := run(t, "add", "--bogus", "--", "--json")
		if r.code != 2 || strings.HasPrefix(r.stderr, "{") {
			t.Errorf("exit %d stderr %q; want a text usage error", r.code, r.stderr)
		}
	})
}

func TestSeveralFailures(t *testing.T) {
	type out struct {
		Error  errorBody   `json:"error"`
		Errors []errorBody `json:"errors"`
	}

	t.Run("several failures as JSON", func(t *testing.T) {
		newDB(t)
		r := run(t, "done", "98", "99", "--json")
		if r.code != 1 || strings.TrimSpace(r.stdout) != "[]" {
			t.Fatalf("exit %d stdout %q; want 1 and []", r.code, r.stdout)
		}
		oneJSONObject(t, r.stderr)
		got := decode[out](t, r.stderr)
		if got.Error.Message != "Issue 98 does not exist." || got.Error.Target != "" {
			t.Errorf("error = %+v, want the failure for 98 without a target", got.Error)
		}
		if len(got.Errors) != 2 || got.Errors[0].Target != "98" || got.Errors[1].Target != "99" ||
			got.Errors[1].Code != "issue_not_found" || got.Errors[1].Message != "Issue 99 does not exist." {
			t.Errorf("errors = %+v, want 98 and 99", got.Errors)
		}
	})

	t.Run("one failure is today's object", func(t *testing.T) {
		newDB(t)
		mustRun(t, "add", "x")
		r := run(t, "done", "1", "98", "--json")
		if r.code != 1 || r.stderr != `{"error":{"code":"issue_not_found","message":"Issue 98 does not exist."}}`+"\n" {
			t.Errorf("exit %d stderr %q", r.code, r.stderr)
		}
		if got := decode[[]issueOut](t, r.stdout); len(got) != 1 || got[0].Status != "done" {
			t.Errorf("stdout = %s, want issue 1 done", r.stdout)
		}
	})

	t.Run("text is a line per failure", func(t *testing.T) {
		newDB(t)
		r := run(t, "done", "98", "99")
		if r.code != 1 || r.stderr != "todos: Issue 98 does not exist.\ntodos: Issue 99 does not exist.\n" {
			t.Errorf("exit %d stderr %q", r.code, r.stderr)
		}
	})

	t.Run("labels name their target", func(t *testing.T) {
		newDB(t)
		mustRun(t, "add", "x")
		got := decode[out](t, run(t, "unlabel", "1", "nope", "gone", "--json").stderr)
		if len(got.Errors) != 2 || got.Errors[0].Target != "nope" || got.Errors[1].Target != "gone" {
			t.Errorf("errors = %+v", got.Errors)
		}
	})

	t.Run("links name their target", func(t *testing.T) {
		newDB(t)
		mustRun(t, "add", "x")
		got := decode[out](t, run(t, "link", "1", "see the thing", "also not", "--json").stderr)
		if len(got.Errors) != 2 || got.Errors[0].Target != "see the thing" || got.Errors[1].Field != "url" {
			t.Errorf("errors = %+v", got.Errors)
		}
	})
}

func TestBadReasonOverSeveralIDs(t *testing.T) {
	newDB(t)
	mustRun(t, "add", "a")
	mustRun(t, "add", "b")
	r := run(t, "done", "1", "2", "--reason", "one\ntwo")
	if r.code != 1 || r.stderr != "todos: Reason must be one line.\n" || r.stdout != "" {
		t.Errorf("exit %d stdout %q stderr %q; want one error", r.code, r.stdout, r.stderr)
	}
	for _, is := range listJSON(t) {
		if is.Status != "open" {
			t.Errorf("issue %d is %s, want open", is.ID, is.Status)
		}
	}
	if n := len(listJSON(t)); n != 2 {
		t.Errorf("%d open issues, want 2", n)
	}
}

// TestNewerDatabase checks that a database from a newer todos is reported as
// such, not as a failure whose details are in the log.
func TestNewerDatabase(t *testing.T) {
	localOnly(t, "the server opens the database before the command runs")
	newDB(t)
	mustRun(t, "add", "x")
	storeRaw(t, "PRAGMA user_version = 999")
	r := run(t, "list", "--json")
	body := decode[struct {
		Error errorBody `json:"error"`
	}](t, r.stderr)
	if r.code != 1 || body.Error.Code != errs.UpgradeNeeded || !strings.Contains(body.Error.Message, "999") || strings.Contains(body.Error.Message, "Details are in") {
		t.Errorf("exit %d stderr %q; want 1, upgrade_needed and no log path", r.code, r.stderr)
	}
}
