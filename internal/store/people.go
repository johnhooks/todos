package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"todos/internal/errs"
	"todos/internal/query"
)

// Person is someone issues wait on or are owed to, known by an id in each
// service the work lives in. Email and GitHub login are kept as written.
type Person struct {
	ID       int64
	Name     string
	Email    string
	GitHub   string
	LinearID string // lowercase
	SlackID  string // capitals
	Notes    string
	// PrivateNotes are the owner's alone: no search reads them, and no tool
	// that serves an agent passes them on.
	PrivateNotes string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    time.Time // zero while live
}

type NewPerson struct {
	Name         string
	Email        string
	GitHub       string
	LinearID     string
	SlackID      string
	Notes        string
	PrivateNotes string
}

// PersonPatch changes the fields it sets; an empty identity or notes clears it.
type PersonPatch struct {
	Name         *string
	Email        *string
	GitHub       *string
	LinearID     *string
	SlackID      *string
	Notes        *string
	PrivateNotes *string
	IfUpdatedAt  *time.Time
}

type personRow struct {
	Name         string
	Email        string
	GitHub       string
	LinearID     string
	SlackID      string
	Notes        string
	PrivateNotes string
	DeletedAt    string
}

func (s *Store) CreatePerson(ctx context.Context, in NewPerson) (Person, error) {
	var id int64
	err := s.write(ctx, "create_person", func(tx *sql.Tx, now string) (bool, error) {
		row := personRow{Name: in.Name, Email: in.Email, GitHub: in.GitHub, LinearID: in.LinearID, SlackID: in.SlackID, Notes: in.Notes, PrivateNotes: in.PrivateNotes}
		if err := applyPersonRules(ctx, tx, 0, &personRow{}, &row, true); err != nil {
			return false, err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO people
			(name, name_key, email, email_key, github, github_key, linear_id, slack_id, notes, private_notes, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			row.Name, fold(row.Name), nullString(row.Email), nullString(fold(row.Email)), nullString(row.GitHub), nullString(fold(row.GitHub)),
			nullString(row.LinearID), nullString(row.SlackID), row.Notes, row.PrivateNotes, now, now)
		if err != nil {
			return false, fmt.Errorf("could not insert person, %w", err)
		}
		if id, err = res.LastInsertId(); err != nil {
			return false, err
		}
		return true, record(ctx, tx, changeRow{kind: PersonCreated, personID: id, fields: diffFields(personRow{}.fields(), row.fields())})
	}, newID("person", &id))
	if err != nil {
		return Person{}, err
	}
	return s.person(ctx, id)
}

func (s *Store) UpdatePerson(ctx context.Context, id int64, p PersonPatch) (Person, error) {
	err := s.write(ctx, "update_person", func(tx *sql.Tx, now string) (bool, error) {
		old, err := livePerson(ctx, tx, id)
		if err != nil {
			return false, err
		}
		// Checked before the patch, so a stale patch that would change nothing
		// is still refused.
		if p.IfUpdatedAt != nil {
			if err := personUnchangedSince(ctx, tx, id, *p.IfUpdatedAt); err != nil {
				return false, err
			}
		}
		row := old
		for _, f := range []struct {
			from *string
			to   *string
		}{
			{p.Name, &row.Name}, {p.Email, &row.Email}, {p.GitHub, &row.GitHub},
			{p.LinearID, &row.LinearID}, {p.SlackID, &row.SlackID}, {p.Notes, &row.Notes}, {p.PrivateNotes, &row.PrivateNotes},
		} {
			if f.from != nil {
				*f.to = *f.from
			}
		}
		if err := applyPersonRules(ctx, tx, id, &old, &row, false); err != nil {
			return false, err
		}
		if row == old {
			return false, nil
		}
		_, err = tx.ExecContext(ctx, `UPDATE people SET name = ?, name_key = ?, email = ?, email_key = ?, github = ?, github_key = ?,
			linear_id = ?, slack_id = ?, notes = ?, private_notes = ?, updated_at = ? WHERE id = ?`,
			row.Name, fold(row.Name), nullString(row.Email), nullString(fold(row.Email)), nullString(row.GitHub), nullString(fold(row.GitHub)),
			nullString(row.LinearID), nullString(row.SlackID), row.Notes, row.PrivateNotes, now, id)
		if err != nil {
			return false, fmt.Errorf("could not update person, %w", err)
		}
		return true, record(ctx, tx, changeRow{kind: PersonUpdated, personID: id, fields: diffFields(old.fields(), row.fields())})
	}, slog.Int64("person", id))
	if err != nil {
		return Person{}, err
	}
	return s.person(ctx, id)
}

// personUnchangedSince refuses a write to a person who has changed since they
// were read, comparing updated times to the second, as they are stored.
func personUnchangedSince(ctx context.Context, tx *sql.Tx, id int64, read time.Time) error {
	var updated string
	if err := tx.QueryRowContext(ctx, `SELECT updated_at FROM people WHERE id = ?`, id).Scan(&updated); err != nil {
		return fmt.Errorf("could not load person, %w", err)
	}
	if formatTime(read) != updated {
		return errs.NewField(errs.PersonStale, "if_updated_at", fmt.Sprintf("Person %d has changed since they were read; read them again.", id))
	}
	return nil
}

func applyPersonRules(ctx context.Context, tx *sql.Tx, id int64, old, row *personRow, isNew bool) error {
	var err error
	if row.Name, err = setLine(isNew, old.Name, "name", "Name", row.Name, true); err != nil {
		return err
	}
	// Checked only when the name is set, as for projects.
	if (isNew || row.Name != old.Name) && allDigits(row.Name) {
		return errs.Field("name", "Person name cannot be only digits; it would be read as an id.")
	}
	for _, f := range []struct {
		field, label string
		old          string
		v            *string
		normal       func(string) (string, bool)
		form         string
	}{
		{"email", "Email", old.Email, &row.Email, normalEmail, "an address such as sam@example.com"},
		{"github", "GitHub login", old.GitHub, &row.GitHub, normalGitHub, "1 to 39 letters, digits and single hyphens"},
		{"linear_id", "Linear id", old.LinearID, &row.LinearID, normalLinearID, "a UUID"},
		{"slack_id", "Slack id", old.SlackID, &row.SlackID, normalSlackID, "a member id such as U0123ABCD"},
	} {
		if !isNew && *f.v == f.old {
			continue
		}
		v, err := singleLine(f.field, f.label, *f.v, false)
		if err != nil {
			return err
		}
		if v != "" {
			var ok bool
			if v, ok = f.normal(v); !ok {
				return errs.Field(f.field, f.label+" must be "+f.form+".")
			}
		}
		*f.v = v
	}
	if row.Notes, err = setText(isNew, old.Notes, "notes", "Notes", row.Notes); err != nil {
		return err
	}
	if row.PrivateNotes, err = setText(isNew, old.PrivateNotes, "private_notes", "Private notes", row.PrivateNotes); err != nil {
		return err
	}

	// A deleted person keeps their name and identities until purged, so a
	// restore cannot collide.
	for _, c := range []struct {
		field, column, key, held string
	}{
		{"name", "name_key", fold(row.Name), fmt.Sprintf("the name %q", row.Name)},
		{"email", "email_key", fold(row.Email), fmt.Sprintf("the email %q", row.Email)},
		{"github", "github_key", fold(row.GitHub), fmt.Sprintf("the GitHub login %q", row.GitHub)},
		{"linear_id", "linear_id", row.LinearID, fmt.Sprintf("the Linear id %q", row.LinearID)},
		{"slack_id", "slack_id", row.SlackID, fmt.Sprintf("the Slack id %q", row.SlackID)},
	} {
		if c.key == "" {
			continue
		}
		var deleted sql.NullString
		err := tx.QueryRowContext(ctx, `SELECT deleted_at FROM people WHERE `+c.column+` = ? AND id != ?`, c.key, id).Scan(&deleted)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			continue
		case err != nil:
			return fmt.Errorf("could not check %s, %w", c.field, err)
		case deleted.Valid:
			return errs.NewField(errs.PersonExists, c.field, fmt.Sprintf("A deleted person has %s; restore or purge them.", c.held))
		}
		return errs.NewField(errs.PersonExists, c.field, fmt.Sprintf("Another person has %s.", c.held))
	}
	return nil
}

