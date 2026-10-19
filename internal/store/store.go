// Package store owns the todos database: its schema and every rule about
// issues, projects, labels, links and comments. Other layers go through it.
package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	_ "modernc.org/sqlite"

	"todos/internal/errs"
	"todos/internal/logging"
)

//go:embed migrations/*.sql
var embedded embed.FS

const (
	timeFormat = "2006-01-02T15:04:05Z"
	dateFormat = "2006-01-02"
)

type Store struct {
	db  *sql.DB
	log *slog.Logger
	now func() time.Time
}

// Path returns TODOS_DB, or ~/.local/share/todos/todos.db when it is unset.
func Path() (string, error) {
	if p := os.Getenv("TODOS_DB"); p != "" {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", errs.Unexpected(fmt.Errorf("could not find home directory, %w", err))
	}
	return filepath.Join(home, ".local", "share", "todos", "todos.db"), nil
}

// Open opens the database at path, creating it and upgrading its schema. The
// store logs through the logger on ctx.
func Open(ctx context.Context, path string) (*Store, error) {
	migrations, err := fs.Sub(embedded, "migrations")
	if err != nil {
		return nil, errs.Unexpected(err)
	}
	return open(ctx, path, migrations)
}

func open(ctx context.Context, path string, migrations fs.FS) (s *Store, err error) {
	log := logging.LoggerFromContext(ctx)
	defer func() {
		if err != nil {
			log.LogAttrs(ctx, slog.LevelError, "open", slog.String("path", path), slog.Any("err", err))
			return
		}
		log.LogAttrs(ctx, slog.LevelInfo, "open", slog.String("path", path))
	}()
	steps, err := loadMigrations(migrations)
	if err != nil {
		return nil, err
	}
	latest := 0
	if len(steps) > 0 {
		latest = steps[len(steps)-1].version
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, errs.Unexpected(fmt.Errorf("could not create database directory, %w", err), slog.String("path", path))
	}

	// Checked read-only before the real open, which switches the file to WAL
	// and would modify a database this version must not touch.
	if err := checkVersion(ctx, path, latest); err != nil {
		return nil, err
	}

	// _txlock=immediate takes the write lock at BEGIN, so a transaction that
	// reads before it writes waits on busy_timeout instead of failing to upgrade.
	dsn := "file:" + path + "?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, errs.Unexpected(fmt.Errorf("could not open database, %w", err), slog.String("path", path))
	}

	s = &Store{db: db, log: log, now: time.Now}
	if err := s.migrate(ctx, steps); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func checkVersion(ctx context.Context, path string, latest int) error {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	// Another command may hold the lock, so this waits as the main open does.
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		return errs.Unexpected(fmt.Errorf("could not open database, %w", err), slog.String("path", path))
	}
	defer db.Close()

	var current int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return errs.Unexpected(fmt.Errorf("could not read schema version, %w", err), slog.String("path", path))
	}
	if current > latest {
		return &errs.Error{
			Code: errs.CodeInternal,
			Safe: true,
			Msg:  fmt.Sprintf("The database is at schema version %d, but this version of todos only knows up to %d. Upgrade todos.", current, latest),
		}
	}
	return nil
}

type migration struct {
	version int
	name    string
	sql     string
}

func loadMigrations(fsys fs.FS) ([]migration, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, errs.Unexpected(fmt.Errorf("could not read migrations, %w", err))
	}
	var steps []migration
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		num, _, _ := strings.Cut(e.Name(), "_")
		v, err := strconv.Atoi(num)
		if err != nil {
			return nil, errs.Unexpected(fmt.Errorf("migration %q has no version number, %w", e.Name(), err))
		}
		body, err := fs.ReadFile(fsys, e.Name())
		if err != nil {
			return nil, errs.Unexpected(fmt.Errorf("could not read migration %q, %w", e.Name(), err))
		}
		steps = append(steps, migration{version: v, name: e.Name(), sql: string(body)})
	}
	sort.Slice(steps, func(i, j int) bool { return steps[i].version < steps[j].version })
	return steps, nil
}

// SchemaVersion reads the database's schema version, for a health check that
// shows the database answers.
func (s *Store) SchemaVersion(ctx context.Context) (int, error) {
	var v int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&v); err != nil {
		return 0, errs.Unexpected(fmt.Errorf("could not read schema version, %w", err))
	}
	return v, nil
}

