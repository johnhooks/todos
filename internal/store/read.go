package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
)

// IssueDetail is one issue with everything attached to it.
type IssueDetail struct {
	Issue
	Parent    *Issue
	SubIssues []Issue
	Links     []Link
	Comments  []Comment
	Relations []Relation
	// DoingSince is when the current stretch of doing began, zero when the
	// issue is not doing; DoingTime sums every stretch, the current one to now.
	DoingSince time.Time
	DoingTime  time.Duration
}

const (
	issueColumns = `i.revision, i.id, i.parent_id, i.project_id, COALESCE(p.name, ''), i.title, i.notes, i.status,
	i.priority, i.due_on, i.snoozed_until, i.today_since, i.source, i.created_at, i.updated_at, i.closed_at, i.deleted_at,
	(SELECT COUNT(*) FROM issues c WHERE c.parent_id = i.id AND c.deleted_at IS NULL),
	(SELECT COUNT(*) FROM issues c WHERE c.parent_id = i.id AND c.deleted_at IS NULL AND c.status IN ('done','dropped'))`
	issueFrom   = ` FROM issues i LEFT JOIN projects p ON p.id = i.project_id`
	issueSelect = `SELECT ` + issueColumns + issueFrom
)

// scanIssue reads the columns of issueSelect, then any extra into extra.
func scanIssue(sc interface{ Scan(...any) error }, extra ...any) (Issue, error) {
	var is Issue
	var parent, project sql.NullInt64
	var status, created, updated string
	var priority int
	var due, snooze, today, closed, deleted sql.NullString
	err := sc.Scan(append([]any{&is.Revision, &is.ID, &parent, &project, &is.ProjectName, &is.Title, &is.Notes, &status, &priority,
		&due, &snooze, &today, &is.Source, &created, &updated, &closed, &deleted, &is.SubIssueCount, &is.SubIssueClosedCount}, extra...)...)
	if err != nil {
		return is, err
	}
	is.ParentID, is.ProjectID = parent.Int64, project.Int64
	is.Status = Status(status)
	is.Priority = priorityNames[priority]
	is.DueOn, is.SnoozedUntil = due.String, snooze.String
	is.TodaySince = today.String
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
	people, err := s.peopleFor(ctx, []int64{id})
	if err != nil {
		return is, errs.Unexpected(err, slog.Int64("issue", id))
	}
	is.WaitingOn, is.OwedTo = people[id].waitingOn, people[id].owedTo
	blockers, err := s.blockersFor(ctx, []int64{id})
	if err != nil {
		return is, errs.Unexpected(err, slog.Int64("issue", id))
	}
	is.BlockedBy = blockers[id]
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
	sub := query.View{Filters: []query.Filter{
		query.Is("parent_id", id),
		query.IsAny("status", Statuses()),
		query.IsAny("snoozed", []bool{true, false}),
		query.Is("deleted", !is.DeletedAt.IsZero()),
	}, PerPage: query.EveryMatch}
	page, err := s.listIssues(ctx, sub)
	if err != nil {
		return fail(err)
	}
	d.SubIssues = page.Items
	if d.Links, err = s.issueLinks(ctx, id); err != nil {
		return fail(err)
	}
	if d.Comments, err = s.comments(ctx, id); err != nil {
		return fail(err)
	}
	if d.Relations, err = s.relationsFor(ctx, id); err != nil {
		return fail(err)
	}
	if d.DoingSince, d.DoingTime, err = s.doingTime(ctx, id); err != nil {
		return fail(err)
	}
	return d, nil
}

// ListIssues returns the page of issues the view asks for; see issueView for
// its fields.
func (s *Store) ListIssues(ctx context.Context, v query.View) (_ query.Page[Issue], err error) {
	defer s.logRead(ctx, "list_issues", time.Now(), &err)
	return s.listIssues(ctx, v)
}

