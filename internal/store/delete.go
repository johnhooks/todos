package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"todos/internal/errs"
)

// DeleteIssue marks an issue and its live sub-issues, at any depth, deleted.
func (s *Store) DeleteIssue(ctx context.Context, id int64) error {
	return s.write(ctx, "delete_issue", func(tx *sql.Tx, now string) (bool, error) {
		if _, err := liveIssue(ctx, tx, id); err != nil {
			return false, err
		}
		tree, err := subtree(ctx, tx, id)
		if err != nil {
			return false, err
		}
		marked, err := idsWhere(ctx, tx, `deleted_at IS NULL AND id IN (`+placeholders(len(tree))+`)`, tree...)
		if err != nil {
			return false, err
		}
		args := append([]any{now, id}, marked...)
		_, err = tx.ExecContext(ctx, `UPDATE issues SET deleted_at = ?, deleted_with = ?
			WHERE id IN (`+placeholders(len(marked))+`)`, args...)
		if err != nil {
			return false, fmt.Errorf("could not delete issue, %w", err)
		}
		return true, recordEach(ctx, tx, IssueDeleted, marked)
	}, slog.Int64("issue", id))
}

// RestoreIssue brings back an issue and the sub-issues deleted with it.
func (s *Store) RestoreIssue(ctx context.Context, id int64) error {
	return s.write(ctx, "restore_issue", func(tx *sql.Tx, now string) (bool, error) {
		row, err := deletedIssue(ctx, tx, id)
		if err != nil {
			return false, err
		}
		if row.ParentID != 0 {
			if _, err := liveIssue(ctx, tx, row.ParentID); err != nil {
				if errors.Is(err, errs.Conflict) {
					return false, errs.New(errs.CodeConflict, fmt.Sprintf("Issue %d is under deleted issue %d; restore that first.", id, row.ParentID))
				}
				return false, err
			}
		}
		tree, err := subtree(ctx, tx, id)
		if err != nil {
			return false, err
		}
		args := append([]any{row.DeletedWith}, tree...)
		restored, err := idsWhere(ctx, tx, `deleted_with = ? AND id IN (`+placeholders(len(tree))+`)`, args...)
		if err != nil {
			return false, err
		}
		_, err = tx.ExecContext(ctx, `UPDATE issues SET deleted_at = NULL, deleted_with = NULL
			WHERE id IN (`+placeholders(len(restored))+`)`, restored...)
		if err != nil {
			return false, fmt.Errorf("could not restore issue, %w", err)
		}
		return true, recordEach(ctx, tx, IssueRestored, restored)
	}, slog.Int64("issue", id))
}

// PurgeIssue permanently removes a deleted issue and everything below it.
func (s *Store) PurgeIssue(ctx context.Context, id int64) error {
	return s.write(ctx, "purge_issue", func(tx *sql.Tx, now string) (bool, error) {
		if _, err := deletedIssue(ctx, tx, id); err != nil {
			return false, err
		}
		tree, err := subtree(ctx, tx, id)
		if err != nil {
			return false, err
		}
		in := placeholders(len(tree))
		either := append(slices.Clone(tree), tree...)
		// Issues go last, in one statement, so parent_id holds at the end of each.
		// A relation's other end records nothing: that change would name an
		// issue this purge erases.
		for _, q := range []struct {
			sql  string
			args []any
		}{
			{`DELETE FROM comments WHERE issue_id IN (` + in + `)`, tree},
			{`DELETE FROM links WHERE issue_id IN (` + in + `)`, tree},
			{`DELETE FROM issue_labels WHERE issue_id IN (` + in + `)`, tree},
			{`DELETE FROM issue_relations WHERE issue_id IN (` + in + `) OR related_id IN (` + in + `)`, either},
			{`DELETE FROM changes WHERE issue_id IN (` + in + `) OR related_id IN (` + in + `)`, either},
			{`DELETE FROM issues WHERE id IN (` + in + `)`, tree},
		} {
			if _, err := tx.ExecContext(ctx, q.sql, q.args...); err != nil {
				return false, fmt.Errorf("could not purge issue, %w", err)
			}
		}
		return true, pruneChangesets(ctx, tx)
	}, slog.Int64("issue", id))
}

func deletedIssue(ctx context.Context, q queryer, id int64) (issueRow, error) {
	r, err := loadIssueRow(ctx, q, id)
	if err != nil {
		return r, err
	}
	if r.DeletedAt == "" {
		return r, errs.New(errs.CodeConflict, fmt.Sprintf("Issue %d is not deleted.", id))
	}
	return r, nil
}

