package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"todos/internal/logging"
	"todos/internal/store"
)

type result struct {
	stdout, stderr string
	code           int
}

// newDB points TODOS_DB at a fresh path and returns it.
func newDB(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "todos.db")
	t.Setenv("TODOS_DB", path)
	return path
}

func run(t *testing.T, argv ...string) result {
	t.Helper()
	return runWith(t, context.Background(), "", time.Now, argv...)
}

func runWith(t *testing.T, ctx context.Context, stdin string, now func() time.Time, argv ...string) result {
	t.Helper()
	if logging.LoggerFromContext(ctx) == slog.Default() {
		ctx = logging.ContextWithLogger(ctx, slog.New(slog.DiscardHandler))
	}
	var out, errOut bytes.Buffer
	a := &app{stdin: strings.NewReader(stdin), stdout: &out, stderr: &errOut, now: now}
	code := a.run(ctx, argv, "1.2.3")
	return result{out.String(), errOut.String(), code}
}

// mustRun runs argv and fails the test unless it exits 0.
func mustRun(t *testing.T, argv ...string) result {
	t.Helper()
	r := run(t, argv...)
	if r.code != 0 {
		t.Fatalf("todos %s exited %d: %s", strings.Join(argv, " "), r.code, r.stderr)
	}
	return r
}

// withStore opens the test database directly, for setup the CLI under test
// does not offer yet and for checks such as history.
func withStore(t *testing.T, fn func(ctx context.Context, s *store.Store)) {
	t.Helper()
	ctx := logging.ContextWithLogger(context.Background(), slog.New(slog.DiscardHandler))
	s, err := store.Open(ctx, os.Getenv("TODOS_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	fn(ctx, s)
}

func decode[T any](t *testing.T, s string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("output is not the expected JSON: %v\n%s", err, s)
	}
	return v
}

func addJSON(t *testing.T, argv ...string) issueOut {
	t.Helper()
	return decode[issueOut](t, mustRun(t, append(append([]string{"add"}, argv...), "--json")...).stdout)
}

func listJSON(t *testing.T, argv ...string) []issueOut {
	t.Helper()
	return decode[pageOut[issueOut]](t, mustRun(t, append(append([]string{"list"}, argv...), "--json")...).stdout).Items
}

func titles(issues []issueOut) []string {
	out := make([]string, len(issues))
	for i, is := range issues {
		out[i] = is.Title
	}
	return out
}

func TestRoot(t *testing.T) {
	tests := []struct {
		name       string
		argv       []string
		wantCode   int
		wantStdout []string
		wantStderr []string
	}{
		{name: "help", argv: []string{"--help"}, wantStdout: []string{"add", "list", "show", "edit", "done", "drop", "reopen", "wait", "comment", "label", "unlabel", "labels", "relate", "unrelate", "link", "unlink", "rm", "restore", "purge", "project"}},
		{name: "no command prints help", argv: nil, wantStdout: []string{"Available Commands"}},
		{name: "unknown command", argv: []string{"finish", "4"}, wantCode: 2, wantStderr: []string{`"finish"`}},
		{name: "unknown flag", argv: []string{"list", "--colour"}, wantCode: 2, wantStderr: []string{"--colour"}},
		{name: "extra argument", argv: []string{"show", "4", "5"}, wantCode: 2},
		{name: "version", argv: []string{"--version"}, wantStdout: []string{"1.2.3"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "absent", "todos.db")
			t.Setenv("TODOS_DB", path)
			r := run(t, tt.argv...)
			if r.code != tt.wantCode {
				t.Fatalf("exit = %d, want %d; stderr %s", r.code, tt.wantCode, r.stderr)
			}
			for _, w := range tt.wantStdout {
				if !strings.Contains(r.stdout, w) {
					t.Errorf("stdout lacks %q:\n%s", w, r.stdout)
				}
			}
			for _, w := range tt.wantStderr {
				if !strings.Contains(r.stderr, w) {
					t.Errorf("stderr lacks %q:\n%s", w, r.stderr)
				}
			}
			if _, err := os.Stat(path); err == nil {
				t.Error("the database was created")
			}
		})
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name       string
		json       bool
		argv       []string
		wantCode   int
		wantStderr string
	}{
		{name: "id not a number", argv: []string{"done", "four"}, wantCode: 2, wantStderr: `todos: "four" is not an issue id`},
		{name: "missing issue", argv: []string{"show", "99"}, wantCode: 1, wantStderr: "todos: Issue 99 does not exist.\n"},
		{name: "error as JSON", json: true, argv: []string{"show", "99"}, wantCode: 1,
			wantStderr: `{"error":{"code":"not_found","message":"Issue 99 does not exist."}}` + "\n"},
		{name: "invalid input as JSON names the field", json: true, argv: []string{"add", "x", "-p", "critical"}, wantCode: 1,
			wantStderr: `{"error":{"code":"invalid","message":"Priority must be urgent, high, medium, low or none.","field":"priority"}}` + "\n"},
		{name: "usage error as JSON", json: true, argv: []string{"done", "four"}, wantCode: 2, wantStderr: `"code":"usage"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newDB(t)
			argv := tt.argv
			if tt.json {
				argv = append(argv, "--json")
			}
			r := run(t, argv...)
			if r.code != tt.wantCode || !strings.Contains(r.stderr, tt.wantStderr) {
				t.Errorf("exit %d, stderr %q; want %d and %q", r.code, r.stderr, tt.wantCode, tt.wantStderr)
			}
			if r.stdout != "" {
				t.Errorf("stdout = %q, want nothing", r.stdout)
			}
		})
	}
}

func TestInternalFailure(t *testing.T) {
	// A directory where the database should be cannot be read as one.
	dir := t.TempDir()
	t.Setenv("TODOS_DB", dir)

	r := run(t, "list")
	if r.code != 1 {
		t.Fatalf("exit = %d, want 1", r.code)
	}
	want := "todos: Something went wrong. Details are in " + filepath.Join(filepath.Dir(dir), "todos.log") + ".\n"
	if r.stderr != want {
		t.Errorf("stderr = %q, want %q", r.stderr, want)
	}
}

func TestDates(t *testing.T) {
	a := &app{now: func() time.Time { return time.Date(2026, 10, 14, 23, 30, 0, 0, time.Local) }}
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{name: "empty clears", in: "", want: ""},
		{name: "today", in: "today", want: "2026-10-14"},
		{name: "tomorrow", in: "Tomorrow", want: "2026-10-15"},
		{name: "a date", in: "2026-12-01", want: "2026-12-01"},
		{name: "a weekday", in: "friday", wantErr: true},
		{name: "not a real date", in: "2026-02-30", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := a.parseDate("due", tt.in)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Errorf("parseDate(%q) = %q, %v; want %q, error %v", tt.in, got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestUnreadableDate(t *testing.T) {
	newDB(t)
	r := run(t, "add", "x", "--due", "friday")
	if r.code != 1 || !strings.Contains(r.stderr, "--due") {
		t.Errorf("exit %d, stderr %q; want 1 naming --due", r.code, r.stderr)
	}
	if got := listJSON(t, "--all"); len(got) != 0 {
		t.Errorf("issues = %v, want none", titles(got))
	}
}

func TestSnoozeTomorrow(t *testing.T) {
	newDB(t)
	is := addJSON(t, "x")
	day := func() time.Time { return time.Date(2026, 10, 14, 9, 0, 0, 0, time.Local) }
	r := runWith(t, context.Background(), "", day, "edit", itoa(is.ID), "--snooze", "tomorrow", "--json")
	if got := decode[issueOut](t, r.stdout); got.SnoozedUntil != "2026-10-15" {
		t.Errorf("snoozed until %q, want 2026-10-15", got.SnoozedUntil)
	}
}

func TestProjectByIDOrName(t *testing.T) {
	newDB(t)
	var billing store.Project
	withStore(t, func(ctx context.Context, s *store.Store) {
		// The store folds only ASCII case, so both spellings can exist.
		for _, name := range []string{"Billing", "Équipe", "équipe"} {
			p, err := s.CreateProject(ctx, store.NewProject{Name: name})
			if err != nil {
				t.Fatal(err)
			}
			if name == "Billing" {
				billing = p
			}
		}
	})

	tests := []struct {
		name     string
		ref      string
		want     string
		wantCode int
		wantErr  string
	}{
		{name: "by id", ref: itoa(billing.ID), want: "Billing"},
		{name: "by name in another case", ref: "billing", want: "Billing"},
		{name: "exact name wins", ref: "équipe", want: "équipe"},
		{name: "exact name wins in the other case", ref: "Équipe", want: "Équipe"},
		{name: "ambiguous name", ref: "ÉQUIPE", wantCode: 1, wantErr: `"code":"invalid","message":"Project name \"ÉQUIPE\" matches more than one project`},
		{name: "unknown name", ref: "Nope", wantCode: 1, wantErr: `"code":"not_found","message":"Project \"Nope\" does not exist."`},
		{name: "unknown id", ref: "99", wantCode: 1, wantErr: "99"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := run(t, "add", "Draft plan", "--project", tt.ref, "--json")
			if r.code != tt.wantCode || !strings.Contains(r.stderr, tt.wantErr) {
				t.Fatalf("exit %d, stderr %q; want %d and %q", r.code, r.stderr, tt.wantCode, tt.wantErr)
			}
			if tt.wantCode == 0 {
				if got := decode[issueOut](t, r.stdout); got.Project != tt.want {
					t.Errorf("project = %d %q, want %q", got.ProjectID, got.Project, tt.want)
				}
			}
		})
	}
}

