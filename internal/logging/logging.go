// Package logging builds the slog logger and carries it through a context.
package logging

import (
	"context"
	"io"
	"log/slog"
	"os"
)

type ctxLogger struct{}

// FromEnv builds a logger on stderr in the format named by TODOS_LOG_FORMAT.
// Logs never go to stdout because stdout carries the MCP protocol.
func FromEnv() *slog.Logger {
	return New(os.Stderr, os.Getenv("TODOS_LOG_FORMAT"))
}

// New returns a JSON logger when format is "json", otherwise a text logger.
func New(w io.Writer, format string) *slog.Logger {
	if format == "json" {
		return slog.New(slog.NewJSONHandler(w, nil))
	}
	return slog.New(slog.NewTextHandler(w, nil))
}

// ContextWithLogger returns a copy of ctx carrying l.
func ContextWithLogger(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, ctxLogger{}, l)
}

// LoggerFromContext returns the logger in ctx, or slog.Default() if there is none.
func LoggerFromContext(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(ctxLogger{}).(*slog.Logger); ok {
		return l
	}
	return slog.Default()
}
