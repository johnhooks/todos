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
	EditedAt  time.Time // zero until edited
	Via       string    // the entry point of the write that added it
	Change    *CommentChange
}

// CommentChange is the issue change a comment was added with; a free comment
// has none.
type CommentChange struct {
	Reason string
	Fields map[string]FieldDiff
}

// CommentPatch replaces a comment's body. IfRevision is the revision of the
// comment's issue as read, since a comment is part of its issue's version.
type CommentPatch struct {
	Body       string
	IfRevision *int64
}

// commentSelect reads a comment with what its history says about it: the
// write that added it gives its entry point, that write's change to the issue
// makes it attached, and its newest edit gives its edited time. Each join is
// on issue_id too, so it uses the changes index.
const commentSelect = `SELECT c.id, c.issue_id, c.body, c.created_at, c.deleted_at, s.via, s.reason, u.fields,
	(SELECT MAX(es.at) FROM changes e JOIN changesets es ON es.id = e.changeset_id
		WHERE e.issue_id = c.issue_id AND e.comment_id = c.id AND e.kind = 'comment_updated')
	FROM comments c
	LEFT JOIN changes a ON a.issue_id = c.issue_id AND a.comment_id = c.id AND a.kind = 'comment_added'
	LEFT JOIN changesets s ON s.id = a.changeset_id
	LEFT JOIN changes u ON u.changeset_id = a.changeset_id AND u.issue_id = c.issue_id AND u.kind = 'issue_updated'`

// scanComment reads a row of commentSelect and whether the comment is deleted.
func scanComment(sc interface{ Scan(...any) error }) (Comment, bool, error) {
	var c Comment
	var created string
	var deleted, via, reason, fields, edited sql.NullString
	if err := sc.Scan(&c.ID, &c.IssueID, &c.Body, &created, &deleted, &via, &reason, &fields, &edited); err != nil {
		return c, false, err
	}
	c.CreatedAt, c.Via = parseTime(created), via.String
	if edited.Valid {
		c.EditedAt = parseTime(edited.String)
	}
	if fields.Valid {
		diffs, err := decodeFields(fields.String)
		if err != nil {
			return c, false, fmt.Errorf("could not decode comment %d's change, %w", c.ID, err)
		}
		c.Change = &CommentChange{Reason: reason.String, Fields: diffs}
	}
	return c, deleted.Valid, nil
}

// loadComment reads comment id however it is, or comment_not_found.
func loadComment(ctx context.Context, q queryer, id int64) (Comment, bool, error) {
	c, deleted, err := scanComment(q.QueryRowContext(ctx, commentSelect+` WHERE c.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return c, false, errs.New(errs.CommentNotFound, fmt.Sprintf("Comment %d does not exist.", id))
	}
	if err != nil {
		return c, false, fmt.Errorf("could not find comment, %w", err)
	}
	return c, deleted, nil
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
		if err := record(ctx, tx, changeRow{kind: CommentAdded, issueID: issueID, commentID: id}); err != nil {
			return false, err
		}
		c, _, err = loadComment(ctx, tx, id)
		return true, err
	}, slog.Int64("issue", issueID), newID("comment", &c.ID))
	return c, err
}

// EditComment replaces a live comment's body and returns it as it now reads.
func (s *Store) EditComment(ctx context.Context, id int64, p CommentPatch) (Comment, error) {
	var c Comment
	err := s.write(ctx, "update_comment", func(tx *sql.Tx, now string) (bool, error) {
		old, deleted, err := loadComment(ctx, tx, id)
		if err != nil {
			return false, err
		}
		if _, err := liveIssue(ctx, tx, old.IssueID); err != nil {
			return false, err
		}
		if deleted {
			return false, errs.New(errs.CommentDeleted, fmt.Sprintf("Comment %d is deleted.", id))
		}
		// Checked before the body, so a stale edit that would change nothing
		// is still refused.
		if p.IfRevision != nil {
			if err := unchangedSince(ctx, tx, old.IssueID, *p.IfRevision); err != nil {
				return false, err
			}
		}
		body, err := multiLine("body", "Comment", p.Body, false)
		if err != nil {
			return false, err
		}
		if invisible(body) {
			return false, errs.Field("body", "A comment cannot be empty.")
		}
		if body == old.Body {
			c = old
			return false, nil
		}
		if _, err := tx.ExecContext(ctx, `UPDATE comments SET body = ? WHERE id = ?`, body, id); err != nil {
			return false, fmt.Errorf("could not update comment, %w", err)
		}
		if err := touchIssue(ctx, tx, old.IssueID, now); err != nil {
			return false, err
		}
		err = record(ctx, tx, changeRow{kind: CommentUpdated, issueID: old.IssueID, commentID: id,
			fields: map[string][2]any{"body": {old.Body, body}}})
		if err != nil {
			return false, err
		}
		c, _, err = loadComment(ctx, tx, id)
		return true, err
	}, slog.Int64("comment", id))
	if err != nil {
		return Comment{}, err
	}
	return c, nil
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
		var deleted bool
		var err error
		if c, deleted, err = loadComment(ctx, tx, id); err != nil {
			return false, err
		}
		if _, err := liveIssue(ctx, tx, c.IssueID); err != nil {
			return false, err
		}
		switch {
		case wantDeleted && !deleted:
			return false, errs.New(errs.CommentNotDeleted, fmt.Sprintf("Comment %d is not deleted.", id))
		case !wantDeleted && deleted:
			return false, errs.New(errs.CommentDeleted, fmt.Sprintf("Comment %d is already deleted.", id))
		}
		if err := change(tx, now, c.IssueID); err != nil {
			return false, fmt.Errorf("could not change comment, %w", err)
		}
		return true, touchIssue(ctx, tx, c.IssueID, now)
	}, slog.Int64("comment", id))
	if err != nil {
		return Comment{}, err
	}
	return c, nil
}