func (s *Store) migrate(ctx context.Context, steps []migration) (err error) {
	var current int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return errs.Unexpected(fmt.Errorf("could not read schema version, %w", err))
	}
	// Rebuilding a table others reference fails with foreign keys on, and the
	// pragma cannot change inside a transaction, so every step runs on one
	// connection with them off and is checked before it commits.
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return errs.Unexpected(fmt.Errorf("could not reserve a connection, %w", err))
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		return errs.Unexpected(fmt.Errorf("could not disable foreign keys, %w", err))
	}
	// The connection goes back to the pool, so it must not stay unchecked;
	// failing here fails Open, which closes the pool with it.
	defer func() {
		if _, onErr := conn.ExecContext(context.WithoutCancel(ctx), "PRAGMA foreign_keys = ON"); onErr != nil && err == nil {
			err = errs.Unexpected(fmt.Errorf("could not enable foreign keys, %w", onErr))
		}
	}()

	for _, m := range steps {
		if m.version <= current {
			continue
		}
		if err := applyMigration(ctx, conn, m); err != nil {
			return errs.Unexpected(err, slog.String("migration", m.name))
		}
		s.log.LogAttrs(ctx, slog.LevelInfo, "upgrade", slog.Int("from", current), slog.Int("to", m.version))
		current = m.version
	}
	return nil
}

func applyMigration(ctx context.Context, conn *sql.Conn, m migration) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("could not start migration, %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, m.sql); err != nil {
		return fmt.Errorf("could not apply migration, %w", err)
	}
	rows, err := tx.QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		return fmt.Errorf("could not check foreign keys, %w", err)
	}
	broken := rows.Next()
	// A check that stopped early must not pass as clean.
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return fmt.Errorf("could not check foreign keys, %w", err)
	}
	if broken {
		return errors.New("migration leaves a broken foreign key")
	}
	// PRAGMA does not take bound parameters; the version is an integer we parsed.
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", m.version)); err != nil {
		return fmt.Errorf("could not set schema version, %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("could not commit migration, %w", err)
	}
	return nil
}

// write runs fn in a transaction. fn validates, compares the new state with
// the old, and writes; it reports whether anything changed, and nothing is
// committed when it did not. This is the one place every change passes
// through, so it is also where every write is logged.
func (s *Store) write(ctx context.Context, op string, fn func(tx *sql.Tx, now string) (bool, error), attrs ...slog.Attr) (err error) {
	attrs = append([]slog.Attr{slog.String("op", op)}, attrs...)
	start := time.Now()
	changed := false
	defer func() { s.logWrite(ctx, start, changed, err, attrs) }()

	via, reason, err := provenance(ctx)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return errs.Unexpected(fmt.Errorf("could not start transaction, %w", err), attrs...)
	}
	now := s.timestamp()
	if err := openChangeset(ctx, tx, op, now, via, reason); err != nil {
		tx.Rollback()
		return errs.Unexpected(err, attrs...)
	}
	changed, err = fn(tx, now)
	if err != nil {
		changed = false
		tx.Rollback()
		return asStoreError(err, attrs)
	}
	if !changed {
		return asStoreError(tx.Rollback(), attrs)
	}
	if err := tx.Commit(); err != nil {
		changed = false
		return errs.Unexpected(fmt.Errorf("could not commit, %w", err), attrs...)
	}
	return nil
}

// logWrite logs a write's outcome. A rejected write is routine and logs at
// info; only an internal error carries its detail, and only here, so it is
// logged once. The error's message is left out because it may quote values.
func (s *Store) logWrite(ctx context.Context, start time.Time, changed bool, err error, attrs []slog.Attr) {
	level, outcome := slog.LevelInfo, "unchanged"
	if changed {
		outcome = "changed"
	}
	if err != nil {
		outcome = errs.CodeOf(err)
	}
	attrs = append(attrs, slog.String("outcome", outcome), durationMS(start))
	if outcome == errs.CodeInternal {
		level, attrs = slog.LevelError, append(attrs, slog.Any("err", err))
	} else if field := errs.FieldOf(err); field != "" {
		attrs = append(attrs, slog.String("field", field))
	}
	s.log.LogAttrs(ctx, level, "write", attrs...)
}

// logRead logs a read at debug, or at error when it failed internally. Each
// public read defers it with a pointer to its named error.
func (s *Store) logRead(ctx context.Context, op string, start time.Time, errp *error, attrs ...slog.Attr) {
	level, outcome := slog.LevelDebug, "ok"
	attrs = append([]slog.Attr{slog.String("op", op)}, attrs...)
	if err := *errp; err != nil {
		outcome = errs.CodeOf(err)
		if outcome == errs.CodeInternal {
			level, attrs = slog.LevelError, append(attrs, slog.Any("err", err))
		}
	}
	s.log.LogAttrs(ctx, level, "read", append(attrs, slog.String("outcome", outcome), durationMS(start))...)
}

