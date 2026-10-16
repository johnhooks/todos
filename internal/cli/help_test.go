package cli

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"todos/internal/logging"
)

// TestHelpLeavesNothing runs each help and version form with the real log
// opened beside a database in a directory that does not exist.
func TestHelpLeavesNothing(t *testing.T) {
	tests := []struct {
		name     string
		argv     []string
		wantCode int
	}{
		{name: "help flag", argv: []string{"add", "--help"}},
		{name: "help command", argv: []string{"help", "list"}},
		{name: "help for a subcommand", argv: []string{"help", "project", "add"}},
		{name: "root help", argv: []string{"--help"}},
		{name: "no command", argv: nil},
		{name: "version", argv: []string{"--version"}},
		{name: "help for an unknown command", argv: []string{"help", "finish"}, wantCode: 2},
		{name: "unknown command with --help", argv: []string{"finish", "--help"}, wantCode: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "absent")
			path := filepath.Join(dir, "todos.db")
			t.Setenv("TODOS_DB", path)
			logger, closer := logging.Open(path)
			r := runWith(t, logging.ContextWithLogger(context.Background(), logger), "", time.Now, tt.argv...)
			closer.Close()
			if r.code != tt.wantCode {
				t.Fatalf("exit = %d, want %d; stderr %s", r.code, tt.wantCode, r.stderr)
			}
			if _, err := os.Stat(dir); err == nil {
				t.Error("the directory was created")
			}
		})
	}
}

func TestHelpNotLogged(t *testing.T) {
	newDB(t)
	var buf bytes.Buffer
	ctx := logging.ContextWithLogger(context.Background(), logging.New(&buf, slog.LevelDebug))
	for _, argv := range [][]string{{"--version"}, {"add", "--help"}, {"help", "list"}, {}, {"help", "finish"}, {"finish", "--help"}} {
		runWith(t, ctx, "", time.Now, argv...)
	}
	if buf.Len() != 0 {
		t.Errorf("log = %s, want nothing", buf.String())
	}
	runWith(t, ctx, "", time.Now, "list")
	if !strings.Contains(buf.String(), `"command":"list"`) {
		t.Errorf("log = %s, want the list command", buf.String())
	}
}

func TestHelpForAnUnknownCommand(t *testing.T) {
	tests := []struct {
		name       string
		argv       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{name: "help finish", argv: []string{"help", "finish"}, wantCode: 2, wantStderr: `unknown command "finish"`},
		{name: "finish --help", argv: []string{"finish", "--help"}, wantCode: 2, wantStderr: `unknown command "finish"`},
		{name: "unknown project subcommand", argv: []string{"project", "nope", "--help"}, wantCode: 2, wantStderr: `unknown command "nope"`},
		{name: "unknown help topic as JSON", argv: []string{"help", "finish", "--json"}, wantCode: 2, wantStderr: `"code":"usage"`},
		{name: "help list", argv: []string{"help", "list"}, wantStdout: "List issues"},
		{name: "list --help", argv: []string{"list", "--help"}, wantStdout: "List issues"},
		{name: "project --help", argv: []string{"project", "--help"}, wantStdout: "Available Commands"},
		{name: "help for a subcommand", argv: []string{"help", "project", "add"}, wantStdout: "project add"},
		{name: "help for a command with an id", argv: []string{"show", "4", "--help"}, wantStdout: "show <id>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newDB(t)
			r := run(t, tt.argv...)
			if r.code != tt.wantCode || !strings.Contains(r.stdout, tt.wantStdout) || !strings.Contains(r.stderr, tt.wantStderr) {
				t.Errorf("exit %d stdout %q stderr %q; want %d, %q and %q", r.code, r.stdout, r.stderr, tt.wantCode, tt.wantStdout, tt.wantStderr)
			}
		})
	}
}