// The identity checks are light, enough to catch a value pasted into the
// wrong field; each returns the value as it is stored.

func normalEmail(v string) (string, bool) {
	local, domain, _ := strings.Cut(v, "@")
	if local == "" || domain == "" || strings.Contains(domain, "@") || strings.ContainsFunc(v, unicode.IsSpace) {
		return "", false
	}
	return v, true
}

var githubLogin = regexp.MustCompile(`^[A-Za-z0-9]+(-[A-Za-z0-9]+)*$`)

func normalGitHub(v string) (string, bool) {
	v = strings.TrimPrefix(v, "@")
	return v, len(v) <= 39 && githubLogin.MatchString(v)
}

var uuid = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func normalLinearID(v string) (string, bool) {
	v = strings.ToLower(v)
	return v, uuid.MatchString(v)
}

var slackMember = regexp.MustCompile(`^[UW][A-Z0-9]+$`)

func normalSlackID(v string) (string, bool) {
	v = strings.ToUpper(v)
	return v, slackMember.MatchString(v)
}

// PersonByName finds a live or deleted person by their name ignoring case.
// Names are unique across both, so there is at most one.
func (s *Store) PersonByName(ctx context.Context, name string) (_ Person, err error) {
	defer s.logRead(ctx, "person_by_name", time.Now(), &err)
	var id int64
	err = s.db.QueryRowContext(ctx, `SELECT id FROM people WHERE name_key = ?`, fold(strings.TrimSpace(name))).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return Person{}, errs.New(errs.PersonNotFound, fmt.Sprintf("Person %q does not exist.", strings.TrimSpace(name)))
	}
	if err != nil {
		return Person{}, errs.Unexpected(fmt.Errorf("could not find person, %w", err))
	}
	return s.person(ctx, id)
}

