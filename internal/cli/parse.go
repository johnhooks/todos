package cli

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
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

// projectID resolves a project given by id or by name ignoring case. An empty
// ref is 0, no project. A name is looked up among live projects, or among
// deleted ones when deleted is set; an id is passed on for the store to check.
func projectID(ctx context.Context, s *store.Store, ref string, deleted bool) (int64, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return 0, nil
	}
	if id, err := strconv.ParseInt(ref, 10, 64); err == nil && id > 0 {
		return id, nil
	}
	which := query.IsAny("status", store.ProjectStatuses())
	if deleted {
		which = query.Is("deleted", true)
	}
	projects, err := s.ListProjects(ctx, query.View{Filters: []query.Filter{which}})
	if err != nil {
		return 0, err
	}
	// Names that differ only in non-ASCII case can coexist, so the exact name
	// wins and a fold that matches several is refused rather than guessed,
	// since rm and purge act on whichever project this returns.
	var matches []string
	var id int64
	for _, p := range projects.Items {
		if p.Name == ref {
			return p.ID, nil
		}
		if strings.EqualFold(p.Name, ref) {
			matches = append(matches, strconv.FormatInt(p.ID, 10))
			id = p.ID
		}
	}
	switch len(matches) {
	case 0:
		return 0, errs.New(errs.CodeNotFound, fmt.Sprintf("Project %q does not exist.", ref))
	case 1:
		return id, nil
	}
	return 0, errs.New(errs.CodeInvalid, fmt.Sprintf("Project name %q matches more than one project (%s); give the id.", ref, strings.Join(matches, ", ")))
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
