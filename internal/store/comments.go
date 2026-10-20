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

type Comment struct {
	ID        int64
	IssueID   int64
	Body      string
	CreatedAt time.Time
}

func (s *Store) AddComment(ctx context.Context, issueID int64, body string) (Comment, error) {
	var c Comment
	err := s.write(ctx, "add_comment", func(tx *sql.Tx, now string) (bool, error) {
		var err error
		if body, err = multiLine("body", "Comment", body, false); err != nil {
			return false, err
		}
		if invisible(body) {
			return false, errs.Field("body", "A comment cannot be empty.")
		}
		if _, err := liveIssue(ctx, tx, issueID); err != nil {
			return false, err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO comments (issue_id, body, created_at) VALUES (?, ?, ?)`, issueID, body, now)
		if err != nil {
			return false, fmt.Errorf("could not insert comment, %w", err)
		}
		if err := touchIssue(ctx, tx, issueID, now); err != nil {
			return false, err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return false, err
		}
		c = Comment{ID: id, IssueID: issueID, Body: body, CreatedAt: parseTime(now)}
		return true, record(ctx, tx, changeRow{kind: CommentAdded, issueID: issueID, commentID: id})
	}, slog.Int64("issue", issueID), newID("comment", &c.ID))
	return c, err
}

// DeleteComment hides a comment and returns it, so a caller can find its
// issue.
func (s *Store) DeleteComment(ctx context.Context, id int64) (Comment, error) {
	return s.commentWrite(ctx, "delete_comment", id, false, func(tx *sql.Tx, now string, issueID int64) error {
		if _, err := tx.ExecContext(ctx, `UPDATE comments SET deleted_at = ? WHERE id = ?`, now, id); err != nil {
			return err
		}
		return record(ctx, tx, changeRow{kind: CommentDeleted, issueID: issueID, commentID: id})
	})
}

func (s *Store) RestoreComment(ctx context.Context, id int64) (Comment, error) {
	return s.commentWrite(ctx, "restore_comment", id, true, func(tx *sql.Tx, now string, issueID int64) error {
		if _, err := tx.ExecContext(ctx, `UPDATE comments SET deleted_at = NULL WHERE id = ?`, id); err != nil {
			return err
		}
		return record(ctx, tx, changeRow{kind: CommentRestored, issueID: issueID, commentID: id})
	})
}

func (s *Store) PurgeComment(ctx context.Context, id int64) error {
	_, err := s.commentWrite(ctx, "purge_comment", id, true, func(tx *sql.Tx, now string, issueID int64) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM changes WHERE comment_id = ?`, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM comments WHERE id = ?`, id); err != nil {
			return err
		}
		return pruneChangesets(ctx, tx)
	})
	return err
}

// commentWrite runs change on a comment that must be deleted (wantDeleted) or
// live, and whose issue is live: a deleted issue's comments go with it. It
// returns the comment as it was found.
func (s *Store) commentWrite(ctx context.Context, op string, id int64, wantDeleted bool, change func(tx *sql.Tx, now string, issueID int64) error) (Comment, error) {
	var c Comment
	err := s.write(ctx, op, func(tx *sql.Tx, now string) (bool, error) {
		var created string
		var deleted sql.NullString
		err := tx.QueryRowContext(ctx, `SELECT id, issue_id, body, created_at, deleted_at FROM comments WHERE id = ?`, id).
			Scan(&c.ID, &c.IssueID, &c.Body, &created, &deleted)
		issueID := c.IssueID
		if errors.Is(err, sql.ErrNoRows) {
			return false, errs.New(errs.CommentNotFound, fmt.Sprintf("Comment %d does not exist.", id))
		}
		if err != nil {
			return false, fmt.Errorf("could not find comment, %w", err)
		}
		if _, err := liveIssue(ctx, tx, issueID); err != nil {
			return false, err
		}
		switch {
		case wantDeleted && !deleted.Valid:
			return false, errs.New(errs.CommentNotDeleted, fmt.Sprintf("Comment %d is not deleted.", id))
		case !wantDeleted && deleted.Valid:
			return false, errs.New(errs.CommentDeleted, fmt.Sprintf("Comment %d is already deleted.", id))
		}
		if err := change(tx, now, issueID); err != nil {
			return false, fmt.Errorf("could not change comment, %w", err)
		}
		c.CreatedAt = parseTime(created)
		return true, touchIssue(ctx, tx, issueID, now)
	}, slog.Int64("comment", id))
	if err != nil {
		return Comment{}, err
	}
	return c, nil
}