func (s *Store) listIssues(ctx context.Context, v query.View) (query.Page[Issue], error) {
	attrs := []slog.Attr{slog.String("op", "list_issues")}
	c, err := query.Compile(v, s.issueView())
	if err != nil {
		return query.Page[Issue]{}, err
	}
	where := ""
	if c.Where != "" {
		where = " WHERE " + c.Where
	}
	if c.Skip() {
		total, err := s.countIssues(ctx, where, c.Args)
		return query.NewPage([]Issue{}, total, c.View), err
	}

	// The window count is taken before LIMIT, so the total and the page come
	// from one statement and always agree.
	q := `SELECT ` + issueColumns + `, COUNT(*) OVER ()` + issueFrom + where + " ORDER BY " + c.OrderBy
	args := c.Args
	if c.Limit > 0 {
		q += " LIMIT ? OFFSET ?"
		args = append(slices.Clone(args), c.Limit, c.Offset)
	}
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return query.Page[Issue]{}, errs.Unexpected(fmt.Errorf("could not list issues, %w", err), attrs...)
	}
	defer rows.Close()

	out := []Issue{}
	var ids []int64
	total := 0
	for rows.Next() {
		is, err := scanIssue(rows, &total)
		if err != nil {
			return query.Page[Issue]{}, errs.Unexpected(fmt.Errorf("could not read issue, %w", err), attrs...)
		}
		out = append(out, is)
		ids = append(ids, is.ID)
	}
	if err := rows.Err(); err != nil {
		return query.Page[Issue]{}, errs.Unexpected(fmt.Errorf("could not list issues, %w", err), attrs...)
	}
	// A page past the end has no rows to carry the count.
	if len(out) == 0 && c.Offset > 0 {
		if total, err = s.countIssues(ctx, where, c.Args); err != nil {
			return query.Page[Issue]{}, err
		}
	}

	labels, err := s.labelsFor(ctx, ids)
	if err != nil {
		return query.Page[Issue]{}, errs.Unexpected(err, attrs...)
	}
	people, err := s.peopleFor(ctx, ids)
	if err != nil {
		return query.Page[Issue]{}, errs.Unexpected(err, attrs...)
	}
	blockers, err := s.blockersFor(ctx, ids)
	if err != nil {
		return query.Page[Issue]{}, errs.Unexpected(err, attrs...)
	}
	for i := range out {
		id := out[i].ID
		out[i].Labels, out[i].BlockedBy = labels[id], blockers[id]
		out[i].WaitingOn, out[i].OwedTo = people[id].waitingOn, people[id].owedTo
	}
	return query.NewPage(out, total, c.View), nil
}

func (s *Store) countIssues(ctx context.Context, where string, args []any) (int, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM issues i`+where, args...).Scan(&n); err != nil {
		return 0, errs.Unexpected(fmt.Errorf("could not count issues, %w", err), slog.String("op", "list_issues"))
	}
	return n, nil
}

// batchSize is how many ids a per-page loader binds at once, well under
// SQLite's limit on bound variables however large the page.
const batchSize = 500

func anys[T any](xs []T) []any {
	out := make([]any, len(xs))
	for i, x := range xs {
		out[i] = x
	}
	return out
}

func (s *Store) labelsFor(ctx context.Context, ids []int64) (map[int64][]string, error) {
	out := map[int64][]string{}
	for batch := range slices.Chunk(ids, batchSize) {
		if err := s.labelsBatch(ctx, batch, out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *Store) labelsBatch(ctx context.Context, ids []int64, out map[int64][]string) error {
	rows, err := s.db.QueryContext(ctx, `SELECT il.issue_id, l.name FROM issue_labels il JOIN labels l ON l.id = il.label_id
		WHERE il.issue_id IN (`+placeholders(len(ids))+`) ORDER BY l.name`, anys(ids)...)
	if err != nil {
		return fmt.Errorf("could not load labels, %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return fmt.Errorf("could not read label, %w", err)
		}
		out[id] = append(out[id], name)
	}
	return rows.Err()
}

// issuePeople is who one issue waits on and who it is owed to.
type issuePeople struct {
	waitingOn, owedTo []PersonRef
}

func (s *Store) peopleFor(ctx context.Context, ids []int64) (map[int64]issuePeople, error) {
	out := map[int64]issuePeople{}
	for batch := range slices.Chunk(ids, batchSize) {
		if err := s.peopleBatch(ctx, batch, out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *Store) peopleBatch(ctx context.Context, ids []int64, out map[int64]issuePeople) error {
	rows, err := s.db.QueryContext(ctx, `SELECT ip.issue_id, ip.role, p.id, p.name FROM issue_people ip JOIN people p ON p.id = ip.person_id
		WHERE ip.issue_id IN (`+placeholders(len(ids))+`) ORDER BY p.name_key`, anys(ids)...)
	if err != nil {
		return fmt.Errorf("could not load people on issues, %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var role string
		var ref PersonRef
		if err := rows.Scan(&id, &role, &ref.ID, &ref.Name); err != nil {
			return fmt.Errorf("could not read person on issue, %w", err)
		}
		ps := out[id]
		if role == roleWaitingOn {
			ps.waitingOn = append(ps.waitingOn, ref)
		} else {
			ps.owedTo = append(ps.owedTo, ref)
		}
		out[id] = ps
	}
	return rows.Err()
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
