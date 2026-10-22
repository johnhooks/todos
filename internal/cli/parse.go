package cli

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"todos/internal/errs"
	"todos/internal/store"
)

const dateFormat = "2006-01-02"

func parseID(kind, v string) (int64, error) {
	id, err := strconv.ParseInt(v, 10, 64)
	if err != nil || id <= 0 {
		return 0, usagef("%q is not %s id", v, kind)
	}
	return id, nil
}

func parseIDs(kind string, vs []string) ([]int64, error) {
	ids := make([]int64, len(vs))
	for i, v := range vs {
		id, err := parseID(kind, v)
		if err != nil {
			return nil, err
		}
		ids[i] = id
	}
	return ids, nil
}

// parseDate accepts YYYY-MM-DD, today and tomorrow, by the local calendar;
// empty stays empty so it can clear a field. It checks here so a bad value
// names the flag rather than the store's column.
func (a *app) parseDate(flag, v string) (string, error) {
	switch strings.ToLower(v) {
	case "":
		return "", nil
	case "today":
		return a.now().Format(dateFormat), nil
	case "tomorrow":
		return a.now().AddDate(0, 0, 1).Format(dateFormat), nil
	}
	if _, err := time.Parse(dateFormat, v); err != nil {
		return "", errs.Field(flag, fmt.Sprintf("--%s must be a date in YYYY-MM-DD form, today or tomorrow.", flag))
	}
	return v, nil
}

// projectID resolves a project given by id or by name ignoring case. An
// empty ref is 0, no project. A name is found among live and deleted
// projects, so the command then answers for that project as it would for
// its id; an id is passed on for the store to check.
func projectID(ctx context.Context, s store.Projects, ref string) (int64, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return 0, nil
	}
	if id, err := strconv.ParseInt(ref, 10, 64); err == nil && id > 0 {
		return id, nil
	}
	p, err := s.ProjectByName(ctx, ref)
	if err != nil {
		return 0, err
	}
	return p.ID, nil
}

// personID resolves a person given by id or by name ignoring case, among
// live and deleted people, as projectID resolves a project.
func personID(ctx context.Context, s store.People, ref string) (int64, error) {
	ref = strings.TrimSpace(ref)
	if id, err := strconv.ParseInt(ref, 10, 64); err == nil && id > 0 {
		return id, nil
	}
	p, err := s.PersonByName(ctx, ref)
	if err != nil {
		return 0, err
	}
	return p.ID, nil
}

// findPerson reads a person given as personID takes one, for a command that
// needs more than the id. A name is found and read in one lookup.
func findPerson(ctx context.Context, s store.People, ref string) (store.Person, error) {
	ref = strings.TrimSpace(ref)
	if id, err := strconv.ParseInt(ref, 10, 64); err == nil && id > 0 {
		return s.GetPerson(ctx, id)
	}
	return s.PersonByName(ctx, ref)
}

// listFlag reads a repeatable flag that replaces a whole list. One empty value
// gives an empty list, which clears it; an empty value among others is a
// usage error, so it is never read as one of them.
func listFlag(flag string, values []string) ([]string, error) {
	if len(values) == 1 && strings.TrimSpace(values[0]) == "" {
		return []string{}, nil
	}
	for _, v := range values {
		if strings.TrimSpace(v) == "" {
			return nil, usagef("--%s has an empty value among others; give it alone to clear", flag)
		}
	}
	return values, nil
}

// personIDs resolves the people a repeatable flag names, read as listFlag
// reads a list.
func personIDs(ctx context.Context, s store.People, flag string, refs []string) ([]int64, error) {
	refs, err := listFlag(flag, refs)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(refs))
	for _, ref := range refs {
		id, err := personID(ctx, s, ref)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// text returns v, or standard input when v is "-", for long notes and comments.
func (a *app) text(v string) (string, error) {
	if v != "-" {
		return v, nil
	}
	b, err := io.ReadAll(a.stdin)
	if err != nil {
		return "", errs.Unexpected(fmt.Errorf("could not read standard input, %w", err))
	}
	return strings.TrimRight(string(b), "\r\n"), nil
}
