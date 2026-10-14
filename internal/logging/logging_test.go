package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name   string
		format string
		check  func(t *testing.T, out string)
	}{
		{
			name:   "json format writes a JSON object",
			format: "json",
			check: func(t *testing.T, out string) {
				var line map[string]any
				if err := json.Unmarshal([]byte(out), &line); err != nil {
					t.Fatalf("output is not JSON: %v: %q", err, out)
				}
				if line["msg"] != "opened" || line["path"] != "/tmp/x.db" {
					t.Errorf("unexpected fields: %v", line)
				}
			},
		},
		{
			name:   "empty format writes text",
			format: "",
			check: func(t *testing.T, out string) {
				if !strings.Contains(out, "msg=opened") || !strings.Contains(out, "path=/tmp/x.db") {
					t.Errorf("unexpected text output: %q", out)
				}
			},
		},
		{
			name:   "unknown format writes text",
			format: "yaml",
			check: func(t *testing.T, out string) {
				if !strings.Contains(out, "msg=opened") {
					t.Errorf("unexpected text output: %q", out)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			New(&buf, tt.format).Info("opened", "path", "/tmp/x.db")
			tt.check(t, buf.String())
		})
	}
}

func TestLoggerFromContext(t *testing.T) {
	custom := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))

	tests := []struct {
		name string
		ctx  context.Context
		want *slog.Logger
	}{
		{name: "bare context returns the default logger", ctx: context.Background(), want: slog.Default()},
		{name: "context logger is returned", ctx: ContextWithLogger(context.Background(), custom), want: custom},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LoggerFromContext(tt.ctx); got != tt.want {
				t.Errorf("LoggerFromContext() = %p, want %p", got, tt.want)
			}
		})
	}
}
