package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"unicode/utf8"

	"todos/internal/errs"
)

// Preferences are how the pages are set up, each a key and a text value. They
// are not part of Service: only the pages use them, so the HTTP API, its
// client and the command line do not carry them.
type Preferences interface {
	// Preference reads key's value, and reports false when it has none.
	Preference(ctx context.Context, key string) (string, bool, error)
	// SetPreference replaces key's value; an empty value removes the key.
	SetPreference(ctx context.Context, key, value string) error
}

var _ Preferences = (*Store)(nil)

const (
	maxPreferenceKey   = 200
	maxPreferenceValue = 4000
)

func (s *Store) Preference(ctx context.Context, key string) (value string, ok bool, err error) {
	defer s.logRead(ctx, "preference", time.Now(), &err, slog.String("key", key))
	err = s.db.QueryRowContext(ctx, `SELECT value FROM preferences WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, errs.Unexpected(fmt.Errorf("could not read preference, %w", err))
	}
	return value, true, nil
}

// SetPreference writes outside Store.write, which opens a changeset in the
// history: a preference is not a change to the list. It is logged the same
// way, naming the key and never the value, which can hold a label or a search.
func (s *Store) SetPreference(ctx context.Context, key, value string) (err error) {
	attrs := []slog.Attr{slog.String("op", "set_preference"), slog.String("key", key)}
	start := time.Now()
	changed := false
	defer func() { s.logWrite(ctx, start, changed, err, attrs) }()
	switch {
	case key == "":
		return errs.Field("key", "A preference needs a key.")
	case utf8.RuneCountInString(key) > maxPreferenceKey:
		return errs.Field("key", fmt.Sprintf("A preference key can be at most %d characters.", maxPreferenceKey))
	case utf8.RuneCountInString(value) > maxPreferenceValue:
		return errs.Field("value", fmt.Sprintf("A preference value can be at most %d characters.", maxPreferenceValue))
	}
	var res sql.Result
	if value == "" {
		res, err = s.db.ExecContext(ctx, `DELETE FROM preferences WHERE key = ?`, key)
	} else {
		res, err = s.db.ExecContext(ctx, `INSERT INTO preferences (key, value, updated_at) VALUES (?, ?, ?)
			ON CONFLICT (key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at WHERE value <> excluded.value`,
			key, value, s.timestamp())
	}
	if err != nil {
		return errs.Unexpected(fmt.Errorf("could not write preference, %w", err))
	}
	n, err := res.RowsAffected()
	if err != nil {
		return errs.Unexpected(err)
	}
	changed = n > 0
	return nil
}
