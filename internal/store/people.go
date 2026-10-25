package store

import (
	"context"
	"database/sql"
	jsonv2 "encoding/json/v2"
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

// Person is someone issues wait on or are owed to, known by their ids in each
// service the work lives in. Each list is ordered ignoring case.
type Person struct {
	Revision     int64
	ID           int64
	Name         string
	Emails       []string // as written
	GitHubLogins []string // as written
	LinearIDs    []string // lowercase
	SlackIDs     []string // capitals
	Notes        string
	// PrivateNotes are the owner's alone: no search reads them, and no tool
	// that serves an agent passes them on.
	PrivateNotes string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    time.Time // zero while live
}

type NewPerson struct {
	Name         string
	Emails       []string
	GitHubLogins []string
	LinearIDs    []string
	SlackIDs     []string
	Notes        string
	PrivateNotes string
}

// PersonPatch changes the fields it sets. A list of ids replaces that
// service's whole list; an empty list, or empty notes, clears it.
type PersonPatch struct {
	Name         *string
	Emails       *[]string
	GitHubLogins *[]string
	LinearIDs    *[]string
	SlackIDs     *[]string
	Notes        *string
	PrivateNotes *string
	IfRevision   *int64
}

// The lists of identities each type holds, in the order of services.

func (p *Person) lists() [len(services)]*[]string {
	return [...]*[]string{&p.Emails, &p.GitHubLogins, &p.LinearIDs, &p.SlackIDs}
}

func (in NewPerson) lists() [len(services)]*[]string {
	return [...]*[]string{&in.Emails, &in.GitHubLogins, &in.LinearIDs, &in.SlackIDs}
}

func (p PersonPatch) lists() [len(services)]*[]string {
	return [...]*[]string{p.Emails, p.GitHubLogins, p.LinearIDs, p.SlackIDs}
}

type personRow struct {
	Name         string
	Identities   [len(services)]identityList
	Notes        string
	PrivateNotes string
	DeletedAt    string
}

// service is one the work lives in. The CHECK on person_identities.service
// lists them again, so a new one goes there too.
type service struct {
	field string // in the API and in history
	name  string // in person_identities
	label string // starting a message
	noun  string // within one
	form  string // what a value must look like
	// normal checks a value and returns its stored form.
	normal func(string) (string, bool)
	// key is what a value is matched by, written or stored.
	key func(string) string
}

var services = [...]service{
	{"email", "email", "Email", "email", "an address such as sam@example.com", normalEmail, fold},
	{"github", "github", "GitHub login", "GitHub login", "1 to 39 letters, digits and single hyphens", normalGitHub,
		func(v string) string { return fold(strings.TrimPrefix(v, "@")) }},
	{"linear_id", "linear", "Linear id", "Linear id", "a UUID", normalLinearID, strings.ToLower},
	{"slack_id", "slack", "Slack id", "Slack id", "a member id such as U0123ABCD", normalSlackID, strings.ToUpper},
}

// identityList is a person's values in one service, ordered by key and joined
// by line breaks, which no value holds, so personRow stays comparable.
type identityList string

func newIdentityList(sv service, values []string) identityList {
	slices.SortFunc(values, func(a, b string) int { return strings.Compare(sv.key(a), sv.key(b)) })
	return identityList(strings.Join(values, "\n"))
}

func (l identityList) values() []string {
	if l == "" {
		return nil
	}
	return strings.Split(string(l), "\n")
}

// MarshalJSON writes the list as an array, as history records it.
func (l identityList) MarshalJSON() ([]byte, error) { return jsonv2.Marshal(l.values()) }

// orNil is the list as history records a field: nil when empty.
func (l identityList) orNil() any {
	if l == "" {
		return nil
	}
	return l
}

func (s *Store) CreatePerson(ctx context.Context, in NewPerson) (Person, error) {
	var id int64
	err := s.write(ctx, "create_person", func(tx *sql.Tx, now string) (bool, error) {
		row := personRow{Name: in.Name, Notes: in.Notes, PrivateNotes: in.PrivateNotes}
		if err := applyPersonRules(ctx, tx, 0, &personRow{}, &row, in.lists(), true); err != nil {
			return false, err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO people (name, name_key, notes, private_notes, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)`, row.Name, fold(row.Name), row.Notes, row.PrivateNotes, now, now)
		if err != nil {
			return false, fmt.Errorf("could not insert person, %w", err)
		}
		if id, err = res.LastInsertId(); err != nil {
			return false, err
		}
		if err := saveIdentities(ctx, tx, id, personRow{}, row); err != nil {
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
		if p.IfRevision != nil {
			if err := personUnchangedSince(ctx, tx, id, *p.IfRevision); err != nil {
				return false, err
			}
		}
		row := old
		if p.Name != nil {
			row.Name = *p.Name
		}
		if p.Notes != nil {
			row.Notes = *p.Notes
		}
		if p.PrivateNotes != nil {
			row.PrivateNotes = *p.PrivateNotes
		}
		if err := applyPersonRules(ctx, tx, id, &old, &row, p.lists(), false); err != nil {
			return false, err
		}
		if row == old {
			return false, nil
		}
		_, err = tx.ExecContext(ctx, `UPDATE people SET revision = revision + 1, name = ?, name_key = ?, notes = ?, private_notes = ?, updated_at = ? WHERE id = ?`,
			row.Name, fold(row.Name), row.Notes, row.PrivateNotes, now, id)
		if err != nil {
			return false, fmt.Errorf("could not update person, %w", err)
		}
		if err := saveIdentities(ctx, tx, id, old, row); err != nil {
			return false, err
		}
		return true, record(ctx, tx, changeRow{kind: PersonUpdated, personID: id, fields: diffFields(old.fields(), row.fields())})
	}, slog.Int64("person", id))
	if err != nil {
		return Person{}, err
	}
	return s.person(ctx, id)
}

// personUnchangedSince compares under the writer lock held by Store.write.
func personUnchangedSince(ctx context.Context, tx *sql.Tx, id int64, read int64) error {
	if err := CheckRevision(read); err != nil {
		return err
	}
	var revision int64
	if err := tx.QueryRowContext(ctx, `SELECT revision FROM people WHERE id = ?`, id).Scan(&revision); err != nil {
		return fmt.Errorf("could not load person, %w", err)
	}
	if read != revision {
		return errs.NewField(errs.PersonStale, "if_revision", fmt.Sprintf("Person %d has changed since it was read; read it again and re-evaluate the edit.", id))
	}
	return nil
}

// applyPersonRules checks row against old. given holds the identities the
// write gives for each service, nil for one it leaves alone.
func applyPersonRules(ctx context.Context, tx *sql.Tx, id int64, old, row *personRow, given [len(services)]*[]string, isNew bool) error {
	var err error
	if row.Name, err = setLine(isNew, old.Name, "name", "Name", row.Name, true); err != nil {
		return err
	}
	// Checked only when the name is set, as for projects.
	if (isNew || row.Name != old.Name) && allDigits(row.Name) {
		return errs.Field("name", "Person name cannot be only digits; it would be read as an id.")
	}
	for i, sv := range services {
		if given[i] != nil {
			if row.Identities[i], err = identities(sv, old.Identities[i], *given[i]); err != nil {
				return err
			}
		}
	}
	if row.Notes, err = setText(isNew, old.Notes, "notes", "Notes", row.Notes); err != nil {
		return err
	}
	if row.PrivateNotes, err = setText(isNew, old.PrivateNotes, "private_notes", "Private notes", row.PrivateNotes); err != nil {
		return err
	}

	// A deleted person keeps their name and identities until purged, so a
	// restore cannot collide.
	var deleted sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT deleted_at FROM people WHERE name_key = ? AND id != ?`, fold(row.Name), id).Scan(&deleted)
	if err := taken(err, deleted, "name", fmt.Sprintf("the name %q", row.Name)); err != nil {
		return err
	}
	for i, sv := range services {
		held := map[string]bool{}
		for _, v := range old.Identities[i].values() {
			held[sv.key(v)] = true
		}
		for _, v := range row.Identities[i].values() {
			if held[sv.key(v)] {
				continue
			}
			err := tx.QueryRowContext(ctx, `SELECT p.deleted_at FROM person_identities pi JOIN people p ON p.id = pi.person_id
				WHERE pi.service = ? AND pi.value_key = ? AND pi.person_id != ?`, sv.name, sv.key(v), id).Scan(&deleted)
			if err := taken(err, deleted, sv.field, fmt.Sprintf("the %s %q", sv.noun, v)); err != nil {
				return err
			}
		}
	}
	return nil
}

// identities turns the values given for a service into the list stored. A
// value given exactly as held is kept unchecked, as any stored value carried
// over is; any other is checked and stored normalised, replacing a held one
// with its key. A key given twice counts once, as first given.
func identities(sv service, held identityList, given []string) (identityList, error) {
	kept := map[string]bool{}
	for _, v := range held.values() {
		kept[v] = true
	}
	seen := map[string]bool{}
	var out []string
	for _, v := range given {
		if !kept[v] {
			line, err := singleLine(sv.field, sv.label, v, false)
			if err != nil {
				return "", err
			}
			var ok bool
			if v, ok = sv.normal(line); !ok {
				return "", errs.Field(sv.field, sv.label+" must be "+sv.form+".")
			}
		}
		if k := sv.key(v); !seen[k] {
			seen[k] = true
			out = append(out, v)
		}
	}
	return newIdentityList(sv, out), nil
}

// taken reads a lookup for someone else holding a value: none found, or
// person_exists saying whether they are deleted.
func taken(err error, deleted sql.NullString, field, held string) error {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil
	case err != nil:
		return fmt.Errorf("could not check %s, %w", field, err)
	case deleted.Valid:
		return errs.NewField(errs.PersonExists, field, fmt.Sprintf("A deleted person has %s; restore or purge them.", held))
	}
	return errs.NewField(errs.PersonExists, field, fmt.Sprintf("Another person has %s.", held))
}

// saveIdentities writes the values that left and joined each list between old
// and row. A new spelling leaves and joins under one key, so deletes go first.
func saveIdentities(ctx context.Context, tx *sql.Tx, id int64, old, row personRow) error {
	for i, sv := range services {
		was, now := old.Identities[i].values(), row.Identities[i].values()
		for _, v := range was {
			if slices.Contains(now, v) {
				continue
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM person_identities WHERE person_id = ? AND service = ? AND value_key = ?`,
				id, sv.name, sv.key(v)); err != nil {
				return fmt.Errorf("could not remove %s, %w", sv.noun, err)
			}
		}
		for _, v := range now {
			if slices.Contains(was, v) {
				continue
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO person_identities (person_id, service, value, value_key) VALUES (?, ?, ?, ?)`,
				id, sv.name, v, sv.key(v)); err != nil {
				return fmt.Errorf("could not add %s, %w", sv.noun, err)
			}
		}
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
	var deleted sql.NullString
	err := q.QueryRowContext(ctx, `SELECT name, notes, private_notes, deleted_at FROM people WHERE id = ?`, id).
		Scan(&r.Name, &r.Notes, &r.PrivateNotes, &deleted)
	if errors.Is(err, sql.ErrNoRows) {
		return r, errs.New(errs.PersonNotFound, fmt.Sprintf("Person %d does not exist.", id))
	}
	if err != nil {
		return r, fmt.Errorf("could not load person, %w", err)
	}
	r.DeletedAt = deleted.String
	lists, err := identitiesFor(ctx, q, []int64{id})
	if err != nil {
		return r, err
	}
	for i, sv := range services {
		r.Identities[i] = newIdentityList(sv, lists[id][i])
	}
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

const personColumns = `p.revision, p.id, p.name, p.notes, p.private_notes, p.created_at, p.updated_at, p.deleted_at`

func scanPerson(sc interface{ Scan(...any) error }, extra ...any) (Person, error) {
	var p Person
	var created, updated string
	var deleted sql.NullString
	if err := sc.Scan(append([]any{&p.Revision, &p.ID, &p.Name, &p.Notes, &p.PrivateNotes, &created, &updated, &deleted}, extra...)...); err != nil {
		return p, err
	}
	p.CreatedAt, p.UpdatedAt = parseTime(created), parseTime(updated)
	if deleted.Valid {
		p.DeletedAt = parseTime(deleted.String)
	}
	return p, nil
}

// identitiesFor returns the identities of each person, keyed by their id: a
// list per service, in the order of services, each ordered by key.
func identitiesFor(ctx context.Context, q queryer, ids []int64) (map[int64][len(services)][]string, error) {
	out := map[int64][len(services)][]string{}
	for batch := range slices.Chunk(ids, batchSize) {
		if err := identitiesBatch(ctx, q, batch, out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func identitiesBatch(ctx context.Context, q queryer, ids []int64, out map[int64][len(services)][]string) error {
	rows, err := q.QueryContext(ctx, `SELECT person_id, service, value FROM person_identities
		WHERE person_id IN (`+placeholders(len(ids))+`) ORDER BY value_key`, anys(ids)...)
	if err != nil {
		return fmt.Errorf("could not load identities, %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var name, v string
		if err := rows.Scan(&id, &name, &v); err != nil {
			return fmt.Errorf("could not read identity, %w", err)
		}
		i := slices.IndexFunc(services[:], func(sv service) bool { return sv.name == name })
		lists := out[id]
		lists[i] = append(lists[i], v)
		out[id] = lists
	}
	return rows.Err()
}

// withIdentities fills in the identities of each person in ps.
func (s *Store) withIdentities(ctx context.Context, ps []Person) error {
	ids := make([]int64, len(ps))
	for i, p := range ps {
		ids[i] = p.ID
	}
	lists, err := identitiesFor(ctx, s.db, ids)
	if err != nil {
		return err
	}
	for i := range ps {
		for j, l := range ps[i].lists() {
			*l = lists[ps[i].ID][j]
		}
	}
	return nil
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
	one := []Person{p}
	if err := s.withIdentities(ctx, one); err != nil {
		return p, errs.Unexpected(err, slog.Int64("person", id))
	}
	return one[0], nil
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
	if err := s.withIdentities(ctx, out); err != nil {
		return query.Page[Person]{}, errs.Unexpected(err, attrs...)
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
		if _, err := tx.ExecContext(ctx, `UPDATE people SET revision = revision + 1, deleted_at = ? WHERE id = ?`, now, id); err != nil {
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
		if _, err := tx.ExecContext(ctx, `UPDATE people SET revision = revision + 1, deleted_at = NULL WHERE id = ?`, id); err != nil {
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
		if _, err := tx.ExecContext(ctx, `DELETE FROM person_identities WHERE person_id = ?`, id); err != nil {
			return false, fmt.Errorf("could not purge identities, %w", err)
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
