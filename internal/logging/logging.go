// Package logging opens the log file beside the database and carries the
// logger through a context.
package logging

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

type ctxLogger struct{}

// maxSize is the size above which the log is rotated at open.
const maxSize = 10 << 20

// Open returns a JSON logger appending to todos.log in dbPath's directory, at
// the level named by TODOS_LOG_LEVEL, and the closer for its file. It never
// fails: when the file cannot be opened it logs to stderr, saying why.
func Open(dbPath string) (*slog.Logger, io.Closer) {
	return open(dbPath, os.Stderr)
}

func open(dbPath string, stderr io.Writer) (*slog.Logger, io.Closer) {
	level, unknown := levelFromEnv()
	f, rotateErr, err := openFile(dbPath)
	if err != nil {
		l := New(stderr, level)
		l.Warn("could not open log file, logging to stderr", "err", err.Error())
		warnLevel(l, unknown)
		return l, nopCloser{}
	}
	l := New(f, level)
	if rotateErr != nil {
		l.Warn("could not rotate log file", "err", rotateErr.Error())
	}
	warnLevel(l, unknown)
	return l, f
}

// openFile opens the log for appending, first rotating it when it is over
// maxSize. A failed rotation is reported but does not stop the open.
func openFile(dbPath string) (f *os.File, rotateErr, err error) {
	if dbPath == "" {
		return nil, nil, errors.New("no database path")
	}
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, nil, err
	}
	path := filepath.Join(dir, "todos.log")
	if info, err := os.Stat(path); err == nil && info.Size() > maxSize {
		rotateErr = os.Rename(path, path+".1")
	}
	f, err = os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	return f, rotateErr, err
}

// levelFromEnv returns the level named by TODOS_LOG_LEVEL, and the value
// itself when it names no level.
func levelFromEnv() (slog.Level, string) {
	v := os.Getenv("TODOS_LOG_LEVEL")
	if v == "" {
		return slog.LevelInfo, ""
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(strings.ToLower(v))); err != nil || !named(level) {
		return slog.LevelInfo, v
	}
	return level, ""
}

// named rejects offsets such as "info+2", which UnmarshalText accepts.
func named(l slog.Level) bool {
	switch l {
	case slog.LevelDebug, slog.LevelInfo, slog.LevelWarn, slog.LevelError:
		return true
	}
	return false
}

func warnLevel(l *slog.Logger, unknown string) {
	if unknown != "" {
		l.Warn("unknown log level, using info", "TODOS_LOG_LEVEL", unknown)
	}
}

// New returns a JSON logger on w with times in UTC.
func New(w io.Writer, level slog.Leveler) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				a.Value = slog.TimeValue(a.Value.Time().UTC())
			}
			return a
		},
	}))
}

type nopCloser struct{}

func (nopCloser) Close() error { return nil }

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
