package store

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"todos/internal/errs"
)

type ChangeKind string

const (
	IssueCreated    ChangeKind = "issue_created"
	IssueUpdated    ChangeKind = "issue_updated"
	IssueDeleted    ChangeKind = "issue_deleted"
	IssueRestored   ChangeKind = "issue_restored"
	LabelAdded      ChangeKind = "label_added"
	LabelRemoved    ChangeKind = "label_removed"
	LinkAdded       ChangeKind = "link_added"
	LinkRemoved     ChangeKind = "link_removed"
	CommentAdded    ChangeKind = "comment_added"
	CommentDeleted  ChangeKind = "comment_deleted"
	CommentRestored ChangeKind = "comment_restored"
	ProjectCreated  ChangeKind = "project_created"
	ProjectUpdated  ChangeKind = "project_updated"
	ProjectDeleted  ChangeKind = "project_deleted"
	ProjectRestored ChangeKind = "project_restored"
)

// Changeset is one write: what it was, when, where it came from and why,
// with the changes it made.
type Changeset struct {
	ID      int64
	At      time.Time
	Op      string
	Via     string
	Reason  string
	Changes []Change
}

// Change is what a write did to one record. ProjectID is set only on project
// changes.
type Change struct {
	ID        int64
	Kind      ChangeKind
	IssueID   int64
	ProjectID int64
	CommentID int64
	Fields    map[string]FieldDiff
}

// FieldDiff is a field's value before and after; nil means empty.
type FieldDiff struct {
	Old any
	New any
}

// HistoryFilter narrows History. Set fields combine; none returns everything.
type HistoryFilter struct {
	IssueID   int64
	ProjectID int64
	Since     time.Time
}

type ctxVia struct{}
type ctxReason struct{}

// WithVia names the entry point a write came through, such as "cli" or
// "mcp:~/Projects/acme"; it is stored on the write's changeset.
func WithVia(ctx context.Context, via string) context.Context {
	return context.WithValue(ctx, ctxVia{}, via)
}

// WithReason attaches a one-line reason to a write's changeset.
func WithReason(ctx context.Context, reason string) context.Context {
	return context.WithValue(ctx, ctxReason{}, reason)
}

// provenance returns the validated entry point and reason carried by ctx.
func provenance(ctx context.Context) (via, reason string, err error) {
	via, _ = ctx.Value(ctxVia{}).(string)
	reason, _ = ctx.Value(ctxReason{}).(string)
	if via, err = singleLine("via", "Entry point", via, false); err != nil {
		return "", "", err
	}
	if reason, err = singleLine("reason", "Reason", reason, false); err != nil {
		return "", "", err
	}
	return via, reason, nil
}

// openChangeset starts the changeset for a write; a write that changes nothing
// rolls back and takes it with it.
func openChangeset(ctx context.Context, tx *sql.Tx, op, now, via, reason string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO changesets (at, op, via, reason) VALUES (?, ?, ?, ?)`,
		now, op, nullString(via), nullString(reason))
	if err != nil {
		return fmt.Errorf("could not open changeset, %w", err)
	}
	return nil
}

// changeRow is what a write records about one record; fields maps a field
// to [old, new].
type changeRow struct {
	kind      ChangeKind
	issueID   int64
	projectID int64
	commentID int64
	fields    map[string][2]any
}

// record adds c to the current write's changeset. Writes are serialized by
// the immediate transaction lock, so the newest changeset is this write's.
func record(ctx context.Context, tx *sql.Tx, c changeRow) error {
	if c.fields == nil {
		c.fields = map[string][2]any{}
	}
	fields, err := json.Marshal(c.fields)
	if err != nil {
		return fmt.Errorf("could not encode fields, %w", err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO changes (changeset_id, kind, issue_id, project_id, comment_id, fields)
		VALUES ((SELECT MAX(id) FROM changesets), ?, ?, ?, ?, ?)`,
		string(c.kind), nullInt(c.issueID), nullInt(c.projectID), nullInt(c.commentID), string(fields))
	if err != nil {
		return fmt.Errorf("could not record %s, %w", c.kind, err)
	}
	return nil
}

