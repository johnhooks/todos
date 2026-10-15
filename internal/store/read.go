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

// IssueDetail is one issue with everything attached to it.
type IssueDetail struct {
	Issue
	Parent    *Issue
	SubIssues []Issue
	Links     []Link
	Comments  []Comment
}

// IssueFilter narrows ListIssues. Zero values do not filter, except Statuses,
// which defaults to open and waiting, IncludeSnoozed, which defaults to hiding
// issues snoozed past today, and Deleted, which defaults to live issues only.
type IssueFilter struct {
	Statuses       []Status
	Text           string
	DueOnOrBefore  string
	ParentID       int64 // direct sub-issues of this issue
	TopLevel       bool  // only issues without a parent
	ProjectID      int64
	Labels         []string // issues carrying all of them
	Person         string   // waiting on or owed to, ignoring case
	Priorities     []Priority
	LinkRef        string // a ref or anything links.Parse recognises
	ClosedSince    time.Time
	IncludeSnoozed bool
	// Only deleted issues, of every status unless Statuses is set, since they
	// are listed to be restored or purged.
	Deleted bool
}

const issueSelect = `SELECT i.id, i.parent_id, i.project_id, COALESCE(p.name, ''), i.title, i.notes, i.status,
	i.priority, i.waiting_on, i.owed_to, i.due_on, i.snoozed_until, i.source, i.created_at, i.updated_at, i.closed_at, i.deleted_at,
	(SELECT COUNT(*) FROM issues c WHERE c.parent_id = i.id AND c.deleted_at IS NULL),
	(SELECT COUNT(*) FROM issues c WHERE c.parent_id = i.id AND c.deleted_at IS NULL AND c.status IN ('done','dropped'))
	FROM issues i LEFT JOIN projects p ON p.id = i.project_id`

const issueOrder = ` ORDER BY i.priority = 0, i.priority, i.due_on IS NULL, i.due_on, i.created_at, i.id`

func scanIssue(sc interface{ Scan(...any) error }) (Issue, error) {
	var is Issue
	var parent, project sql.NullInt64
	var status, created, updated string
	var priority int
	var waiting, owed, due, snooze, closed, deleted sql.NullString
	err := sc.Scan(&is.ID, &parent, &project, &is.ProjectName, &is.Title, &is.Notes, &status, &priority,
		&waiting, &owed, &due, &snooze, &is.Source, &created, &updated, &closed, &deleted, &is.SubIssues, &is.SubIssuesClosed)
	if err != nil {
		return is, err
	}
	is.ParentID, is.ProjectID = parent.Int64, project.Int64
	is.Status = Status(status)
	is.Priority = priorityNames[priority]
	is.WaitingOn, is.OwedTo, is.DueOn, is.SnoozedUntil = waiting.String, owed.String, due.String, snooze.String
	is.CreatedAt, is.UpdatedAt = parseTime(created), parseTime(updated)
	if closed.Valid {
		is.ClosedAt = parseTime(closed.String)
	}
	if deleted.Valid {
		is.DeletedAt = parseTime(deleted.String)
	}
	return is, nil
}

