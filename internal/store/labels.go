package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"todos/internal/errs"
)

type LabelCount struct {
	Name string
	Open int // issues carrying it that are not done or dropped
}

// AddLabel puts a label on an issue, creating the label on first use. The
// first spelling of a name is kept; adding a label the issue has is a no-op.
func (s *Store) AddLabel(ctx context.Context, issueID int64, name string) error {
	return s.write(ctx, "add_label", func(tx *sql.Tx, now string) (bool, error) {
		name, err := singleLine("name", "Label", name, true)
		if err != nil {
			return false, err
		}
		if _, err := liveIssue(ctx, tx, issueID); err != nil {
			return false, err
		}
		added, err := attachLabel(ctx, tx, issueID, name)
		if err != nil || !added {
			return false, err
		}
		return true, touchIssue(ctx, tx, issueID, now)
	}, slog.Int64("issue", issueID))
}

// RemoveLabel takes a label off an issue; the label itself stays.
func (s *Store) RemoveLabel(ctx context.Context, issueID int64, name string) error {
	return s.write(ctx, "remove_label", func(tx *sql.Tx, now string) (bool, error) {
		name, err := singleLine("name", "Label", name, true)
		if err != nil {
			return false, err
		}
		if _, err := liveIssue(ctx, tx, issueID); err != nil {
			return false, err
		}
		removed, err := detachLabel(ctx, tx, issueID, name, "")
		if err != nil || !removed {
			return false, err
		}
		return true, touchIssue(ctx, tx, issueID, now)
	}, slog.Int64("issue", issueID))
}

// attachLabel puts the label on the issue inside the caller's write,
// creating it on first use, and records the change. It reports whether the
// issue gained it; touching the issue is the caller's, so a write that
// changes several things advances the revision once.
func attachLabel(ctx context.Context, tx *sql.Tx, issueID int64, name string) (bool, error) {
	if _, err := tx.ExecContext(ctx, `INSERT INTO labels (name, name_key) VALUES (?, ?) ON CONFLICT(name_key) DO NOTHING`, name, fold(name)); err != nil {
		return false, fmt.Errorf("could not create label, %w", err)
	}
	var labelID int64
	var stored string
	if err := tx.QueryRowContext(ctx, `SELECT id, name FROM labels WHERE name_key = ?`, fold(name)).Scan(&labelID, &stored); err != nil {
		return false, fmt.Errorf("could not find label, %w", err)
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO issue_labels (issue_id, label_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, issueID, labelID)
	if err != nil {
		return false, fmt.Errorf("could not label issue, %w", err)
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return false, err
	}
	return true, record(ctx, tx, changeRow{kind: LabelAdded, issueID: issueID, fields: map[string][2]any{"label": {nil, stored}}})
}

// detachLabel is attachLabel's counterpart. A label that does not exist is
// refused naming field, which may be empty; one the issue does not carry is
// a no-op.
func detachLabel(ctx context.Context, tx *sql.Tx, issueID int64, name, field string) (bool, error) {
	var labelID int64
	var stored string
	err := tx.QueryRowContext(ctx, `SELECT id, name FROM labels WHERE name_key = ?`, fold(name)).Scan(&labelID, &stored)
	if errors.Is(err, sql.ErrNoRows) {
		return false, errs.NewField(errs.LabelNotFound, field, fmt.Sprintf("Label %q does not exist.", name))
	}
	if err != nil {
		return false, fmt.Errorf("could not find label, %w", err)
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM issue_labels WHERE issue_id = ? AND label_id = ?`, issueID, labelID)
	if err != nil {
		return false, fmt.Errorf("could not unlabel issue, %w", err)
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return false, err
	}
	return true, record(ctx, tx, changeRow{kind: LabelRemoved, issueID: issueID, fields: map[string][2]any{"label": {stored, nil}}})
}

// labelChanges are the label names an issue write adds and removes, checked
// and folded by checkLabels.
type labelChanges struct {
	add, remove []string
}

// checkLabels checks every name before a write changes anything. Names equal
// ignoring case count once, the first spelling kept. A name in both lists is
// refused as ambiguous, naming remove.
func checkLabels(addField string, add []string, removeField string, remove []string) (labelChanges, error) {
	var c labelChanges
	var err error
	if c.add, err = checkLabelList(addField, add); err != nil {
		return labelChanges{}, err
	}
	if c.remove, err = checkLabelList(removeField, remove); err != nil {
		return labelChanges{}, err
	}
	adding := map[string]bool{}
	for _, n := range c.add {
		adding[fold(n)] = true
	}
	for _, n := range c.remove {
		if adding[fold(n)] {
			return labelChanges{}, errs.Field(removeField, fmt.Sprintf("Label %q is in both %s and %s.", n, addField, removeField))
		}
	}
	return c, nil
}

func checkLabelList(field string, names []string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	for _, n := range names {
		clean, err := singleLine(field, fmt.Sprintf("Label %q", n), n, true)
		if err != nil {
			return nil, err
		}
		if k := fold(clean); !seen[k] {
			seen[k] = true
			out = append(out, clean)
		}
	}
	return out, nil
}

// applyLabels makes c's changes inside the caller's write and reports whether
// any took effect.
func applyLabels(ctx context.Context, tx *sql.Tx, issueID int64, c labelChanges, removeField string) (bool, error) {
	changed := false
	for _, n := range c.add {
		added, err := attachLabel(ctx, tx, issueID, n)
		if err != nil {
			return false, err
		}
		changed = changed || added
	}
	for _, n := range c.remove {
		removed, err := detachLabel(ctx, tx, issueID, n, removeField)
		if err != nil {
			return false, err
		}
		changed = changed || removed
	}
	return changed, nil
}

func (s *Store) ListLabels(ctx context.Context) (_ []LabelCount, err error) {
	defer s.logRead(ctx, "list_labels", time.Now(), &err)
	rows, err := s.db.QueryContext(ctx, `SELECT l.name, COUNT(i.id) FROM labels l
		LEFT JOIN issue_labels il ON il.label_id = l.id
		LEFT JOIN issues i ON i.id = il.issue_id AND i.status IN ('open','doing','waiting') AND i.deleted_at IS NULL
		GROUP BY l.id ORDER BY l.name_key`)
	if err != nil {
		return nil, errs.Unexpected(fmt.Errorf("could not list labels, %w", err))
	}
	defer rows.Close()
	var out []LabelCount
	for rows.Next() {
		var l LabelCount
		if err := rows.Scan(&l.Name, &l.Open); err != nil {
			return nil, errs.Unexpected(fmt.Errorf("could not read label, %w", err))
		}
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, errs.Unexpected(fmt.Errorf("could not list labels, %w", err))
	}
	return out, nil
}