func loadPersonRow(ctx context.Context, q queryer, id int64) (personRow, error) {
	var r personRow
	var email, github, linear, slack, deleted sql.NullString
	err := q.QueryRowContext(ctx, `SELECT name, email, github, linear_id, slack_id, notes, private_notes, deleted_at FROM people WHERE id = ?`, id).
		Scan(&r.Name, &email, &github, &linear, &slack, &r.Notes, &r.PrivateNotes, &deleted)
	if errors.Is(err, sql.ErrNoRows) {
		return r, errs.New(errs.PersonNotFound, fmt.Sprintf("Person %d does not exist.", id))
	}
	if err != nil {
		return r, fmt.Errorf("could not load person, %w", err)
	}
	r.Email, r.GitHub, r.LinearID, r.SlackID, r.DeletedAt = email.String, github.String, linear.String, slack.String, deleted.String
	return r, nil
}

// livePerson loads a person for a write, refusing one who is deleted.
func livePerson(ctx context.Context, q queryer, id int64) (personRow, error) {
	r, err := loadPersonRow(ctx, q, id)
	if err != nil {
		return r, err
	}
	if r.DeletedAt != "" {
		return r, errs.New(errs.PersonDeleted, fmt.Sprintf("Person %d is deleted.", id))
	}
	return r, nil
}

func deletedPerson(ctx context.Context, q queryer, id int64) (personRow, error) {
	r, err := loadPersonRow(ctx, q, id)
	if err != nil {
		return r, err
	}
	if r.DeletedAt == "" {
		return r, errs.New(errs.PersonNotDeleted, fmt.Sprintf("Person %d is not deleted.", id))
	}
	return r, nil
}

const personColumns = `p.id, p.name, p.email, p.github, p.linear_id, p.slack_id, p.notes, p.private_notes, p.created_at, p.updated_at, p.deleted_at`

func scanPerson(sc interface{ Scan(...any) error }, extra ...any) (Person, error) {
	var p Person
	var created, updated string
	var email, github, linear, slack, deleted sql.NullString
	if err := sc.Scan(append([]any{&p.ID, &p.Name, &email, &github, &linear, &slack, &p.Notes, &p.PrivateNotes, &created, &updated, &deleted}, extra...)...); err != nil {
		return p, err
	}
	p.Email, p.GitHub, p.LinearID, p.SlackID = email.String, github.String, linear.String, slack.String
	p.CreatedAt, p.UpdatedAt = parseTime(created), parseTime(updated)
	if deleted.Valid {
		p.DeletedAt = parseTime(deleted.String)
	}
	return p, nil
}

func (s *Store) GetPerson(ctx context.Context, id int64) (_ Person, err error) {
	defer s.logRead(ctx, "get_person", time.Now(), &err, slog.Int64("person", id))
	return s.person(ctx, id)
}