// pruneChangesets removes changesets a purge left without changes, the
// purge's own included.
func pruneChangesets(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM changesets
		WHERE NOT EXISTS (SELECT 1 FROM changes c WHERE c.changeset_id = changesets.id)`)
	if err != nil {
		return fmt.Errorf("could not prune changesets, %w", err)
	}
	return nil
}

// fields lists every column an issue change can carry, keyed by column name.
// A test keeps it in step with the issues table.
func (r issueRow) fields() map[string]any {
	priority := any(nil)
	if r.Priority != 0 {
		priority = string(priorityNames[r.Priority])
	}
	return map[string]any{
		"parent_id":     nullInt(r.ParentID),
		"project_id":    nullInt(r.ProjectID),
		"title":         nullString(r.Title),
		"notes":         nullString(r.Notes),
		"status":        nullString(string(r.Status)),
		"priority":      priority,
		"waiting_on":    nullString(r.WaitingOn),
		"owed_to":       nullString(r.OwedTo),
		"due_on":        nullString(r.DueOn),
		"snoozed_until": nullString(r.SnoozedUntil),
		"source":        nullString(r.Source),
		"closed_at":     nullString(r.ClosedAt),
	}
}

func (r projectRow) fields() map[string]any {
	return map[string]any{
		"name":        nullString(r.Name),
		"description": nullString(r.Description),
		"status":      nullString(string(r.Status)),
		"target_on":   nullString(r.TargetOn),
		"closed_at":   nullString(r.ClosedAt),
	}
}

// diffFields returns [old, new] for every field whose value differs.
func diffFields(old, new map[string]any) map[string][2]any {
	out := map[string][2]any{}
	for k, nv := range new {
		if ov := old[k]; ov != nv {
			out[k] = [2]any{ov, nv}
		}
	}
	return out
}

// History returns changesets oldest first, each holding only the changes
// that match f. An issue's changes include its comments, labels and links;
// a deleted issue or project still has its history.
func (s *Store) History(ctx context.Context, f HistoryFilter) (_ []Changeset, err error) {
	defer s.logRead(ctx, "history", time.Now(), &err, slog.Int64("issue", f.IssueID), slog.Int64("project", f.ProjectID))
	attrs := []slog.Attr{slog.String("op", "history")}
	var where []string
	var args []any
	if f.IssueID != 0 {
		if _, err := loadIssueRow(ctx, s.db, f.IssueID); err != nil {
			return nil, asStoreError(err, attrs)
		}
		where, args = append(where, `c.issue_id = ?`), append(args, f.IssueID)
	}
	if f.ProjectID != 0 {
		if _, err := loadProjectRow(ctx, s.db, f.ProjectID); err != nil {
			return nil, asStoreError(err, attrs)
		}
		where, args = append(where, `c.project_id = ?`), append(args, f.ProjectID)
	}
	if !f.Since.IsZero() {
		where, args = append(where, `s.at >= ?`), append(args, formatTime(f.Since))
	}
	query := `SELECT s.id, s.at, s.op, s.via, s.reason, c.id, c.kind, c.issue_id, c.project_id, c.comment_id, c.fields
		FROM changes c JOIN changesets s ON s.id = c.changeset_id`
	if len(where) > 0 {
		query += ` WHERE ` + strings.Join(where, " AND ")
	}
	rows, err := s.db.QueryContext(ctx, query+` ORDER BY c.id`, args...)
	if err != nil {
		return nil, errs.Unexpected(fmt.Errorf("could not read history, %w", err), attrs...)
	}
	defer rows.Close()

	var out []Changeset
	for rows.Next() {
		var cs Changeset
		var c Change
		var at, kind, fields string
		var via, reason sql.NullString
		var issue, project, comment sql.NullInt64
		if err := rows.Scan(&cs.ID, &at, &cs.Op, &via, &reason, &c.ID, &kind, &issue, &project, &comment, &fields); err != nil {
			return nil, errs.Unexpected(fmt.Errorf("could not read change, %w", err), attrs...)
		}
		c.Kind = ChangeKind(kind)
		c.IssueID, c.ProjectID, c.CommentID = issue.Int64, project.Int64, comment.Int64
		if c.Fields, err = decodeFields(fields); err != nil {
			return nil, errs.Unexpected(fmt.Errorf("could not decode change %d, %w", c.ID, err), attrs...)
		}
		// Change ids rise with changeset ids, so a changeset's rows are adjacent.
		if n := len(out); n > 0 && out[n-1].ID == cs.ID {
			out[n-1].Changes = append(out[n-1].Changes, c)
			continue
		}
		cs.At, cs.Via, cs.Reason, cs.Changes = parseTime(at), via.String, reason.String, []Change{c}
		out = append(out, cs)
	}
	if err := rows.Err(); err != nil {
		return nil, errs.Unexpected(fmt.Errorf("could not read history, %w", err), attrs...)
	}
	return out, nil
}

// decodeFields keeps whole numbers as int64 so ids compare with the store's
// own types instead of arriving as float64.
func decodeFields(raw string) (map[string]FieldDiff, error) {
	dec := json.NewDecoder(bytes.NewReader([]byte(raw)))
	dec.UseNumber()
	var pairs map[string][2]any
	if err := dec.Decode(&pairs); err != nil {
		return nil, err
	}
	out := make(map[string]FieldDiff, len(pairs))
	for k, p := range pairs {
		out[k] = FieldDiff{Old: number(p[0]), New: number(p[1])}
	}
	return out, nil
}

func number(v any) any {
	if n, ok := v.(json.Number); ok {
		if i, err := n.Int64(); err == nil {
			return i
		}
		f, _ := n.Float64()
		return f
	}
	return v
}