func (s *Store) issue(ctx context.Context, id int64) (Issue, error) {
	is, err := scanIssue(s.db.QueryRowContext(ctx, issueSelect+` WHERE i.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return is, issueNotFound(id)
	}
	if err != nil {
		return is, errs.Unexpected(fmt.Errorf("could not get issue, %w", err), slog.Int64("issue", id))
	}
	labels, err := s.labelsFor(ctx, []int64{id})
	if err != nil {
		return is, errs.Unexpected(err, slog.Int64("issue", id))
	}
	is.Labels = labels[id]
	return is, nil
}

func (s *Store) GetIssue(ctx context.Context, id int64) (_ IssueDetail, err error) {
	defer s.logRead(ctx, "get_issue", time.Now(), &err, slog.Int64("issue", id))
	is, err := s.issue(ctx, id)
	if err != nil {
		return IssueDetail{}, err
	}
	d := IssueDetail{Issue: is}
	fail := func(err error) (IssueDetail, error) {
		return IssueDetail{}, asStoreError(err, []slog.Attr{slog.String("op", "get_issue"), slog.Int64("issue", id)})
	}
	if is.ParentID != 0 {
		parent, err := s.issue(ctx, is.ParentID)
		if err != nil {
			return fail(err)
		}
		d.Parent = &parent
	}
	// A deleted issue's sub-issues were all deleted with it or before it.
	sub := IssueFilter{ParentID: id, Statuses: allStatuses, IncludeSnoozed: true, Deleted: !is.DeletedAt.IsZero()}
	if d.SubIssues, err = s.listIssues(ctx, sub); err != nil {
		return fail(err)
	}
	if d.Links, err = s.issueLinks(ctx, id); err != nil {
		return fail(err)
	}
	if d.Comments, err = s.comments(ctx, id); err != nil {
		return fail(err)
	}
	return d, nil
}

var allStatuses = []Status{StatusOpen, StatusWaiting, StatusDone, StatusDropped}

func (s *Store) ListIssues(ctx context.Context, f IssueFilter) (_ []Issue, err error) {
	defer s.logRead(ctx, "list_issues", time.Now(), &err)
	return s.listIssues(ctx, f)
}

func (s *Store) listIssues(ctx context.Context, f IssueFilter) ([]Issue, error) {
	var where []string
	var args []any
	add := func(clause string, a ...any) {
		where = append(where, clause)
		args = append(args, a...)
	}

	statuses := f.Statuses
	if len(statuses) == 0 {
		statuses = []Status{StatusOpen, StatusWaiting}
		if f.Deleted {
			statuses = allStatuses
		}
	}
	if f.Deleted {
		add(`i.deleted_at IS NOT NULL`)
	} else {
		add(`i.deleted_at IS NULL`)
	}
	sargs := make([]any, len(statuses))
	for i, st := range statuses {
		sargs[i] = string(st)
	}
	add(`i.status IN (`+placeholders(len(sargs))+`)`, sargs...)

	if f.Text != "" {
		like := "%" + escapeLike(f.Text) + "%"
		add(`(i.title LIKE ? ESCAPE '\' OR i.notes LIKE ? ESCAPE '\')`, like, like)
	}
	if f.DueOnOrBefore != "" {
		if err := validDate("due_on", "Due date", f.DueOnOrBefore); err != nil {
			return nil, err
		}
		add(`i.due_on <= ?`, f.DueOnOrBefore)
	}
	if f.ParentID != 0 {
		add(`i.parent_id = ?`, f.ParentID)
	}
	if f.TopLevel {
		add(`i.parent_id IS NULL`)
	}
	if f.ProjectID != 0 {
		add(`i.project_id = ?`, f.ProjectID)
	}
	for _, l := range f.Labels {
		add(`EXISTS (SELECT 1 FROM issue_labels il JOIN labels l ON l.id = il.label_id WHERE il.issue_id = i.id AND l.name = ?)`, strings.TrimSpace(l))
	}
	if f.Person != "" {
		p := strings.TrimSpace(f.Person)
		add(`(i.waiting_on = ? COLLATE NOCASE OR i.owed_to = ? COLLATE NOCASE)`, p, p)
	}
	if len(f.Priorities) > 0 {
		pargs := make([]any, len(f.Priorities))
		for i, p := range f.Priorities {
			n, err := priorityNumber(p)
			if err != nil {
				return nil, err
			}
			pargs[i] = n
		}
		add(`i.priority IN (`+placeholders(len(pargs))+`)`, pargs...)
	}
	if f.LinkRef != "" {
		ref := strings.TrimSpace(f.LinkRef)
		if parsed, err := links.Parse(ref); err == nil {
			ref = parsed.Ref
		}
		add(`EXISTS (SELECT 1 FROM links k WHERE k.issue_id = i.id AND k.ref = ?)`, ref)
	}
	if !f.ClosedSince.IsZero() {
		add(`i.closed_at >= ?`, formatTime(f.ClosedSince))
	}
	if !f.IncludeSnoozed {
		add(`(i.snoozed_until IS NULL OR i.snoozed_until <= ?)`, s.today())
	}

	query := issueSelect + ` WHERE ` + strings.Join(where, " AND ") + issueOrder
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errs.Unexpected(fmt.Errorf("could not list issues, %w", err), slog.String("op", "list_issues"))
	}
	defer rows.Close()

	var out []Issue
	var ids []int64
	for rows.Next() {
		is, err := scanIssue(rows)
		if err != nil {
			return nil, errs.Unexpected(fmt.Errorf("could not read issue, %w", err), slog.String("op", "list_issues"))
		}
		out = append(out, is)
		ids = append(ids, is.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, errs.Unexpected(fmt.Errorf("could not list issues, %w", err), slog.String("op", "list_issues"))
	}

	labels, err := s.labelsFor(ctx, ids)
	if err != nil {
		return nil, errs.Unexpected(err, slog.String("op", "list_issues"))
	}
	for i := range out {
		out[i].Labels = labels[out[i].ID]
	}
	return out, nil
}

func (s *Store) labelsFor(ctx context.Context, ids []int64) (map[int64][]string, error) {
	out := map[int64][]string{}
	if len(ids) == 0 {
		return out, nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := s.db.QueryContext(ctx, `SELECT il.issue_id, l.name FROM issue_labels il JOIN labels l ON l.id = il.label_id
		WHERE il.issue_id IN (`+placeholders(len(args))+`) ORDER BY l.name`, args...)
	if err != nil {
		return nil, fmt.Errorf("could not load labels, %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, fmt.Errorf("could not read label, %w", err)
		}
		out[id] = append(out[id], name)
	}
	return out, rows.Err()
}

func (s *Store) comments(ctx context.Context, issueID int64) ([]Comment, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, issue_id, body, created_at FROM comments WHERE issue_id = ? AND deleted_at IS NULL ORDER BY id`, issueID)
	if err != nil {
		return nil, fmt.Errorf("could not list comments, %w", err)
	}
	defer rows.Close()
	var out []Comment
	for rows.Next() {
		var c Comment
		var created string
		if err := rows.Scan(&c.ID, &c.IssueID, &c.Body, &created); err != nil {
			return nil, fmt.Errorf("could not read comment, %w", err)
		}
		c.CreatedAt = parseTime(created)
		out = append(out, c)
	}
	return out, rows.Err()
}

func placeholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