func (s *Store) person(ctx context.Context, id int64) (Person, error) {
	p, err := scanPerson(s.db.QueryRowContext(ctx, `SELECT `+personColumns+` FROM people p WHERE p.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return p, errs.New(errs.PersonNotFound, fmt.Sprintf("Person %d does not exist.", id))
	}
	if err != nil {
		return p, errs.Unexpected(fmt.Errorf("could not get person, %w", err), slog.Int64("person", id))
	}
	return p, nil
}

// ListPeople returns the page of people the view asks for; see personView
// for its fields.
func (s *Store) ListPeople(ctx context.Context, v query.View) (_ query.Page[Person], err error) {
	defer s.logRead(ctx, "list_people", time.Now(), &err)
	attrs := []slog.Attr{slog.String("op", "list_people")}
	c, err := query.Compile(v, s.personView())
	if err != nil {
		return query.Page[Person]{}, err
	}
	where := ""
	if c.Where != "" {
		where = " WHERE " + c.Where
	}
	if c.Skip() {
		total, err := s.countPeople(ctx, where, c.Args)
		return query.NewPage([]Person{}, total, c.View), err
	}

	// The window count is taken before LIMIT, so the total and the page come
	// from one statement and always agree.
	q := `SELECT ` + personColumns + `, COUNT(*) OVER () FROM people p` + where + " ORDER BY " + c.OrderBy
	args := c.Args
	if c.Limit > 0 {
		q += " LIMIT ? OFFSET ?"
		args = append(slices.Clone(args), c.Limit, c.Offset)
	}
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return query.Page[Person]{}, errs.Unexpected(fmt.Errorf("could not list people, %w", err), attrs...)
	}
	defer rows.Close()

	out := []Person{}
	total := 0
	for rows.Next() {
		p, err := scanPerson(rows, &total)
		if err != nil {
			return query.Page[Person]{}, errs.Unexpected(fmt.Errorf("could not read person, %w", err), attrs...)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return query.Page[Person]{}, errs.Unexpected(fmt.Errorf("could not list people, %w", err), attrs...)
	}
	// A page past the end has no rows to carry the count.
	if len(out) == 0 && c.Offset > 0 {
		if total, err = s.countPeople(ctx, where, c.Args); err != nil {
			return query.Page[Person]{}, err
		}
	}
	return query.NewPage(out, total, c.View), nil
}

func (s *Store) countPeople(ctx context.Context, where string, args []any) (int, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM people p`+where, args...).Scan(&n); err != nil {
		return 0, errs.Unexpected(fmt.Errorf("could not count people, %w", err), slog.String("op", "list_people"))
	}
	return n, nil
}

// DeletePerson marks a person deleted. They keep their name and identities
// until a purge.
func (s *Store) DeletePerson(ctx context.Context, id int64) error {
	return s.write(ctx, "delete_person", func(tx *sql.Tx, now string) (bool, error) {
		if _, err := livePerson(ctx, tx, id); err != nil {
			return false, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE people SET deleted_at = ? WHERE id = ?`, now, id); err != nil {
			return false, fmt.Errorf("could not delete person, %w", err)
		}
		return true, record(ctx, tx, changeRow{kind: PersonDeleted, personID: id})
	}, slog.Int64("person", id))
}

func (s *Store) RestorePerson(ctx context.Context, id int64) error {
	return s.write(ctx, "restore_person", func(tx *sql.Tx, now string) (bool, error) {
		if _, err := deletedPerson(ctx, tx, id); err != nil {
			return false, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE people SET deleted_at = NULL WHERE id = ?`, id); err != nil {
			return false, fmt.Errorf("could not restore person, %w", err)
		}
		return true, record(ctx, tx, changeRow{kind: PersonRestored, personID: id})
	}, slog.Int64("person", id))
}

// PurgePerson permanently removes a deleted person and their history, and
// takes them off every issue they were on, live or deleted.
func (s *Store) PurgePerson(ctx context.Context, id int64) error {
	return s.write(ctx, "purge_person", func(tx *sql.Tx, now string) (bool, error) {
		if _, err := deletedPerson(ctx, tx, id); err != nil {
			return false, err
		}
		held, err := idsWhere(ctx, tx, `id IN (SELECT issue_id FROM issue_people WHERE person_id = ?)`, id)
		if err != nil {
			return false, err
		}
		// Saved as an update, so each issue records the change as a project
		// purge has its issues record theirs.
		gone := newPersonSet([]int64{id})
		for _, issue := range held {
			old, err := loadIssueRow(ctx, tx, issue.(int64))
			if err != nil {
				return false, err
			}
			row := old
			row.WaitingOn, row.OwedTo = newPersonSet(old.WaitingOn.minus(gone)), newPersonSet(old.OwedTo.minus(gone))
			if row.Status == StatusWaiting && row.WaitingOn == "" {
				row.Status = StatusOpen
			}
			if err := saveIssue(ctx, tx, issue.(int64), old, row, now); err != nil {
				return false, err
			}
		}
		// Only person events set person_id, so their issues' events stay.
		if _, err := tx.ExecContext(ctx, `DELETE FROM changes WHERE person_id = ?`, id); err != nil {
			return false, fmt.Errorf("could not erase person history, %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM people WHERE id = ?`, id); err != nil {
			return false, fmt.Errorf("could not purge person, %w", err)
		}
		return true, pruneChangesets(ctx, tx)
	}, slog.Int64("person", id))
}
