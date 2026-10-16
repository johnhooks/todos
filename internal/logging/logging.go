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
	"sync"
)

type ctxLogger struct{}

// maxSize is the size above which the log is rotated when it is opened.
const maxSize = 10 << 20

// Open returns a JSON logger appending to todos.log in dbPath's directory, at
// the level named by TODOS_LOG_LEVEL, and the closer for its file. The file
// and its directory are made on the first entry, so a run that logs nothing,
// such as help, creates nothing. It never fails: when the file cannot be
// opened it logs to stderr, saying why.
func Open(dbPath string) (*slog.Logger, io.Closer) {
	return open(dbPath, os.Stderr)
}

func open(dbPath string, stderr io.Writer) (*slog.Logger, io.Closer) {
	level, unknown := levelFromEnv()
	w := &lazyFile{dbPath: dbPath, stderr: stderr, level: level}
	l := New(w, level)
	warnLevel(l, unknown)
	return l, w
}

// lazyFile opens the log on its first write.
type lazyFile struct {
	dbPath string
	stderr io.Writer
	level  slog.Level

	mu sync.Mutex
	w  io.Writer // nil until the first write
	f  *os.File
}

func (l *lazyFile) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.w == nil {
		l.open()
	}
	return l.w.Write(p)
}

// open picks where entries go. Its warnings are written straight to that
// writer, ahead of the entry that caused the open.
func (l *lazyFile) open() {
	f, rotateErr, err := openFile(l.dbPath)
	if err != nil {
		l.w = l.stderr
		New(l.stderr, l.level).Warn("could not open log file, logging to stderr", "err", err.Error())
		return
	}
	l.f, l.w = f, f
	if rotateErr != nil {
		New(f, l.level).Warn("could not rotate log file", "err", rotateErr.Error())
	}
}

func (l *lazyFile) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f == nil {
		return nil
	}
	return l.f.Close()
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
