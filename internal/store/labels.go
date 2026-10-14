package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"todos/internal/errs"
)

type LabelCount struct {
	Name string
	Open int // open or waiting issues carrying it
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
		if _, err := tx.ExecContext(ctx, `INSERT INTO labels (name) VALUES (?) ON CONFLICT(name) DO NOTHING`, name); err != nil {
			return false, fmt.Errorf("could not create label, %w", err)
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO issue_labels (issue_id, label_id)
			SELECT ?, id FROM labels WHERE name = ? ON CONFLICT DO NOTHING`, issueID, name)
		if err != nil {
			return false, fmt.Errorf("could not label issue, %w", err)
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return false, err
		}
		return true, touchIssue(ctx, tx, issueID, now)
	}, slog.Int64("issue", issueID), slog.String("label", name))
}

// RemoveLabel takes a label off an issue; the label itself stays.
func (s *Store) RemoveLabel(ctx context.Context, issueID int64, name string) error {
	return s.write(ctx, "remove_label", func(tx *sql.Tx, now string) (bool, error) {
		if _, err := liveIssue(ctx, tx, issueID); err != nil {
			return false, err
		}
		var labelID int64
		err := tx.QueryRowContext(ctx, `SELECT id FROM labels WHERE name = ?`, name).Scan(&labelID)
		if errors.Is(err, sql.ErrNoRows) {
			return false, errs.New(errs.CodeNotFound, fmt.Sprintf("Label %q does not exist.", name))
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
		return true, touchIssue(ctx, tx, issueID, now)
	}, slog.Int64("issue", issueID), slog.String("label", name))
}

func (s *Store) ListLabels(ctx context.Context) ([]LabelCount, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT l.name, COUNT(i.id) FROM labels l
		LEFT JOIN issue_labels il ON il.label_id = l.id
		LEFT JOIN issues i ON i.id = il.issue_id AND i.status IN ('open','waiting') AND i.deleted_at IS NULL
		GROUP BY l.id ORDER BY l.name`)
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
