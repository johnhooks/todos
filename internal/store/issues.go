package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"todos/internal/errs"
)

type Status string

const (
	StatusOpen    Status = "open"
	StatusWaiting Status = "waiting"
	StatusDone    Status = "done"
	StatusDropped Status = "dropped"
)

// Statuses is every status, in the order lists and messages give them.
func Statuses() []Status { return []Status{StatusOpen, StatusWaiting, StatusDone, StatusDropped} }

func (s Status) valid() bool { return slices.Contains(Statuses(), s) }

func (s Status) closed() bool { return s == StatusDone || s == StatusDropped }

type Priority string

const (
	PriorityNone   Priority = "none"
	PriorityUrgent Priority = "urgent"
	PriorityHigh   Priority = "high"
	PriorityMedium Priority = "medium"
	PriorityLow    Priority = "low"
)

// Stored as Linear numbers priority: 0 none, 1 urgent to 4 low.
var priorityNumbers = map[Priority]int{
	PriorityNone: 0, "": 0, PriorityUrgent: 1, PriorityHigh: 2, PriorityMedium: 3, PriorityLow: 4,
}

var priorityNames = [...]Priority{PriorityNone, PriorityUrgent, PriorityHigh, PriorityMedium, PriorityLow}

// Priorities is every priority, most urgent first and none last.
func Priorities() []Priority { return append(slices.Clone(priorityNames[1:]), PriorityNone) }

func priorityNumber(p Priority) (int, error) {
	n, ok := priorityNumbers[p]
	if !ok {
		return 0, errs.Field("priority", "Priority must be urgent, high, medium, low or none.")
	}
	return n, nil
}

type Issue struct {
	ID                  int64
	ParentID            int64
	ProjectID           int64
	ProjectName         string
	Title               string
	Notes               string
	Status              Status
	Priority            Priority
	WaitingOn           string
	OwedTo              string
	DueOn               string
	SnoozedUntil        string
	Source              string
	CreatedAt           time.Time
	UpdatedAt           time.Time
	ClosedAt            time.Time // zero while open or waiting
	DeletedAt           time.Time // zero while live
	Labels              []string
	BlockedBy           []int64 // live open or waiting issues that block it
	SubIssueCount       int     // live sub-issues
	SubIssueClosedCount int
}

type NewIssue struct {
	Title        string
	Notes        string
	Status       Status // default open
	Priority     Priority
	WaitingOn    string
	OwedTo       string
	DueOn        string
	SnoozedUntil string
	Source       string
	ParentID     int64
	// nil takes the parent's project; a pointer to 0 means no project.
	ProjectID *int64
	Links     []string // URLs or paths, added in the same write
}

// IssuePatch changes only the fields that are set. A pointer to the zero value
// clears an optional field: "" for text and dates, 0 for ids, "none" for priority.
type IssuePatch struct {
	Title        *string
	Notes        *string
	Status       *Status
	Priority     *Priority
	WaitingOn    *string
	OwedTo       *string
	DueOn        *string
	SnoozedUntil *string
	ParentID     *int64
	ProjectID    *int64
	// IfUpdatedAt, when set, is the issue's updated time as the caller read
	// it; the update is refused if the issue has changed since.
	IfUpdatedAt *time.Time
}

// issueRow is the stored form of an issue, comparable so updates can diff it.
type issueRow struct {
	ParentID     int64
	ProjectID    int64
	Title        string
	Notes        string
	Status       Status
	Priority     int
	WaitingOn    string
	OwedTo       string
	DueOn        string
	SnoozedUntil string
	Source       string
	ClosedAt     string
	DeletedAt    string
	DeletedWith  int64
}

// explicit records which fields the caller set, for rules that treat a given
// value differently from one carried over.
type explicit struct {
	waitingOn bool
	snooze    bool
}