func TestCommandLog(t *testing.T) {
	newDB(t)
	var buf bytes.Buffer
	ctx := logging.ContextWithLogger(context.Background(), logging.New(&buf, slog.LevelDebug))

	runWith(t, ctx, "", time.Now, "add", "Reply on ABC-123", "--owed-to", "Sam")
	runWith(t, ctx, "", time.Now, "done", "four")
	runWith(t, ctx, "", time.Now, "list", "--person", "Sam")

	var commands []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		l := decode[map[string]any](t, line)
		if l["msg"] == "command" {
			commands = append(commands, l)
		}
	}
	want := []struct {
		command string
		code    float64
	}{{"add", 0}, {"done", 2}, {"list", 0}}
	if len(commands) != len(want) {
		t.Fatalf("got %d command lines, want %d: %v", len(commands), len(want), commands)
	}
	for i, w := range want {
		if commands[i]["command"] != w.command || commands[i]["exit_code"] != w.code {
			t.Errorf("line %d = %v, want command %s exit %v", i, commands[i], w.command, w.code)
		}
		if _, ok := commands[i]["duration_ms"]; !ok {
			t.Errorf("line %d has no duration_ms", i)
		}
	}
	for _, v := range []string{"Reply on ABC-123", "Sam", "four"} {
		if strings.Contains(buf.String(), v) {
			t.Errorf("log contains %q", v)
		}
	}
}

func itoa(id int64) string { return strconv.FormatInt(id, 10) }
