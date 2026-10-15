package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"todos/internal/errs"
	"todos/internal/links"
)

type Link struct {
	ID        int64
	IssueID   int64
	Kind      links.Kind
	Ref       string
	URL       string
	Title     string // cached; empty until a refresh fills it
	State     string
	Detail    string // JSON
	CheckedAt time.Time
	CreatedAt time.Time
}

// AddLink links an issue to a URL or path. A ref may appear on many issues,
// but only once on each.
func (s *Store) AddLink(ctx context.Context, issueID int64, input string) (Link, error) {
	var l Link
	err := s.write(ctx, "add_link", func(tx *sql.Tx, now string) (bool, error) {
		parsed, err := links.Parse(input)
		if err != nil {
			return false, errs.Field("url", "Link must be a URL or an absolute path.")
		}
		if _, err := liveIssue(ctx, tx, issueID); err != nil {
			return false, err
		}
		var dup int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM links WHERE issue_id = ? AND ref = ?`, issueID, parsed.Ref).Scan(&dup); err != nil {
			return false, fmt.Errorf("could not check link, %w", err)
		}
		if dup > 0 {
			return false, &errs.Error{Code: errs.CodeConflict, Safe: true, Field: "url", Msg: fmt.Sprintf("Issue %d already links to %s.", issueID, parsed.Ref)}
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO links (issue_id, kind, ref, url, created_at) VALUES (?, ?, ?, ?, ?)`,
			issueID, string(parsed.Kind), parsed.Ref, parsed.URL, now)
		if err != nil {
			return false, fmt.Errorf("could not insert link, %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return false, err
		}
		l = Link{ID: id, IssueID: issueID, Kind: parsed.Kind, Ref: parsed.Ref, URL: parsed.URL, CreatedAt: parseTime(now)}
		if err := touchIssue(ctx, tx, issueID, now); err != nil {
			return false, err
		}
		return true, record(ctx, tx, changeRow{kind: LinkAdded, issueID: issueID,
			fields: map[string][2]any{"ref": {nil, parsed.Ref}, "url": {nil, parsed.URL}}})
	}, slog.Int64("issue", issueID), newID("link", &l.ID))
	return l, err
}

func (s *Store) RemoveLink(ctx context.Context, linkID int64) error {
	return s.write(ctx, "remove_link", func(tx *sql.Tx, now string) (bool, error) {
		var issueID int64
		var ref, url string
		err := tx.QueryRowContext(ctx, `SELECT issue_id, ref, url FROM links WHERE id = ?`, linkID).Scan(&issueID, &ref, &url)
		if errors.Is(err, sql.ErrNoRows) {
			return false, errs.New(errs.CodeNotFound, fmt.Sprintf("Link %d does not exist.", linkID))
		}
		if err != nil {
			return false, fmt.Errorf("could not find link, %w", err)
		}
		if _, err := liveIssue(ctx, tx, issueID); err != nil {
			return false, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM links WHERE id = ?`, linkID); err != nil {
			return false, fmt.Errorf("could not delete link, %w", err)
		}
		if err := touchIssue(ctx, tx, issueID, now); err != nil {
			return false, err
		}
		return true, record(ctx, tx, changeRow{kind: LinkRemoved, issueID: issueID,
			fields: map[string][2]any{"ref": {ref, nil}, "url": {url, nil}}})
	}, slog.Int64("link", linkID))
}

func (s *Store) issueLinks(ctx context.Context, issueID int64) ([]Link, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, issue_id, kind, ref, url, title, state, detail, checked_at, created_at
		FROM links WHERE issue_id = ? ORDER BY id`, issueID)
	if err != nil {
		return nil, fmt.Errorf("could not list links, %w", err)
	}
	defer rows.Close()
	var out []Link
	for rows.Next() {
		var l Link
		var kind, created string
		var title, state, detail, checked sql.NullString
		if err := rows.Scan(&l.ID, &l.IssueID, &kind, &l.Ref, &l.URL, &title, &state, &detail, &checked, &created); err != nil {
			return nil, fmt.Errorf("could not read link, %w", err)
		}
		l.Kind = links.Kind(kind)
		l.Title, l.State, l.Detail = title.String, state.String, detail.String
		if checked.Valid {
			l.CheckedAt = parseTime(checked.String)
		}
		l.CreatedAt = parseTime(created)
		out = append(out, l)
	}
	return out, rows.Err()
}
