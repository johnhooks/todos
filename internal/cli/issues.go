package cli

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/spf13/cobra"

	"todos/internal/errs"
	"todos/internal/query"
	"todos/internal/store"
)

func (a *app) addCmd() *cobra.Command {
	var in store.NewIssue
	var priority, due, snooze, project string
	cmd := &cobra.Command{
		Use:   "add <title>",
		Short: "Add an issue",
		Args:  args(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			ctx := cmd.Context()
			s, err := a.open(ctx)
			if err != nil {
				return err
			}
			in.Title = argv[0]
			in.Priority = store.Priority(priority)
			if in.Notes, err = a.text(in.Notes); err != nil {
				return err
			}
			if in.DueOn, err = a.parseDate("due", due); err != nil {
				return err
			}
			if in.SnoozedUntil, err = a.parseDate("snooze", snooze); err != nil {
				return err
			}
			if in.WaitingOn != "" {
				in.Status = store.StatusWaiting
			}
			if cmd.Flags().Changed("project") {
				id, err := projectID(ctx, s, project, false)
				if err != nil {
					return err
				}
				in.ProjectID = &id
			}
			is, err := s.AddIssue(ctx, in)
			if err != nil {
				return err
			}
			return a.printIssue(is)
		},
	}
	f := cmd.Flags()
	f.StringVar(&in.Notes, "notes", "", "notes; - reads them from standard input")
	f.StringVarP(&priority, "priority", "p", "", "urgent, high, medium or low")
	f.StringVar(&in.WaitingOn, "wait-on", "", "who it waits on; makes it waiting")
	f.StringVar(&in.OwedTo, "owed-to", "", "who it is owed to")
	f.StringVar(&due, "due", "", "due date: YYYY-MM-DD, today or tomorrow")
	f.StringVar(&snooze, "snooze", "", "hide it until this date")
	f.Int64Var(&in.ParentID, "parent", 0, "parent issue id; the project is taken from it")
	f.StringVar(&project, "project", "", "project id or name")
	f.StringVar(&in.Source, "source", "", "where it was captured")
	return cmd
}

// filterFlags are the list flags that add filters; --view stands in for all
// of them, and for the sort and page flags.
var filterFlags = []string{"status", "all", "text", "due", "parent", "top", "project", "label", "person",
	"priority", "link", "closed-since", "snoozed", "deleted", "blocked", "sort", "desc", "page", "per-page"}

