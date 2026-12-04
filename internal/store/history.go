package store

import (
	"context"
	"database/sql"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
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
	CommentUpdated  ChangeKind = "comment_updated"
	CommentDeleted  ChangeKind = "comment_deleted"
	CommentRestored ChangeKind = "comment_restored"
	ProjectCreated  ChangeKind = "project_created"
	ProjectUpdated  ChangeKind = "project_updated"
	ProjectDeleted  ChangeKind = "project_deleted"
	ProjectRestored ChangeKind = "project_restored"
	PersonCreated   ChangeKind = "person_created"
	PersonUpdated   ChangeKind = "person_updated"
	PersonDeleted   ChangeKind = "person_deleted"
	PersonRestored  ChangeKind = "person_restored"
	RelationAdded   ChangeKind = "relation_added"
	RelationRemoved ChangeKind = "relation_removed"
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
// changes, PersonID only on person changes, and RelatedID only on relation
// changes, naming the other issue.
type Change struct {
	ID        int64
	Kind      ChangeKind
	IssueID   int64
	ProjectID int64
	PersonID  int64
	CommentID int64
	RelatedID int64
	Fields    map[string]FieldDiff
}

// FieldDiff is a field's value before and after; nil means empty.
type FieldDiff struct {
	Old any
	New any
}

type ctxVia struct{}
type ctxReason struct{}

// WithVia names the entry point a write came through, such as "cli" or
// "mcp:~/Projects/acme"; it is stored on the write's changeset.
func WithVia(ctx context.Context, via string) context.Context {
	return context.WithValue(ctx, ctxVia{}, via)
}

// CheckReason applies the rule every write applies to its reason, for a
// caller that takes one reason for several writes and wants to reject it once.
func CheckReason(reason string) error {
	_, err := singleLine("reason", "Reason", reason, false)
	return err
}

// CheckVia applies the rule every write applies to its entry point, for a
// caller that builds one from its own argument and names that argument.
func CheckVia(via string) error {
	_, err := singleLine("via", "Entry point", via, false)
	return err
}

// WithReason attaches a one-line reason to a write's changeset.
func WithReason(ctx context.Context, reason string) context.Context {
	return context.WithValue(ctx, ctxReason{}, reason)
}

// ViaOf and ReasonOf return what WithVia and WithReason put on ctx, unchecked,
// so a Service that sends its writes elsewhere can pass them on.
func ViaOf(ctx context.Context) string {
	via, _ := ctx.Value(ctxVia{}).(string)
	return via
}

func ReasonOf(ctx context.Context) string {
	reason, _ := ctx.Value(ctxReason{}).(string)
	return reason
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
	personID  int64
	commentID int64
	relatedID int64
	fields    map[string][2]any
}

// record adds c to the current write's changeset. Writes are serialized by
// the immediate transaction lock, so the newest changeset is this write's.
func record(ctx context.Context, tx *sql.Tx, c changeRow) error {
	if c.fields == nil {
		c.fields = map[string][2]any{}
	}
	// Invalid UTF-8 is written as U+FFFD: an old value can hold it from before
	// text was checked, and refusing it would block the edit that fixes it.
	fields, err := jsonv2.Marshal(c.fields, jsonv2.Deterministic(true), jsontext.AllowInvalidUTF8(true))
	if err != nil {
		return fmt.Errorf("could not encode fields, %w", err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO changes (changeset_id, kind, issue_id, project_id, person_id, comment_id, related_id, fields)
		VALUES ((SELECT MAX(id) FROM changesets), ?, ?, ?, ?, ?, ?, ?)`,
		string(c.kind), nullInt(c.issueID), nullInt(c.projectID), nullInt(c.personID), nullInt(c.commentID), nullInt(c.relatedID), string(fields))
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

// fields lists every field an issue change can carry, keyed by column name.
// A test keeps it in step with the issues table and the roles of issue_people.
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
		"waiting_on":    r.WaitingOn.orNil(),
		"owed_to":       r.OwedTo.orNil(),
		"due_on":        nullString(r.DueOn),
		"snoozed_until": nullString(r.SnoozedUntil),
		"today_since":   nullString(r.TodaySince),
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
		"color":       nullString(string(r.Color)),
		"closed_at":   nullString(r.ClosedAt),
	}
}

func (r personRow) fields() map[string]any {
	out := map[string]any{
		"name":          nullString(r.Name),
		"notes":         nullString(r.Notes),
		"private_notes": nullString(r.PrivateNotes),
	}
	for i, sv := range services {
		out[sv.field] = r.Identities[i].orNil()
	}
	return out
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

// historyView is what reading history allows.
func (s *Store) historyView() query.Definition {
	timeOps := []query.Operator{query.OpBefore, query.OpAfter, query.OpBeforeInc, query.OpAfterInc, query.OpOn}
	return query.Definition{
		Fields: map[string]query.Field{
			"issue_id":   {Kind: query.ID, Ops: []query.Operator{query.OpIs}, Column: "c.issue_id"},
			"project_id": {Kind: query.ID, Ops: []query.Operator{query.OpIs}, Column: "c.project_id"},
			"person_id":  {Kind: query.ID, Ops: []query.Operator{query.OpIs}, Column: "c.person_id"},
			"at":         {Kind: query.DateTime, Ops: timeOps, Column: "s.at"},
		},
		// Changesets in one second keep the order they were written in.
		Sorts:       map[string]query.SortKey{"at": {Expr: "s.at"}},
		DefaultSort: query.Sort{Field: "at", Direction: query.Asc},
		ID:          "s.id",
		Location:    s.now().Location(),
		FormatTime:  formatTime,
	}
}

// History returns the page of changesets the view asks for, each holding
// only the changes that match it. An issue's changes include its comments,
// labels and links; a deleted issue, project or person still has its history. Paging
// counts changesets, not changes.
func (s *Store) History(ctx context.Context, v query.View) (_ query.Page[Changeset], err error) {
	attrs := []slog.Attr{slog.String("op", "history")}
	var issueID, projectID, personID int64
	defer func() {
		s.logRead(ctx, "history", time.Now(), &err, slog.Int64("issue", issueID), slog.Int64("project", projectID), slog.Int64("person", personID))
	}()
	c, err := query.Compile(v, s.historyView())
	if err != nil {
		return query.Page[Changeset]{}, err
	}
	for _, f := range c.View.Filters {
		id, _ := query.ToID(f.Value)
		switch f.Field {
		case "issue_id":
			issueID = id
			if _, err := loadIssueRow(ctx, s.db, id); err != nil {
				return query.Page[Changeset]{}, asStoreError(err, attrs)
			}
		case "project_id":
			projectID = id
			if _, err := loadProjectRow(ctx, s.db, id); err != nil {
				return query.Page[Changeset]{}, asStoreError(err, attrs)
			}
		case "person_id":
			personID = id
			if _, err := loadPersonRow(ctx, s.db, id); err != nil {
				return query.Page[Changeset]{}, asStoreError(err, attrs)
			}
		}
	}

	from := ` FROM changes c JOIN changesets s ON s.id = c.changeset_id`
	where := ""
	if c.Where != "" {
		where = ` WHERE ` + c.Where
	}
	count := func() (int, error) {
		var n int
		err := s.db.QueryRowContext(ctx, `SELECT COUNT(DISTINCT s.id)`+from+where, c.Args...).Scan(&n)
		return n, err
	}
	fail := func(err error) (query.Page[Changeset], error) {
		return query.Page[Changeset]{}, errs.Unexpected(fmt.Errorf("could not read history, %w", err), attrs...)
	}
	if c.Skip() {
		total, err := count()
		if err != nil {
			return fail(err)
		}
		return query.NewPage([]Changeset{}, total, c.View), nil
	}

	// The page is chosen by changeset; the window count runs over the groups.
	pageQuery := `SELECT s.id, COUNT(*) OVER ()` + from + where + ` GROUP BY s.id ORDER BY ` + c.OrderBy
	args := c.Args
	if c.Limit > 0 {
		pageQuery += ` LIMIT ? OFFSET ?`
		args = append(slices.Clone(args), c.Limit, c.Offset)
	}
	rows, err := s.db.QueryContext(ctx, pageQuery, args...)
	if err != nil {
		return fail(err)
	}
	var ids []any
	total := 0
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id, &total); err != nil {
			rows.Close()
			return fail(err)
		}
		ids = append(ids, id)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return fail(err)
	}
	if len(ids) == 0 {
		if c.Offset > 0 {
			if total, err = count(); err != nil {
				return fail(err)
			}
		}
		return query.NewPage([]Changeset{}, total, c.View), nil
	}

	if where == "" {
		where = ` WHERE `
	} else {
		where += ` AND `
	}
	// Batches are runs of the page in order, so their rows concatenate in
	// order. Each repeats the view's arguments, since it carries the view's where.
	out := []Changeset{}
	for batch := range slices.Chunk(ids, batchSize) {
		changes := `SELECT s.id, s.at, s.op, s.via, s.reason, c.id, c.kind, c.issue_id, c.project_id, c.person_id, c.comment_id, c.related_id, c.fields` +
			from + where + `s.id IN (` + placeholders(len(batch)) + `) ORDER BY ` + c.OrderBy + `, c.id`
		if out, err = s.changesBatch(ctx, changes, append(slices.Clone(c.Args), batch...), out); err != nil {
			return query.Page[Changeset]{}, errs.Unexpected(err, attrs...)
		}
	}
	return query.NewPage(out, total, c.View), nil
}

// doingTime reads id's stretches of doing from history: each runs while the
// issue is doing and not deleted, so a change of status or a delete ends one,
// and a restore of an issue still doing begins another. A stretch still going
// runs to now.
func (s *Store) doingTime(ctx context.Context, id int64) (since time.Time, total time.Duration, err error) {
	rows, err := s.db.QueryContext(ctx, `SELECT cs.at, c.kind, c.fields ->> '$.status[1]'
		FROM changes c JOIN changesets cs ON cs.id = c.changeset_id
		WHERE c.issue_id = ? AND (c.fields -> '$.status' IS NOT NULL OR c.kind IN (?, ?))
		ORDER BY c.id`, id, IssueDeleted, IssueRestored)
	if err != nil {
		return time.Time{}, 0, fmt.Errorf("could not load status changes, %w", err)
	}
	defer rows.Close()
	var status Status
	deleted := false
	for rows.Next() {
		var at, kind string
		var newStatus sql.NullString
		if err := rows.Scan(&at, &kind, &newStatus); err != nil {
			return time.Time{}, 0, fmt.Errorf("could not load status changes, %w", err)
		}
		changed := parseTime(at)
		if !since.IsZero() {
			// A backward clock adjustment must not subtract earlier work.
			total += max(0, changed.Sub(since))
			since = time.Time{}
		}
		switch ChangeKind(kind) {
		case IssueDeleted:
			deleted = true
		case IssueRestored:
			deleted = false
		default:
			status = Status(newStatus.String)
		}
		if status == StatusDoing && !deleted {
			since = changed
		}
	}
	if err := rows.Err(); err != nil {
		return time.Time{}, 0, fmt.Errorf("could not load status changes, %w", err)
	}
	if !since.IsZero() {
		total += max(0, s.now().Sub(since))
	}
	return since, total, nil
}

// changesBatch reads one batch of a page's changes onto out, grouped by changeset.
func (s *Store) changesBatch(ctx context.Context, q string, args []any, out []Changeset) ([]Changeset, error) {
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("could not read history, %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var cs Changeset
		var ch Change
		var at, kind, fields string
		var via, reason sql.NullString
		var issue, project, person, comment, related sql.NullInt64
		if err := rows.Scan(&cs.ID, &at, &cs.Op, &via, &reason, &ch.ID, &kind, &issue, &project, &person, &comment, &related, &fields); err != nil {
			return nil, fmt.Errorf("could not read change, %w", err)
		}
		ch.Kind = ChangeKind(kind)
		ch.IssueID, ch.ProjectID, ch.PersonID, ch.CommentID, ch.RelatedID = issue.Int64, project.Int64, person.Int64, comment.Int64, related.Int64
		if ch.Fields, err = decodeFields(fields); err != nil {
			return nil, fmt.Errorf("could not decode change %d, %w", ch.ID, err)
		}
		// Rows are ordered by changeset, so a changeset's changes are adjacent.
		if n := len(out); n > 0 && out[n-1].ID == cs.ID {
			out[n-1].Changes = append(out[n-1].Changes, ch)
			continue
		}
		cs.At, cs.Via, cs.Reason, cs.Changes = parseTime(at), via.String, reason.String, []Change{ch}
		out = append(out, cs)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("could not read history, %w", err)
	}
	return out, nil
}

// decodeFields keeps whole numbers as int64, in lists too, so ids compare
// with the store's own types instead of arriving as float64.
func decodeFields(raw string) (map[string]FieldDiff, error) {
	var pairs map[string][2]jsontext.Value
	if err := jsonv2.Unmarshal([]byte(raw), &pairs); err != nil {
		return nil, err
	}
	out := make(map[string]FieldDiff, len(pairs))
	for k, p := range pairs {
		old, err := FieldValue(p[0])
		if err != nil {
			return nil, err
		}
		next, err := FieldValue(p[1])
		if err != nil {
			return nil, err
		}
		out[k] = FieldDiff{Old: old, New: next}
	}
	return out, nil
}

// FieldValue reads one value of a change's fields as history returns it, for
// a Service that reads history from elsewhere.
func FieldValue(raw jsontext.Value) (any, error) {
	switch raw.Kind() {
	case '0':
		if i, err := strconv.ParseInt(string(raw), 10, 64); err == nil {
			return i, nil
		}
		return strconv.ParseFloat(string(raw), 64)
	case '[':
		var items []jsontext.Value
		if err := jsonv2.Unmarshal(raw, &items); err != nil {
			return nil, err
		}
		out := make([]any, len(items))
		for i, item := range items {
			v, err := FieldValue(item)
			if err != nil {
				return nil, err
			}
			out[i] = v
		}
		return out, nil
	}
	var v any
	err := jsonv2.Unmarshal(raw, &v)
	return v, err
}
