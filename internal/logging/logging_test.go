package logging

import (
	"bytes"
	"context"
	jsonv2 "encoding/json/v2"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOpenLocation(t *testing.T) {
	t.Setenv("TODOS_LOG_LEVEL", "")
	dir := filepath.Join(t.TempDir(), "scratch")
	var stderr bytes.Buffer
	l, c := open(filepath.Join(dir, "other.db"), &stderr)
	l.Info("issue added", "issue", 4)
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, "todos.log")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("log file not created: %v", err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("mode = %o, want 600", mode)
	}
	lines := readLines(t, path)
	if len(lines) != 1 {
		t.Fatalf("got %d lines, want 1: %v", len(lines), lines)
	}
	for _, k := range []string{"time", "level", "msg"} {
		if _, ok := lines[0][k]; !ok {
			t.Errorf("entry has no %q: %v", k, lines[0])
		}
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q, want nothing", stderr.String())
	}
}

func TestTimeIsUTC(t *testing.T) {
	// The record carries its own zone: time.Local may already be UTC, and
	// setting TZ once it is loaded changes nothing.
	at := time.Date(2026, 10, 15, 9, 0, 0, 0, time.FixedZone("MST", -7*3600))
	var buf bytes.Buffer
	if err := New(&buf, slog.LevelInfo).Handler().Handle(context.Background(), slog.NewRecord(at, slog.LevelInfo, "x", 0)); err != nil {
		t.Fatal(err)
	}
	var line struct {
		Time string `json:"time"`
	}
	if err := jsonv2.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatal(err)
	}
	if line.Time != "2026-10-15T16:00:00Z" {
		t.Errorf("time = %q, want 2026-10-15T16:00:00Z", line.Time)
	}
}

func TestLevel(t *testing.T) {
	tests := []struct {
		name     string
		env      string
		want     slog.Level
		wantWarn bool
	}{
		{name: "unset", env: "", want: slog.LevelInfo},
		{name: "debug", env: "debug", want: slog.LevelDebug},
		{name: "info", env: "info", want: slog.LevelInfo},
		{name: "warn", env: "warn", want: slog.LevelWarn},
		{name: "error", env: "error", want: slog.LevelError},
		{name: "unknown", env: "verbose", want: slog.LevelInfo, wantWarn: true},
		{name: "offset", env: "info+2", want: slog.LevelInfo, wantWarn: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TODOS_LOG_LEVEL", tt.env)
			dbPath := filepath.Join(t.TempDir(), "todos.db")
			l, c := open(dbPath, &bytes.Buffer{})
			defer c.Close()
			ctx := context.Background()
			if !l.Enabled(ctx, tt.want) || (tt.want > slog.LevelDebug && l.Enabled(ctx, tt.want-4)) {
				t.Errorf("logger is not at level %v", tt.want)
			}

			lines := readLines(t, filepath.Join(filepath.Dir(dbPath), "todos.log"))
			warned := len(lines) == 1 && lines[0]["level"] == "WARN" && lines[0]["TODOS_LOG_LEVEL"] == tt.env
			if warned != tt.wantWarn || (!tt.wantWarn && len(lines) != 0) {
				t.Errorf("lines = %v, want warning %v", lines, tt.wantWarn)
			}
		})
	}
}

func TestRotation(t *testing.T) {
	tests := []struct {
		name        string
		size        int
		wantRotated bool
	}{
		{name: "large log", size: 11 << 20, wantRotated: true},
		{name: "at the limit", size: maxSize, wantRotated: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TODOS_LOG_LEVEL", "")
			dir := t.TempDir()
			path := filepath.Join(dir, "todos.log")
			if err := os.WriteFile(path, bytes.Repeat([]byte("x"), tt.size), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path+".1", []byte("older"), 0o600); err != nil {
				t.Fatal(err)
			}

			l, c := open(filepath.Join(dir, "todos.db"), &bytes.Buffer{})
			l.Info("first entry")
			c.Close()

			cur, old := fileSize(t, path), fileSize(t, path+".1")
			if tt.wantRotated && (len(readLines(t, path)) != 1 || old != int64(tt.size)) {
				t.Errorf("todos.log = %d bytes, todos.log.1 = %d, want one entry and %d", cur, old, tt.size)
			}
			if !tt.wantRotated && (cur <= int64(tt.size) || old != int64(len("older"))) {
				t.Errorf("todos.log = %d bytes, todos.log.1 = %d, want the entry appended and the old log unchanged", cur, old)
			}
		})
	}
}

func TestUnwritableDirectory(t *testing.T) {
	t.Setenv("TODOS_LOG_LEVEL", "")
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o700) })

	var stderr bytes.Buffer
	l, c := open(filepath.Join(dir, "todos.db"), &stderr)
	l.Info("issue added", "issue", 4)
	if err := c.Close(); err != nil {
		t.Errorf("Close() error = %v", err)
	}

	var lines []map[string]any
	for _, s := range strings.Split(strings.TrimSpace(stderr.String()), "\n") {
		var line map[string]any
		if err := jsonv2.Unmarshal([]byte(s), &line); err != nil {
			t.Fatalf("stderr line is not JSON: %q", s)
		}
		lines = append(lines, line)
	}
	if len(lines) != 2 || lines[0]["level"] != "WARN" || lines[1]["msg"] != "issue added" {
		t.Errorf("stderr = %v, want one warning then the entry", lines)
	}
	if _, err := os.Stat(filepath.Join(dir, "todos.log")); err == nil {
		t.Error("todos.log was created in an unwritable directory")
	}
}

func TestNothingLogged(t *testing.T) {
	t.Setenv("TODOS_LOG_LEVEL", "")
	dir := filepath.Join(t.TempDir(), "absent")
	var stderr bytes.Buffer
	l, c := open(filepath.Join(dir, "todos.db"), &stderr)
	l.Debug("below the level")
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("directory exists after a run that logged nothing: %v", err)
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q", stderr.String())
	}
}

// readLines returns the entries in path, none when it does not exist.
func readLines(t *testing.T, path string) []map[string]any {
	t.Helper()
	body, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out []map[string]any
	for _, s := range strings.Split(strings.TrimSpace(string(body)), "\n") {
		if s == "" {
			continue
		}
		var line map[string]any
		if err := jsonv2.Unmarshal([]byte(s), &line); err != nil {
			t.Fatalf("line is not JSON: %q", s)
		}
		out = append(out, line)
	}
	return out
}

func fileSize(t *testing.T, path string) int64 {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Size()
}
