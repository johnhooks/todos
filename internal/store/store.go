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

	_ "modernc.org/sqlite"

	"todos/internal/errs"
)

//go:embed migrations/*.sql
var embedded embed.FS

const (
	timeFormat = "2006-01-02T15:04:05Z"
	dateFormat = "2006-01-02"
)

type Store struct {
	db  *sql.DB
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

// Open opens the database at path, creating it and upgrading its schema.
func Open(ctx context.Context, path string) (*Store, error) {
	migrations, err := fs.Sub(embedded, "migrations")
	if err != nil {
		return nil, errs.Unexpected(err)
	}
	return open(ctx, path, migrations)
}

func open(ctx context.Context, path string, migrations fs.FS) (*Store, error) {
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

	s := &Store{db: db, now: time.Now}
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
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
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

func (s *Store) migrate(ctx context.Context, steps []migration) error {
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
	// The connection goes back to the pool, so it must not stay unchecked.
	defer conn.ExecContext(context.WithoutCancel(ctx), "PRAGMA foreign_keys = ON")

	for _, m := range steps {
		if m.version <= current {
			continue
		}
		if err := applyMigration(ctx, conn, m); err != nil {
			return errs.Unexpected(err, slog.String("migration", m.name))
		}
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
	rows.Close()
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
// committed when it did not. This is the one place every change passes through.
func (s *Store) write(ctx context.Context, op string, fn func(tx *sql.Tx, now string) (bool, error), attrs ...slog.Attr) error {
	attrs = append([]slog.Attr{slog.String("op", op)}, attrs...)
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
	changed, err := fn(tx, now)
	if err != nil {
		tx.Rollback()
		return asStoreError(err, attrs)
	}
	if !changed {
		return asStoreError(tx.Rollback(), attrs)
	}
	if err := tx.Commit(); err != nil {
		return errs.Unexpected(fmt.Errorf("could not commit, %w", err), attrs...)
	}
	return nil
}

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

func formatTime(t time.Time) string {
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

// singleLine trims v and rejects line breaks; required rejects an empty result.
func singleLine(field, label, v string, required bool) (string, error) {
	v = strings.TrimSpace(v)
	if required && v == "" {
		return "", errs.Field(field, label+" is required.")
	}
	if strings.ContainsAny(v, "\r\n") {
		return "", errs.Field(field, label+" must be one line.")
	}
	return v, nil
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