// idsWhere returns the ids of issues matching cond.
func idsWhere(ctx context.Context, tx *sql.Tx, cond string, args ...any) ([]any, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id FROM issues WHERE `+cond+` ORDER BY id`, args...)
	if err != nil {
		return nil, fmt.Errorf("could not select issues, %w", err)
	}
	defer rows.Close()
	var out []any
	for rows.Next() {
		var v int64
		if err := rows.Scan(&v); err != nil {
			return nil, fmt.Errorf("could not read issue id, %w", err)
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// recordEach records one change of kind, with no fields, for each issue.
func recordEach(ctx context.Context, tx *sql.Tx, kind ChangeKind, ids []any) error {
	for _, id := range ids {
		if err := record(ctx, tx, changeRow{kind: kind, issueID: id.(int64)}); err != nil {
			return err
		}
	}
	return nil
}

// subtree returns id and every issue below it, deleted or not.
func subtree(ctx context.Context, tx *sql.Tx, id int64) ([]any, error) {
	rows, err := tx.QueryContext(ctx, `WITH RECURSIVE tree(id) AS (
			SELECT ?
			UNION
			SELECT i.id FROM issues i JOIN tree t ON i.parent_id = t.id
		)
		SELECT id FROM tree`, id)
	if err != nil {
		return nil, fmt.Errorf("could not walk sub-issues, %w", err)
	}
	defer rows.Close()
	var out []any
	for rows.Next() {
		var v int64
		if err := rows.Scan(&v); err != nil {
			return nil, fmt.Errorf("could not read sub-issue, %w", err)
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) DeleteComment(ctx context.Context, id int64) error {
	return s.commentWrite(ctx, "delete_comment", id, false, func(tx *sql.Tx, now string, issueID int64) error {
		if _, err := tx.ExecContext(ctx, `UPDATE comments SET deleted_at = ? WHERE id = ?`, now, id); err != nil {
			return err
		}
		return record(ctx, tx, changeRow{kind: CommentDeleted, issueID: issueID, commentID: id})
	})
}

func (s *Store) RestoreComment(ctx context.Context, id int64) error {
	return s.commentWrite(ctx, "restore_comment", id, true, func(tx *sql.Tx, now string, issueID int64) error {
		if _, err := tx.ExecContext(ctx, `UPDATE comments SET deleted_at = NULL WHERE id = ?`, id); err != nil {
			return err
		}
		return record(ctx, tx, changeRow{kind: CommentRestored, issueID: issueID, commentID: id})
	})
}

func (s *Store) PurgeComment(ctx context.Context, id int64) error {
	return s.commentWrite(ctx, "purge_comment", id, true, func(tx *sql.Tx, now string, issueID int64) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM changes WHERE comment_id = ?`, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM comments WHERE id = ?`, id); err != nil {
			return err
		}
		return pruneChangesets(ctx, tx)
	})
}

// commentWrite runs change on a comment that must be deleted (wantDeleted) or
// live, and whose issue is live: a deleted issue's comments go with it.
func (s *Store) commentWrite(ctx context.Context, op string, id int64, wantDeleted bool, change func(tx *sql.Tx, now string, issueID int64) error) error {
	return s.write(ctx, op, func(tx *sql.Tx, now string) (bool, error) {
		var issueID int64
		var deleted sql.NullString
		err := tx.QueryRowContext(ctx, `SELECT issue_id, deleted_at FROM comments WHERE id = ?`, id).Scan(&issueID, &deleted)
		if errors.Is(err, sql.ErrNoRows) {
			return false, errs.New(errs.CodeNotFound, fmt.Sprintf("Comment %d does not exist.", id))
		}
		if err != nil {
			return false, fmt.Errorf("could not find comment, %w", err)
		}
		if _, err := liveIssue(ctx, tx, issueID); err != nil {
			return false, err
		}
		switch {
		case wantDeleted && !deleted.Valid:
			return false, errs.New(errs.CodeConflict, fmt.Sprintf("Comment %d is not deleted.", id))
		case !wantDeleted && deleted.Valid:
			return false, errs.New(errs.CodeConflict, fmt.Sprintf("Comment %d is already deleted.", id))
		}
		if err := change(tx, now, issueID); err != nil {
			return false, fmt.Errorf("could not change comment, %w", err)
		}
		return true, touchIssue(ctx, tx, issueID, now)
	}, slog.Int64("comment", id))
}