func (a *app) listCmd() *cobra.Command {
	var statuses, priorities, labels []string
	var all, top, snoozed, deleted, blocked, desc bool
	var text, due, project, person, link, closedSince, sortField, viewJSON string
	var parent int64
	var page, perPage int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List issues; open and waiting by default",
		Args:  args(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			changed := cmd.Flags().Changed
			if changed("view") {
				if anyChanged(cmd, filterFlags...) {
					return usagef("--view holds the whole view; it cannot be combined with filter, sort or page flags")
				}
				v, err := a.parseView(viewJSON)
				if err != nil {
					return err
				}
				return a.listView(ctx, v, nil)
			}

			s, err := a.open(ctx)
			if err != nil {
				return err
			}
			// flags[i] is the flag that made filter i, so an error can name it.
			var v query.View
			var flags []string
			add := func(flag string, f query.Filter) {
				v.Filters = append(v.Filters, f)
				flags = append(flags, flag)
			}
			if all {
				add("all", query.IsAny("status", store.Statuses()))
				add("all", query.IsAny("snoozed", []bool{true, false}))
			} else if len(statuses) > 0 {
				add("status", query.IsAny("status", statuses))
			}
			v.Search = text
			if due != "" {
				d, err := a.parseDate("due", due)
				if err != nil {
					return err
				}
				add("due", query.Where("due_on", query.OpBeforeInc, d))
			}
			if changed("parent") {
				add("parent", query.Is("parent_id", parent))
			}
			if top {
				add("top", query.Is("parent_id", nil))
			}
			if changed("project") {
				id, err := projectID(ctx, s, project, false)
				if err != nil {
					return err
				}
				add("project", query.Is("project_id", id))
			}
			if len(labels) > 0 {
				add("label", query.IsAll("labels", labels))
			}
			if changed("person") {
				add("person", query.Is("person", person))
			}
			if len(priorities) > 0 {
				add("priority", query.IsAny("priority", priorities))
			}
			if changed("link") {
				add("link", query.Is("link", link))
			}
			if closedSince != "" {
				d, err := a.parseDate("closed-since", closedSince)
				if err != nil {
					return err
				}
				add("closed-since", query.Where("closed_at", query.OpAfterInc, d))
			}
			if snoozed && !all {
				add("snoozed", query.IsAny("snoozed", []bool{true, false}))
			}
			if deleted {
				add("deleted", query.Is("deleted", true))
			}
			if blocked {
				add("blocked", query.Is("blocked", true))
			}
			if sortField != "" || desc {
				v.Sort = &query.Sort{Field: sortField, Direction: query.Asc}
				if sortField == "" {
					v.Sort.Field = "priority"
				}
				if desc {
					v.Sort.Direction = query.Desc
				}
			}
			v.Page, v.PerPage = page, perPage
			return a.listView(ctx, v, flags)
		},
	}
	fl := cmd.Flags()
	fl.StringSliceVar(&statuses, "status", nil, "only these statuses (repeatable)")
	fl.BoolVar(&all, "all", false, "every status, snoozed or not")
	fl.StringVar(&text, "text", "", "text in the title or notes")
	fl.StringVar(&due, "due", "", "due on or before this date")
	fl.Int64Var(&parent, "parent", 0, "only direct sub-issues of this issue")
	fl.BoolVar(&top, "top", false, "only issues without a parent")
	fl.StringVar(&project, "project", "", "project id or name")
	fl.StringArrayVar(&labels, "label", nil, "issues carrying this label (repeatable; all must match)")
	fl.StringVar(&person, "person", "", "waiting on or owed to this person")
	fl.StringSliceVar(&priorities, "priority", nil, "only these priorities (repeatable)")
	fl.StringVar(&link, "link", "", "issues linking to this URL or ref")
	fl.StringVar(&closedSince, "closed-since", "", "closed on or after this date")
	fl.BoolVar(&snoozed, "snoozed", false, "include snoozed issues")
	fl.BoolVar(&deleted, "deleted", false, "only deleted issues")
	fl.BoolVar(&blocked, "blocked", false, "only issues blocked by an open or waiting issue")
	fl.StringVar(&sortField, "sort", "", "sort by priority, due_on, created_at, updated_at, closed_at, title or id")
	fl.BoolVar(&desc, "desc", false, "sort in descending order")
	fl.IntVar(&page, "page", 0, "page number, from 1")
	fl.IntVar(&perPage, "per-page", 0, "issues per page; 0 lists every match")
	fl.StringVar(&viewJSON, "view", "", "the whole view as JSON; - reads it from standard input")
	return cmd
}

// listView lists a view and prints the page. When the view was built from
// flags, flags[i] names the flag behind filter i, and an error about that
// filter names the flag instead.
func (a *app) listView(ctx context.Context, v query.View, flags []string) error {
	s, err := a.open(ctx)
	if err != nil {
		return err
	}
	page, err := s.ListIssues(ctx, v)
	if err != nil {
		return flagError(err, flags)
	}
	return a.printPage(page)
}

func flagError(err error, flags []string) error {
	var fe *query.FilterError
	if !errors.As(err, &fe) || fe.Index >= len(flags) {
		return err
	}
	return errs.Field(flags[fe.Index], "--"+flags[fe.Index]+": "+fe.Detail)
}