func (s *Store) AddIssue(ctx context.Context, in NewIssue) (Issue, error) {
	var id int64
	err := s.write(ctx, "add_issue", func(tx *sql.Tx, now string) (bool, error) {
		row := issueRow{
			ParentID:     in.ParentID,
			Title:        in.Title,
			Notes:        in.Notes,
			Status:       in.Status,
			WaitingOn:    in.WaitingOn,
			OwedTo:       in.OwedTo,
			DueOn:        in.DueOn,
			SnoozedUntil: in.SnoozedUntil,
			Source:       in.Source,
		}
		if row.Status == "" {
			row.Status = StatusOpen
		}
		n, err := priorityNumber(in.Priority)
		if err != nil {
			return false, err
		}
		row.Priority = n

		if row.ParentID != 0 {
			parent, err := liveIssue(ctx, tx, row.ParentID)
			if err != nil {
				return false, parentError(err, row.ParentID)
			}
			row.ProjectID = parent.ProjectID
		}
		if in.ProjectID != nil {
			row.ProjectID = *in.ProjectID
		}
		// Checked even when inherited, so a sub-issue cannot land in a deleted project.
		if err := projectExists(ctx, tx, row.ProjectID); err != nil {
			return false, err
		}

		old := issueRow{}
		if err := applyIssueRules(&old, &row, true, explicit{waitingOn: in.WaitingOn != "", snooze: in.SnoozedUntil != ""}, now); err != nil {
			return false, err
		}

		res, err := tx.ExecContext(ctx, `INSERT INTO issues
			(parent_id, project_id, title, notes, status, priority, waiting_on, owed_to, due_on, snoozed_until, source, created_at, updated_at, closed_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			nullInt(row.ParentID), nullInt(row.ProjectID), row.Title, row.Notes, string(row.Status), row.Priority,
			nullString(row.WaitingOn), nullString(row.OwedTo), nullString(row.DueOn), nullString(row.SnoozedUntil),
			row.Source, now, now, nullString(row.ClosedAt))
		if err != nil {
			return false, fmt.Errorf("could not insert issue, %w", err)
		}
		if id, err = res.LastInsertId(); err != nil {
			return false, err
		}
		if err := record(ctx, tx, changeRow{kind: IssueCreated, issueID: id, fields: diffFields(issueRow{}.fields(), row.fields())}); err != nil {
			return false, err
		}
		seen := map[string]bool{}
		for _, input := range in.Links {
			parsed, err := parseLink(input)
			if err != nil {
				return false, err
			}
			// Caught here so the message does not name an issue that was never stored.
			if seen[parsed.Ref] {
				return false, errs.Field("url", fmt.Sprintf("Two links name %s.", parsed.Ref))
			}
			seen[parsed.Ref] = true
			if _, err := insertLink(ctx, tx, id, parsed, now); err != nil {
				return false, err
			}
		}
		return true, nil
	}, newID("issue", &id))
	if err != nil {
		return Issue{}, err
	}
	return s.issue(ctx, id)
}

func (s *Store) UpdateIssue(ctx context.Context, id int64, p IssuePatch) (Issue, error) {
	err := s.write(ctx, "update_issue", func(tx *sql.Tx, now string) (bool, error) {
		old, err := liveIssue(ctx, tx, id)
		if err != nil {
			return false, err
		}
		// Checked before the patch, so a stale patch that would change nothing
		// is still refused.
		if p.IfUpdatedAt != nil {
			if err := unchangedSince(ctx, tx, id, *p.IfUpdatedAt); err != nil {
				return false, err
			}
		}
		row := old
		if p.Title != nil {
			row.Title = *p.Title
		}
		if p.Notes != nil {
			row.Notes = *p.Notes
		}
		if p.Status != nil {
			row.Status = *p.Status
		}
		if p.Priority != nil {
			n, err := priorityNumber(*p.Priority)
			if err != nil {
				return false, err
			}
			row.Priority = n
		}
		if p.WaitingOn != nil {
			row.WaitingOn = *p.WaitingOn
		}
		if p.OwedTo != nil {
			row.OwedTo = *p.OwedTo
		}
		if p.DueOn != nil {
			row.DueOn = *p.DueOn
		}
		if p.SnoozedUntil != nil {
			row.SnoozedUntil = *p.SnoozedUntil
		}
		if p.ParentID != nil {
			row.ParentID = *p.ParentID
		}
		if p.ProjectID != nil {
			row.ProjectID = *p.ProjectID
		}

		exp := explicit{
			waitingOn: p.WaitingOn != nil && *p.WaitingOn != "",
			snooze:    p.SnoozedUntil != nil && *p.SnoozedUntil != "",
		}
		if err := applyIssueRules(&old, &row, false, exp, now); err != nil {
			return false, err
		}
		if row.ParentID != old.ParentID && row.ParentID != 0 {
			if err := checkParent(ctx, tx, id, row.ParentID); err != nil {
				return false, err
			}
		}
		if row.ProjectID != old.ProjectID && row.ProjectID != 0 {
			if err := projectExists(ctx, tx, row.ProjectID); err != nil {
				return false, err
			}
		}
		if row == old {
			return false, nil
		}
		return true, saveIssue(ctx, tx, id, old, row, now)
	}, slog.Int64("issue", id))
	if err != nil {
		return Issue{}, err
	}
	return s.issue(ctx, id)
}

// unchangedSince refuses a write to an issue whose updated time is no longer
// read, compared to the second as it is stored. Any write that touches the
// issue moves that time, a comment or a link included.
func unchangedSince(ctx context.Context, tx *sql.Tx, id int64, read time.Time) error {
	var updated string
	if err := tx.QueryRowContext(ctx, `SELECT updated_at FROM issues WHERE id = ?`, id).Scan(&updated); err != nil {
		return fmt.Errorf("could not load issue, %w", err)
	}
	if formatTime(read) != updated {
		return errs.NewField(errs.IssueStale, "if_updated_at", fmt.Sprintf("Issue %d has changed since it was read; read it again.", id))
	}
	return nil
}

// saveIssue stores row over old and records the fields that changed.
func saveIssue(ctx context.Context, tx *sql.Tx, id int64, old, row issueRow, now string) error {
	_, err := tx.ExecContext(ctx, `UPDATE issues SET
		parent_id = ?, project_id = ?, title = ?, notes = ?, status = ?, priority = ?, waiting_on = ?,
		owed_to = ?, due_on = ?, snoozed_until = ?, updated_at = ?, closed_at = ?
		WHERE id = ?`,
		nullInt(row.ParentID), nullInt(row.ProjectID), row.Title, row.Notes, string(row.Status), row.Priority,
		nullString(row.WaitingOn), nullString(row.OwedTo), nullString(row.DueOn), nullString(row.SnoozedUntil),
		now, nullString(row.ClosedAt), id)
	if err != nil {
		return fmt.Errorf("could not update issue, %w", err)
	}
	return record(ctx, tx, changeRow{kind: IssueUpdated, issueID: id, fields: diffFields(old.fields(), row.fields())})
}

// applyIssueRules validates row and applies the rules that depend on the
// previous state in old. It mutates row into what will be stored.
func applyIssueRules(old, row *issueRow, isNew bool, exp explicit, now string) error {
	var err error
	if row.Title, err = setLine(isNew, old.Title, "title", "Title", row.Title, true); err != nil {
		return err
	}
	if !row.Status.valid() {
		return errs.Field("status", "Status must be open, waiting, done or dropped.")
	}
	if row.WaitingOn, err = setLine(isNew, old.WaitingOn, "waiting_on", "Waiting on", row.WaitingOn, false); err != nil {
		return err
	}
	if row.OwedTo, err = setLine(isNew, old.OwedTo, "owed_to", "Owed to", row.OwedTo, false); err != nil {
		return err
	}
	if row.Source, err = setLine(isNew, old.Source, "source", "Source", row.Source, false); err != nil {
		return err
	}
	if row.Notes, err = setText(isNew, old.Notes, "notes", "Notes", row.Notes); err != nil {
		return err
	}
	if err := validDate("due_on", "Due date", row.DueOn); err != nil {
		return err
	}
	if err := validDate("snoozed_until", "Snooze date", row.SnoozedUntil); err != nil {
		return err
	}

	if row.Status == StatusWaiting {
		if row.WaitingOn == "" {
			return errs.Field("waiting_on", "A waiting issue must say who it is waiting on.")
		}
	} else {
		if exp.waitingOn {
			return errs.Field("waiting_on", "Only a waiting issue can say who it is waiting on; set the status to waiting.")
		}
		row.WaitingOn = ""
	}

	if row.Status.closed() {
		if exp.snooze {
			return errs.Field("snoozed_until", "A done or dropped issue cannot be snoozed.")
		}
		row.SnoozedUntil = ""
		if isNew || !old.Status.closed() {
			row.ClosedAt = now
		}
	} else {
		row.ClosedAt = ""
	}
	return nil
}

func loadIssueRow(ctx context.Context, q queryer, id int64) (issueRow, error) {
	var r issueRow
	var parent, project sql.NullInt64
	var waiting, owed, due, snooze, closed, deleted sql.NullString
	var deletedWith sql.NullInt64
	var status string
	err := q.QueryRowContext(ctx, `SELECT parent_id, project_id, title, notes, status, priority,
		waiting_on, owed_to, due_on, snoozed_until, source, closed_at, deleted_at, deleted_with FROM issues WHERE id = ?`, id).
		Scan(&parent, &project, &r.Title, &r.Notes, &status, &r.Priority, &waiting, &owed, &due, &snooze, &r.Source, &closed, &deleted, &deletedWith)
	if errors.Is(err, sql.ErrNoRows) {
		return r, issueNotFound(id)
	}
	if err != nil {
		return r, fmt.Errorf("could not load issue, %w", err)
	}
	r.ParentID, r.ProjectID = parent.Int64, project.Int64
	r.Status = Status(status)
	r.WaitingOn, r.OwedTo, r.DueOn, r.SnoozedUntil, r.ClosedAt = waiting.String, owed.String, due.String, snooze.String, closed.String
	r.DeletedAt, r.DeletedWith = deleted.String, deletedWith.Int64
	return r, nil
}

// liveIssue loads an issue for a write, refusing one that is deleted. Every
// write to an issue goes through it, so a restore gives back what was deleted.
func liveIssue(ctx context.Context, q queryer, id int64) (issueRow, error) {
	r, err := loadIssueRow(ctx, q, id)
	if err != nil {
		return r, err
	}
	if r.DeletedAt != "" {
		return r, errs.New(errs.IssueDeleted, fmt.Sprintf("Issue %d is deleted.", id))
	}
	return r, nil
}

func issueNotFound(id int64) error {
	return errs.New(errs.IssueNotFound, fmt.Sprintf("Issue %d does not exist.", id))
}

// parentError names parent_id on a parent that cannot be one.
func parentError(err error, parentID int64) error {
	switch {
	case errors.Is(err, errs.IssueNotFound):
		return errs.NewField(errs.IssueNotFound, "parent_id", fmt.Sprintf("Parent issue %d does not exist.", parentID))
	case errors.Is(err, errs.IssueDeleted):
		return errs.NewField(errs.IssueDeleted, "parent_id", fmt.Sprintf("Parent issue %d is deleted.", parentID))
	}
	return err
}

// checkParent rejects a missing parent and any parent that would make id its
// own ancestor, walking up from the proposed parent.
func checkParent(ctx context.Context, tx *sql.Tx, id, parentID int64) error {
	if parentID == id {
		return errs.Field("parent_id", "An issue cannot be its own parent.")
	}
	if _, err := liveIssue(ctx, tx, parentID); err != nil {
		return parentError(err, parentID)
	}
	var found int
	err := tx.QueryRowContext(ctx, `WITH RECURSIVE ancestors(id) AS (
			SELECT ?
			UNION
			SELECT i.parent_id FROM issues i JOIN ancestors a ON i.id = a.id WHERE i.parent_id IS NOT NULL
		)
		SELECT COUNT(*) FROM ancestors WHERE id = ?`, parentID, id).Scan(&found)
	if err != nil {
		return fmt.Errorf("could not check parent, %w", err)
	}
	if found > 0 {
		return errs.NewField(errs.IssueCycle, "parent_id", fmt.Sprintf("Issue %d is a sub-issue of issue %d, so it cannot be its parent.", parentID, id))
	}
	return nil
}

func touchIssue(ctx context.Context, tx *sql.Tx, id int64, now string) error {
	if _, err := tx.ExecContext(ctx, `UPDATE issues SET updated_at = ? WHERE id = ?`, now, id); err != nil {
		return fmt.Errorf("could not touch issue, %w", err)
	}
	return nil
}

// queryer is satisfied by *sql.DB and *sql.Tx.
type queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}
