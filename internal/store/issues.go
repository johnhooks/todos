package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"todos/internal/errs"
)

type Status string

const (
	StatusOpen    Status = "open"
	StatusDoing   Status = "doing"
	StatusWaiting Status = "waiting"
	StatusSomeday Status = "someday"
	StatusDone    Status = "done"
	StatusDropped Status = "dropped"
)

// Statuses is every status, in the order lists and messages give them.
func Statuses() []Status {
	return []Status{StatusOpen, StatusDoing, StatusWaiting, StatusSomeday, StatusDone, StatusDropped}
}

// workStatuses are the statuses included in ordinary work lists.
func workStatuses() []Status {
	return []Status{StatusOpen, StatusDoing, StatusWaiting}
}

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
	Revision            int64
	ID                  int64
	ParentID            int64
	ProjectID           int64
	ProjectName         string
	Title               string
	Notes               string
	Status              Status
	Priority            Priority
	WaitingOn           []PersonRef // ordered by name
	OwedTo              []PersonRef
	DueOn               string
	SnoozedUntil        string
	TodaySince          string // the day it was picked for today
	Source              string
	CreatedAt           time.Time
	UpdatedAt           time.Time
	ClosedAt            time.Time // zero until done or dropped
	DeletedAt           time.Time // zero while live
	Labels              []string
	BlockedBy           []int64 // live issues not done or dropped that block it
	SubIssueCount       int     // live sub-issues
	SubIssueClosedCount int
	CommentCount        int // live comments
}

// PersonRef is a person on an issue.
type PersonRef struct {
	ID   int64
	Name string
}

type NewIssue struct {
	Title        string
	Notes        string
	Status       Status // default waiting when WaitingOn names anyone, else open
	Priority     Priority
	WaitingOn    []int64 // person ids
	OwedTo       []int64
	DueOn        string
	SnoozedUntil string
	Today        bool
	Source       string
	ParentID     int64
	// nil takes the parent's project; a pointer to 0 means no project.
	ProjectID *int64
	Links     []string // URLs or paths, added in the same write
	Labels    []string // names, created on first use, added in the same write
}

// IssuePatch changes only the fields that are set. A pointer to the zero value
// clears an optional field: "" for text and dates, 0 for ids, "none" for
// priority, an empty slice for people. People are replaced as a whole set.
type IssuePatch struct {
	Title        *string
	Notes        *string
	Status       *Status
	Priority     *Priority
	WaitingOn    *[]int64
	OwedTo       *[]int64
	DueOn        *string
	SnoozedUntil *string
	Today        *bool
	ParentID     *int64
	ProjectID    *int64
	IfRevision   *int64
	// Comment is added in the same write, attached to the change when the
	// patch changes a field.
	Comment *string
	// AddLabels and RemoveLabels change labels in the same write, so a bad
	// name leaves the fields and every label as they were.
	AddLabels, RemoveLabels []string
}

// issueRow is the stored form of an issue, comparable so updates can diff it.
type issueRow struct {
	ParentID     int64
	ProjectID    int64
	Title        string
	Notes        string
	Status       Status
	Priority     int
	WaitingOn    personSet
	OwedTo       personSet
	DueOn        string
	SnoozedUntil string
	TodaySince   string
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
	today     bool
	unpick    bool
}