// parseView reads a view given inline or, for "-", from standard input.
// Unknown keys are refused, so a typo is not silently a wider list.
func (a *app) parseView(v string) (query.View, error) {
	raw, err := a.text(v)
	if err != nil {
		return query.View{}, err
	}
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	dec.UseNumber()
	var view query.View
	if err := dec.Decode(&view); err != nil {
		return query.View{}, usagef("--view is not a valid view: %v", err)
	}
	if dec.More() {
		return query.View{}, usagef("--view holds more than one JSON value")
	}
	return view, nil
}

func (a *app) showCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <id>",
		Short: "Show an issue with its sub-issues, relations, links and comments",
		Args:  args(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			id, err := parseID("an issue", argv[0])
			if err != nil {
				return err
			}
			s, err := a.open(cmd.Context())
			if err != nil {
				return err
			}
			d, err := s.GetIssue(cmd.Context(), id)
			if err != nil {
				return err
			}
			return a.printDetail(d)
		},
	}
}

func (a *app) editCmd() *cobra.Command {
	var title, notes, priority, status, waitOn, owedTo, due, snooze, project string
	var parent int64
	cmd := &cobra.Command{
		Use:   "edit <id>",
		Short: "Change an issue's fields; an empty value clears an optional one",
		Args:  args(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			id, err := parseID("an issue", argv[0])
			if err != nil {
				return err
			}
			if !anyChanged(cmd, "title", "notes", "priority", "status", "wait-on", "owed-to", "due", "snooze", "parent", "project") {
				return usagef("edit needs at least one field to change")
			}
			ctx := cmd.Context()
			s, err := a.open(ctx)
			if err != nil {
				return err
			}
			changed := cmd.Flags().Changed
			var p store.IssuePatch
			if changed("title") {
				p.Title = &title
			}
			if changed("notes") {
				if notes, err = a.text(notes); err != nil {
					return err
				}
				p.Notes = &notes
			}
			if changed("priority") {
				pr := store.Priority(priority)
				p.Priority = &pr
			}
			if changed("status") {
				st := store.Status(status)
				p.Status = &st
			}
			if changed("wait-on") {
				p.WaitingOn = &waitOn
			}
			if changed("owed-to") {
				p.OwedTo = &owedTo
			}
			if changed("due") {
				if due, err = a.parseDate("due", due); err != nil {
					return err
				}
				p.DueOn = &due
			}
			if changed("snooze") {
				if snooze, err = a.parseDate("snooze", snooze); err != nil {
					return err
				}
				p.SnoozedUntil = &snooze
			}
			if changed("parent") {
				p.ParentID = &parent
			}
			if changed("project") {
				pid, err := projectID(ctx, s, project, false)
				if err != nil {
					return err
				}
				p.ProjectID = &pid
			}
			is, err := s.UpdateIssue(ctx, id, p)
			if err != nil {
				return err
			}
			return a.printIssue(is)
		},
	}
	f := cmd.Flags()
	f.StringVar(&title, "title", "", "title")
	f.StringVar(&notes, "notes", "", "notes; - reads them from standard input")
	f.StringVarP(&priority, "priority", "p", "", "urgent, high, medium, low or none")
	f.StringVar(&status, "status", "", "open, waiting, done or dropped")
	f.StringVar(&waitOn, "wait-on", "", "who it waits on")
	f.StringVar(&owedTo, "owed-to", "", "who it is owed to")
	f.StringVar(&due, "due", "", "due date: YYYY-MM-DD, today or tomorrow")
	f.StringVar(&snooze, "snooze", "", "hide it until this date")
	f.Int64Var(&parent, "parent", 0, "parent issue id; 0 makes it top level")
	f.StringVar(&project, "project", "", "project id or name; empty removes it")
	return cmd
}

func anyChanged(cmd *cobra.Command, names ...string) bool {
	for _, name := range names {
		if cmd.Flags().Changed(name) {
			return true
		}
	}
	return false
}