func durationMS(start time.Time) slog.Attr {
	return slog.Float64("duration_ms", float64(time.Since(start).Microseconds())/1000)
}

// newID logs the id a create assigns, which is known only after the attrs
// are passed to write.
func newID(key string, id *int64) slog.Attr {
	return slog.Any(key, idValue{id})
}

type idValue struct{ id *int64 }

func (v idValue) LogValue() slog.Value { return slog.Int64Value(*v.id) }

// asStoreError passes errs errors through and turns anything else, a database
// failure, into an internal error carrying the operation.
func asStoreError(err error, attrs []slog.Attr) error {
	if err == nil {
		return nil
	}
	var e *errs.Error
	if errors.As(err, &e) {
		return err
	}
	return errs.Unexpected(err, attrs...)
}

func (s *Store) timestamp() string {
	return s.now().UTC().Truncate(time.Second).Format(timeFormat)
}

// today is the local calendar date, which is what a snooze date means.
func (s *Store) today() string {
	return s.now().Format(dateFormat)
}

func parseTime(v string) time.Time {
	t, _ := time.Parse(timeFormat, v)
	return t
}

// beyondLastDay stands for any instant past the year 9999, which has no
// four-digit year: Format writes it as 10000-..., which sorts before every
// stored time. Hour 24 of the last day sorts after them all, and the clock
// never stores a time past it.
const beyondLastDay = "9999-12-31T24:00:00Z"

func formatTime(t time.Time) string {
	if t.UTC().Year() > 9999 {
		return beyondLastDay
	}
	return t.UTC().Truncate(time.Second).Format(timeFormat)
}

func nullString(v string) any {
	if v == "" {
		return nil
	}
	return v
}

func nullInt(v int64) any {
	if v == 0 {
		return nil
	}
	return v
}

// singleLine trims v and rejects line breaks, control characters and text
// direction controls, since stored text is printed to terminals and copied
// from untrusted sources. required rejects a value with nothing visible.
// Messages never echo the value, so the error cannot carry the bad bytes.
func singleLine(field, label, v string, required bool) (string, error) {
	v = strings.TrimSpace(v)
	if err := checkText(field, label, v, false, required); err != nil {
		return "", err
	}
	return v, nil
}

// multiLine is singleLine for notes, descriptions and comments: line breaks
// and tabs are kept, \r\n is stored as \n, and v is not trimmed.
func multiLine(field, label, v string, required bool) (string, error) {
	v = strings.ReplaceAll(v, "\r\n", "\n")
	if err := checkText(field, label, v, true, required); err != nil {
		return "", err
	}
	return v, nil
}

// setLine and setText check a value a write sets. A stored value carried
// over unchanged is not checked again, so a row stored before a rule existed
// can still be edited instead of being stuck.
func setLine(isNew bool, old, field, label, v string, required bool) (string, error) {
	if !isNew && v == old {
		return v, nil
	}
	return singleLine(field, label, v, required)
}

func setText(isNew bool, old, field, label, v string) (string, error) {
	if !isNew && v == old {
		return v, nil
	}
	return multiLine(field, label, v, false)
}

func checkText(field, label, v string, multi, required bool) error {
	if !utf8.ValidString(v) {
		return errs.Field(field, label+" must be valid UTF-8.")
	}
	if required && invisible(v) {
		return errs.Field(field, label+" is required.")
	}
	for _, r := range v {
		switch {
		case multi && (r == '\n' || r == '\t'):
		case !multi && (r == '\r' || r == '\n' || r == '\u2028' || r == '\u2029'):
			return errs.Field(field, label+" must be one line.")
		case badRune(r):
			return errs.Field(field, label+" cannot hold control or text direction characters.")
		}
	}
	return nil
}

// badRune is a character no stored text may hold: a control character,
// which can drive a terminal or split a column, a line or paragraph
// separator, or a bidirectional embedding, override or isolate, which can
// make a line read differently from what it holds.
func badRune(r rune) bool {
	return unicode.Is(unicode.Cc, r) || r == '\u2028' || r == '\u2029' ||
		(r >= '\u202a' && r <= '\u202e') || (r >= '\u2066' && r <= '\u2069')
}

// invisible reports that v shows nothing: only whitespace and formatting
// characters such as a zero-width space or a byte order mark.
func invisible(v string) bool {
	for _, r := range v {
		if !unicode.IsSpace(r) && !unicode.Is(unicode.Cf, r) {
			return false
		}
	}
	return true
}

func validDate(field, label, v string) error {
	if v == "" {
		return nil
	}
	if _, err := time.Parse(dateFormat, v); err != nil {
		return errs.Field(field, label+" must be a real date in YYYY-MM-DD form.")
	}
	return nil
}