func (s *Store) AddIssue(ctx context.Context, in NewIssue) (Issue, error) {
	var id int64
	err := s.write(ctx, "add_issue", func(tx *sql.Tx, now string) (bool, error) {
		labels, err := checkLabels("labels", in.Labels, "", nil)
		if err != nil {
			return false, err
		}
		row := issueRow{
			ParentID:     in.ParentID,
			Title:        in.Title,
			Notes:        in.Notes,
			Status:       in.Status,
			WaitingOn:    newPersonSet(in.WaitingOn),
			OwedTo:       newPersonSet(in.OwedTo),
			DueOn:        in.DueOn,
			SnoozedUntil: in.SnoozedUntil,
			Source:       in.Source,
		}
		if row.Status == "" {
			row.Status = StatusOpen
			if row.WaitingOn != "" {
				row.Status = StatusWaiting
			}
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
		exp := explicit{waitingOn: row.WaitingOn != "", snooze: in.SnoozedUntil != "", today: in.Today}
		if err := applyIssueRules(&old, &row, true, exp, now, s.today()); err != nil {
			return false, err
		}
		if err := peopleExist(ctx, tx, old, row); err != nil {
			return false, err
		}

		res, err := tx.ExecContext(ctx, `INSERT INTO issues
			(parent_id, project_id, title, notes, status, priority, due_on, snoozed_until, today_since, source, created_at, updated_at, closed_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			nullInt(row.ParentID), nullInt(row.ProjectID), row.Title, row.Notes, string(row.Status), row.Priority,
			nullString(row.DueOn), nullString(row.SnoozedUntil), nullString(row.TodaySince), row.Source, now, now, nullString(row.ClosedAt))
		if err != nil {
			return false, fmt.Errorf("could not insert issue, %w", err)
		}
		if id, err = res.LastInsertId(); err != nil {
			return false, err
		}
		if err := savePeople(ctx, tx, id, old, row); err != nil {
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
		if _, err := applyLabels(ctx, tx, id, labels, ""); err != nil {
			return false, err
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
		if p.IfRevision != nil {
			if err := unchangedSince(ctx, tx, id, *p.IfRevision); err != nil {
				return false, err
			}
		}
		var comment string
		if p.Comment != nil {
			if comment, err = multiLine("comment", "Comment", *p.Comment, false); err != nil {
				return false, err
			}
			if invisible(comment) {
				return false, errs.Field("comment", "A comment cannot be empty.")
			}
		}
		labels, err := checkLabels("add_labels", p.AddLabels, "remove_labels", p.RemoveLabels)
		if err != nil {
			return false, err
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
			row.WaitingOn = newPersonSet(*p.WaitingOn)
		}
		if p.OwedTo != nil {
			row.OwedTo = newPersonSet(*p.OwedTo)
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
		if p.Today != nil && !*p.Today {
			row.TodaySince = ""
		}

		exp := explicit{
			waitingOn: p.WaitingOn != nil && len(*p.WaitingOn) > 0,
			snooze:    p.SnoozedUntil != nil && *p.SnoozedUntil != "",
			today:     p.Today != nil && *p.Today,
			unpick:    p.Today != nil && !*p.Today,
		}
		if err := applyIssueRules(&old, &row, false, exp, now, s.today()); err != nil {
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
		if err := peopleExist(ctx, tx, old, row); err != nil {
			return false, err
		}
		if row != old {
			if err := saveIssue(ctx, tx, id, old, row, now); err != nil {
				return false, err
			}
		}
		// After saveIssue, so issue_updated comes first in the changeset.
		labelled, err := applyLabels(ctx, tx, id, labels, "remove_labels")
		if err != nil {
			return false, err
		}
		if row == old {
			if p.Comment == nil && !labelled {
				return false, nil
			}
			// saveIssue advanced the revision otherwise; one step per write.
			if err := touchIssue(ctx, tx, id, now); err != nil {
				return false, err
			}
		}
		if p.Comment == nil {
			return true, nil
		}
		// Recorded after saveIssue's change, in the same changeset, which is
		// what attaches the comment to it.
		res, err := tx.ExecContext(ctx, `INSERT INTO comments (issue_id, body, created_at) VALUES (?, ?, ?)`, id, comment, now)
		if err != nil {
			return false, fmt.Errorf("could not insert comment, %w", err)
		}
		commentID, err := res.LastInsertId()
		if err != nil {
			return false, err
		}
		return true, record(ctx, tx, changeRow{kind: CommentAdded, issueID: id, commentID: commentID})
	}, slog.Int64("issue", id))
	if err != nil {
		return Issue{}, err
	}
	return s.issue(ctx, id)
}

// unchangedSince compares under the writer lock held by Store.write.
func unchangedSince(ctx context.Context, tx *sql.Tx, id int64, read int64) error {
	if err := CheckRevision(read); err != nil {
		return err
	}
	var revision int64
	if err := tx.QueryRowContext(ctx, `SELECT revision FROM issues WHERE id = ?`, id).Scan(&revision); err != nil {
		return fmt.Errorf("could not load issue, %w", err)
	}
	if read != revision {
		return errs.NewField(errs.IssueStale, "if_revision", fmt.Sprintf("Issue %d has changed since it was read; read it again and re-evaluate the edit.", id))
	}
	return nil
}

// saveIssue stores row over old and records the fields that changed.
func saveIssue(ctx context.Context, tx *sql.Tx, id int64, old, row issueRow, now string) error {
	_, err := tx.ExecContext(ctx, `UPDATE issues SET revision = revision + 1,
		parent_id = ?, project_id = ?, title = ?, notes = ?, status = ?, priority = ?,
		due_on = ?, snoozed_until = ?, today_since = ?, updated_at = ?, closed_at = ?
		WHERE id = ?`,
		nullInt(row.ParentID), nullInt(row.ProjectID), row.Title, row.Notes, string(row.Status), row.Priority,
		nullString(row.DueOn), nullString(row.SnoozedUntil), nullString(row.TodaySince), now, nullString(row.ClosedAt), id)
	if err != nil {
		return fmt.Errorf("could not update issue, %w", err)
	}
	if err := savePeople(ctx, tx, id, old, row); err != nil {
		return err
	}
	return record(ctx, tx, changeRow{kind: IssueUpdated, issueID: id, fields: diffFields(old.fields(), row.fields())})
}

// applyIssueRules validates row and applies the rules that depend on the
// previous state in old. It mutates row into what will be stored; today is
// the local date a pick records.
func applyIssueRules(old, row *issueRow, isNew bool, exp explicit, now, today string) error {
	var err error
	if row.Title, err = setLine(isNew, old.Title, "title", "Title", row.Title, true); err != nil {
		return err
	}
	if !row.Status.valid() {
		return errs.Field("status", "Status must be open, doing, waiting, someday, done or dropped.")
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

	// A pick and a snooze say opposite things about today.
	if exp.today && exp.snooze {
		return errs.Field("today", "Pick an issue for today or snooze it, not both; each clears the other.")
	}

	if row.Status.closed() {
		switch {
		case exp.snooze:
			return errs.Field("snoozed_until", "A done or dropped issue cannot be snoozed.")
		case exp.today:
			return errs.Field("today", "A done or dropped issue cannot be picked for today.")
		}
		row.SnoozedUntil, row.TodaySince = "", ""
		if isNew || !old.Status.closed() {
			row.ClosedAt = now
		}
		return nil
	}
	row.ClosedAt = ""
	if row.Status == StatusSomeday {
		switch {
		case exp.today:
			return errs.Field("today", "A someday issue cannot be picked for today; set it to open first.")
		case exp.snooze:
			return errs.Field("snoozed_until", "A someday issue cannot be snoozed; set it to open first.")
		}
		row.TodaySince, row.SnoozedUntil = "", ""
		return nil
	}
	// Doing is part of today: starting picks the issue, and it stays picked
	// until it is set to another status.
	if row.Status == StatusDoing {
		switch {
		case exp.unpick:
			return errs.Field("today", "A doing issue stays picked for today; set it to open to unpick it.")
		case exp.snooze:
			return errs.Field("snoozed_until", "A doing issue cannot be snoozed; set it to open first.")
		}
		exp.today = true
	}
	switch {
	case exp.today:
		// The first day is kept, so a pick that carries over says since when.
		if row.TodaySince == "" {
			row.TodaySince = today
		}
		row.SnoozedUntil = ""
	case exp.snooze:
		row.TodaySince = ""
	}
	return nil
}

func loadIssueRow(ctx context.Context, q queryer, id int64) (issueRow, error) {
	var r issueRow
	var parent, project sql.NullInt64
	var due, snooze, today, closed, deleted sql.NullString
	var deletedWith sql.NullInt64
	var status string
	err := q.QueryRowContext(ctx, `SELECT parent_id, project_id, title, notes, status, priority,
		due_on, snoozed_until, today_since, source, closed_at, deleted_at, deleted_with FROM issues WHERE id = ?`, id).
		Scan(&parent, &project, &r.Title, &r.Notes, &status, &r.Priority, &due, &snooze, &today, &r.Source, &closed, &deleted, &deletedWith)
	if errors.Is(err, sql.ErrNoRows) {
		return r, issueNotFound(id)
	}
	if err != nil {
		return r, fmt.Errorf("could not load issue, %w", err)
	}
	r.ParentID, r.ProjectID = parent.Int64, project.Int64
	r.Status = Status(status)
	r.DueOn, r.SnoozedUntil, r.ClosedAt = due.String, snooze.String, closed.String
	r.TodaySince = today.String
	r.DeletedAt, r.DeletedWith = deleted.String, deletedWith.Int64

	rows, err := q.QueryContext(ctx, `SELECT role, person_id FROM issue_people WHERE issue_id = ?`, id)
	if err != nil {
		return r, fmt.Errorf("could not load people on issue, %w", err)
	}
	defer rows.Close()
	sets := map[string][]int64{}
	for rows.Next() {
		var role string
		var person int64
		if err := rows.Scan(&role, &person); err != nil {
			return r, fmt.Errorf("could not read person on issue, %w", err)
		}
		sets[role] = append(sets[role], person)
	}
	r.WaitingOn, r.OwedTo = newPersonSet(sets[roleWaitingOn]), newPersonSet(sets[roleOwedTo])
	return r, rows.Err()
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

// The roles of issue_people, named as the fields they fill.
const (
	roleWaitingOn = "waiting_on"
	roleOwedTo    = "owed_to"
)

// personSet is the ids of an issue's people in one role, sorted and without
// repeats, held as a string such as "3,5" so issueRow stays comparable.
type personSet string

func newPersonSet(ids []int64) personSet {
	ids = slices.Clone(ids)
	slices.Sort(ids)
	parts := make([]string, 0, len(ids))
	for _, id := range slices.Compact(ids) {
		parts = append(parts, strconv.FormatInt(id, 10))
	}
	return personSet(strings.Join(parts, ","))
}

func (p personSet) ids() []int64 {
	if p == "" {
		return nil
	}
	parts := strings.Split(string(p), ",")
	out := make([]int64, len(parts))
	for i, part := range parts {
		out[i], _ = strconv.ParseInt(part, 10, 64)
	}
	return out
}

// minus returns the ids in p that are not in q.
func (p personSet) minus(q personSet) []int64 {
	drop := q.ids()
	return slices.DeleteFunc(p.ids(), func(id int64) bool { return slices.Contains(drop, id) })
}

// MarshalJSON writes the set as an array of ids, as history records it.
func (p personSet) MarshalJSON() ([]byte, error) {
	return []byte("[" + string(p) + "]"), nil
}

// orNil is the set as history records a field: nil when empty.
func (p personSet) orNil() any {
	if p == "" {
		return nil
	}
	return p
}

// peopleExist checks the people row puts on the issue in a role old did not
// give them. Those already in a role are carried over, so a deleted person
// stays until purged.
func peopleExist(ctx context.Context, tx *sql.Tx, old, row issueRow) error {
	for _, r := range []struct {
		role     string
		old, new personSet
	}{
		{roleWaitingOn, old.WaitingOn, row.WaitingOn},
		{roleOwedTo, old.OwedTo, row.OwedTo},
	} {
		for _, person := range r.new.minus(r.old) {
			if _, err := livePerson(ctx, tx, person); err != nil {
				var e *errs.Error
				if errors.As(err, &e) && (e.Code == errs.PersonNotFound || e.Code == errs.PersonDeleted) {
					return errs.NewField(e.Code, r.role, e.Msg)
				}
				return err
			}
		}
	}
	return nil
}

// savePeople writes the rows that left and joined each set between old and row.
func savePeople(ctx context.Context, tx *sql.Tx, id int64, old, row issueRow) error {
	for _, r := range []struct {
		role     string
		old, new personSet
	}{
		{roleWaitingOn, old.WaitingOn, row.WaitingOn},
		{roleOwedTo, old.OwedTo, row.OwedTo},
	} {
		for _, person := range r.old.minus(r.new) {
			if _, err := tx.ExecContext(ctx, `DELETE FROM issue_people WHERE issue_id = ? AND role = ? AND person_id = ?`, id, r.role, person); err != nil {
				return fmt.Errorf("could not take person off issue, %w", err)
			}
		}
		for _, person := range r.new.minus(r.old) {
			if _, err := tx.ExecContext(ctx, `INSERT INTO issue_people (issue_id, person_id, role) VALUES (?, ?, ?)`, id, person, r.role); err != nil {
				return fmt.Errorf("could not put person on issue, %w", err)
			}
		}
	}
	return nil
}

func touchIssue(ctx context.Context, tx *sql.Tx, id int64, now string) error {
	if _, err := tx.ExecContext(ctx, `UPDATE issues SET revision = revision + 1, updated_at = ? WHERE id = ?`, now, id); err != nil {
		return fmt.Errorf("could not touch issue, %w", err)
	}
	return nil
}

// queryer is satisfied by *sql.DB and *sql.Tx.
type queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}
