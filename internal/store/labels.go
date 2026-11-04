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
		if err := touchIssue(ctx, tx, issueID, now); err != nil {
			return false, err
		}
		return true, record(ctx, tx, changeRow{kind: LabelAdded, issueID: issueID, fields: map[string][2]any{"label": {nil, stored}}})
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
		var labelID int64
		var stored string
		err = tx.QueryRowContext(ctx, `SELECT id, name FROM labels WHERE name_key = ?`, fold(name)).Scan(&labelID, &stored)
		if errors.Is(err, sql.ErrNoRows) {
			return false, errs.New(errs.LabelNotFound, fmt.Sprintf("Label %q does not exist.", name))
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
		if err := touchIssue(ctx, tx, issueID, now); err != nil {
			return false, err
		}
		return true, record(ctx, tx, changeRow{kind: LabelRemoved, issueID: issueID, fields: map[string][2]any{"label": {stored, nil}}})
	}, slog.Int64("issue", issueID))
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
