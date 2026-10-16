package cli

import (
	"strings"
	"testing"
)

func TestPlainMessages(t *testing.T) {
	tests := []struct {
		name     string
		argv     []string
		wantCode int
		want     string
	}{
		{name: "bad number in a flag", argv: []string{"list", "--per-page", "x"}, wantCode: 2, want: "todos: --per-page must be a whole number; see todos --help\n"},
		{name: "bad number in an id flag", argv: []string{"add", "x", "--parent", "abc"}, wantCode: 2, want: "--parent must be a whole number"},
		{name: "bad bool in a flag", argv: []string{"list", "--all=maybe"}, wantCode: 2, want: "--all must be true or false"},
		{name: "empty view", argv: []string{"list", "--view", ""}, wantCode: 2, want: "todos: --view is empty; see todos --help\n"},
		{name: "view not JSON", argv: []string{"list", "--view", "{"}, wantCode: 2, want: "--view is not valid JSON at byte 2"},
		{name: "view key of the wrong type", argv: []string{"list", "--view", `{"search":5}`}, wantCode: 2, want: `--view: "search" must be a string`},
		{name: "page size from a flag", argv: []string{"list", "--per-page", "-1"}, wantCode: 1, want: "todos: --per-page must be 0, for every match, or more.\n"},
		{name: "page from a flag", argv: []string{"project", "list", "--page", "-1"}, wantCode: 1, want: "todos: --page must be 1 or more.\n"},
		{name: "page size from a view keeps its key", argv: []string{"list", "--view", `{"perPage":-1}`}, wantCode: 1, want: "todos: perPage must be"},
		{name: "sort without a field", argv: []string{"list", "--sort", ""}, wantCode: 2, want: "--sort needs a field"},
		{name: "empty project", argv: []string{"list", "--project", ""}, wantCode: 1, want: "todos: --project takes a project id or name.\n"},
		{name: "extra argument", argv: []string{"list", "extra"}, wantCode: 2, want: "todos: list takes no arguments; see todos --help\n"},
		{name: "extra argument to a subcommand", argv: []string{"project", "list", "extra"}, wantCode: 2, want: "project list takes no arguments"},
		{name: "missing argument", argv: []string{"show"}, wantCode: 2, want: "todos: show takes <id>; see todos --help\n"},
		{name: "missing label", argv: []string{"label", "1"}, wantCode: 2, want: "label takes <id> <label>..."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newDB(t)
			r := run(t, tt.argv...)
			if r.code != tt.wantCode || !strings.Contains(r.stderr, tt.want) {
				t.Errorf("exit %d stderr %q; want %d and %q", r.code, r.stderr, tt.wantCode, tt.want)
			}
			for _, internal := range []string{"strconv", "EOF", "arg(s)", "for \"todos", "jsontext", "query.", "project_id"} {
				if strings.Contains(r.stderr, internal) {
					t.Errorf("stderr %q shows %q", r.stderr, internal)
				}
			}
		})
	}

	t.Run("page size from a flag as JSON names the flag", func(t *testing.T) {
		newDB(t)
		r := run(t, "list", "--per-page", "-1", "--json")
		if !strings.Contains(r.stderr, `"field":"per-page"`) {
			t.Errorf("stderr = %q", r.stderr)
		}
	})
}

func TestRelateFlags(t *testing.T) {
	tests := []struct {
		name     string
		argv     []string
		wantCode int
		want     string
	}{
		{name: "kind flag twice", argv: []string{"relate", "1", "--related", "2", "--related", "3"}, wantCode: 2, want: "--related is given more than once"},
		{name: "kind flag twice with =", argv: []string{"relate", "1", "--blocks=2", "--blocks", "3"}, wantCode: 2, want: "--blocks is given more than once"},
		{name: "id zero in a kind flag", argv: []string{"relate", "1", "--blocks", "0"}, wantCode: 2, want: `"0" is not an issue id`},
		{name: "negative id in a kind flag", argv: []string{"relate", "1", "--blocked-by", "-3"}, wantCode: 2, want: `"-3" is not an issue id`},
		{name: "two kinds", argv: []string{"relate", "1", "--blocks", "2", "--related", "3"}, wantCode: 2, want: "exactly one of"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newDB(t)
			for range 3 {
				mustRun(t, "add", "x")
			}
			r := run(t, tt.argv...)
			if r.code != tt.wantCode || !strings.Contains(r.stderr, tt.want) {
				t.Errorf("exit %d stderr %q; want %d and %q", r.code, r.stderr, tt.wantCode, tt.want)
			}
			if got := listJSON(t); len(got[0].BlockedBy)+len(got[1].BlockedBy)+len(got[2].BlockedBy) != 0 {
				t.Errorf("a relation was added")
			}
		})
	}

	t.Run("help names the direction", func(t *testing.T) {
		out := mustRun(t, "relate", "--help").stdout
		for _, w := range []string{"--blocks <id>", "this issue blocks <id>", "this issue is blocked by <id>", "dropped unless it is closed"} {
			if !strings.Contains(out, w) {
				t.Errorf("help lacks %q:\n%s", w, out)
			}
		}
	})
}

func TestSnoozedIssuesInAProject(t *testing.T) {
	newDB(t)
	mustRun(t, "project", "add", "Billing")
	mustRun(t, "add", "now", "--project", "billing")
	mustRun(t, "add", "later", "--project", "billing", "--snooze", "2099-01-01")

	out := mustRun(t, "project", "show", "billing").stdout
	if !strings.Contains(out, "now") || !strings.Contains(out, "later") || !strings.Contains(out, "snoozed until 2099-01-01") {
		t.Errorf("project show:\n%s", out)
	}
	got := decode[struct {
		OpenIssues int        `json:"open_issues"`
		Issues     []issueOut `json:"issues"`
	}](t, mustRun(t, "project", "show", "billing", "--json").stdout)
	if got.OpenIssues != 2 || len(got.Issues) != 2 || got.Issues[1].SnoozedUntil != "2099-01-01" {
		t.Errorf("project show JSON: %d open, issues %+v", got.OpenIssues, got.Issues)
	}
}
