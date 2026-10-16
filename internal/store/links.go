package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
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
		if _, err := liveIssue(ctx, tx, issueID); err != nil {
			return false, err
		}
		parsed, err := parseLink(input)
		if err != nil {
			return false, err
		}
		if l, err = insertLink(ctx, tx, issueID, parsed, now); err != nil {
			return false, err
		}
		return true, touchIssue(ctx, tx, issueID, now)
	}, slog.Int64("issue", issueID), newID("link", &l.ID))
	return l, err
}

// parseLink names the input in its rejection so a command given several
// links says which one failed. %q keeps a control character from reaching
// the terminal raw.
func parseLink(input string) (links.Link, error) {
	parsed, err := links.Parse(input)
	if err != nil {
		return links.Link{}, errs.Field("url", fmt.Sprintf("Link %q is not a URL or an absolute path.", strings.TrimSpace(input)))
	}
	return parsed, nil
}

// insertLink holds the rows every added link writes, so a link added on its
// own and one added with a new issue leave the same history.
func insertLink(ctx context.Context, tx *sql.Tx, issueID int64, parsed links.Link, now string) (Link, error) {
	var dup int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM links WHERE issue_id = ? AND ref = ?`, issueID, parsed.Ref).Scan(&dup); err != nil {
		return Link{}, fmt.Errorf("could not check link, %w", err)
	}
	if dup > 0 {
		return Link{}, &errs.Error{Code: errs.CodeConflict, Safe: true, Field: "url", Msg: fmt.Sprintf("Issue %d already links to %s.", issueID, parsed.Ref)}
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO links (issue_id, kind, ref, url, created_at) VALUES (?, ?, ?, ?, ?)`,
		issueID, string(parsed.Kind), parsed.Ref, parsed.URL, now)
	if err != nil {
		return Link{}, fmt.Errorf("could not insert link, %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Link{}, err
	}
	l := Link{ID: id, IssueID: issueID, Kind: parsed.Kind, Ref: parsed.Ref, URL: parsed.URL, CreatedAt: parseTime(now)}
	return l, record(ctx, tx, changeRow{kind: LinkAdded, issueID: issueID,
		fields: map[string][2]any{"ref": {nil, parsed.Ref}, "url": {nil, parsed.URL}}})
}

// RemoveLink takes the link named by a URL, path or ref off one issue,
// matched as links.Ref matches, and returns it.
func (s *Store) RemoveLink(ctx context.Context, issueID int64, input string) (Link, error) {
	var l Link
	err := s.write(ctx, "remove_link", func(tx *sql.Tx, now string) (bool, error) {
		if _, err := liveIssue(ctx, tx, issueID); err != nil {
			return false, err
		}
		ref := links.Ref(input)
		var kind, created string
		err := tx.QueryRowContext(ctx, `SELECT id, kind, ref, url, created_at FROM links WHERE issue_id = ? AND ref = ?`, issueID, ref).
			Scan(&l.ID, &kind, &l.Ref, &l.URL, &created)
		if errors.Is(err, sql.ErrNoRows) {
			return false, errs.New(errs.CodeNotFound, fmt.Sprintf("Issue %d has no link to %s.", issueID, ref))
		}
		if err != nil {
			return false, fmt.Errorf("could not find link, %w", err)
		}
		l.IssueID, l.Kind, l.CreatedAt = issueID, links.Kind(kind), parseTime(created)
		if _, err := tx.ExecContext(ctx, `DELETE FROM links WHERE id = ?`, l.ID); err != nil {
			return false, fmt.Errorf("could not delete link, %w", err)
		}
		if err := touchIssue(ctx, tx, issueID, now); err != nil {
			return false, err
		}
		return true, record(ctx, tx, changeRow{kind: LinkRemoved, issueID: issueID,
			fields: map[string][2]any{"ref": {l.Ref, nil}, "url": {l.URL, nil}}})
	}, slog.Int64("issue", issueID))
	return l, err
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
