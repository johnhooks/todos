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

// startOfDay is the local midnight of a date flag's day.
func (a *app) startOfDay(flag, v string) (time.Time, error) {
	d, err := a.parseDate(flag, v)
	if err != nil || d == "" {
		return time.Time{}, err
	}
	return time.ParseInLocation(dateFormat, d, time.Local)
}

var allProjectStatuses = []store.ProjectStatus{store.ProjectActive, store.ProjectPaused, store.ProjectDone, store.ProjectDropped}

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
	var projects []store.Project
	var err error
	if deleted {
		projects, err = s.ListDeletedProjects(ctx)
	} else {
		projects, err = s.ListProjects(ctx, allProjectStatuses...)
	}
	if err != nil {
		return 0, err
	}
	for _, p := range projects {
		if strings.EqualFold(p.Name, ref) {
			return p.ID, nil
		}
	}
	return 0, errs.New(errs.CodeNotFound, fmt.Sprintf("Project %q does not exist.", ref))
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
