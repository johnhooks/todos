package cli

import (
	"strings"

	"github.com/spf13/cobra"

	"todos/internal/errs"
	"todos/internal/query"
	"todos/internal/store"
)

func (a *app) addCmd() *cobra.Command {
	var in store.NewIssue
	var priority, due, snooze, project, status string
	var waitOn, owedTo []string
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
			in.Status = store.Status(status)
			if in.Notes, err = a.text(in.Notes); err != nil {
				return err
			}
			if in.DueOn, err = a.parseDate("due", due); err != nil {
				return err
			}
			if in.SnoozedUntil, err = a.parseDate("snooze", snooze); err != nil {
				return err
			}
			if in.WaitingOn, err = personIDs(ctx, s, "wait-on", waitOn); err != nil {
				return err
			}
			if in.OwedTo, err = personIDs(ctx, s, "owed-to", owedTo); err != nil {
				return err
			}
			if cmd.Flags().Changed("project") {
				id, err := projectID(ctx, s, project)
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
	f.StringVar(&status, "status", "", "open, doing, waiting, someday, done or dropped")
	f.StringVar(&in.Notes, "notes", "", "notes; - reads them from standard input")
	f.StringVarP(&priority, "priority", "p", "", "urgent, high, medium or low")
	f.StringArrayVar(&waitOn, "wait-on", nil, "a person it waits on, by id or name; makes it waiting (repeatable)")
	f.StringArrayVar(&owedTo, "owed-to", nil, "a person it is owed to, by id or name (repeatable)")
	f.StringVar(&due, "due", "", "due date: YYYY-MM-DD, today or tomorrow")
	f.StringVar(&snooze, "snooze", "", "hide it until this date")
	f.BoolVar(&in.Today, "today", false, "pick it for today")
	f.Int64Var(&in.ParentID, "parent", 0, "parent issue id; the project is taken from it")
	f.StringVar(&project, "project", "", "project id or name")
	f.StringVar(&in.Source, "source", "", "where it was captured")
	f.StringArrayVar(&in.Links, "link", nil, "a URL or path to link; repeatable")
	return cmd
}

// filterFlags are the list flags that add filters; --view stands in for all
// of them.
var filterFlags = []string{"status", "all", "text", "due", "parent", "top", "project", "label", "person",
	"priority", "link", "closed-since", "snoozed", "deleted", "blocked"}

func (a *app) listCmd() *cobra.Command {
	var statuses, priorities, labels []string
	var all, top, snoozed, deleted, blocked bool
	var text, due, project, person, link, closedSince string
	var parent int64
	var vf viewFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List issues; open, doing and waiting by default",
		Args:  args(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			changed := cmd.Flags().Changed
			v, given, err := vf.parse(a, cmd, filterFlags)
			if err != nil {
				return err
			}
			if given {
				return listPage[store.Issue, issueOut](ctx, a, issueLister, v, nil)
			}

			s, err := a.open(ctx)
			if err != nil {
				return err
			}
			var b viewBuilder
			add := b.add
			if all {
				add("all", query.IsAny("status", store.Statuses()))
				add("all", query.IsAny("snoozed", []bool{true, false}))
			} else if len(statuses) > 0 {
				add("status", query.IsAny("status", statuses))
			}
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
				if strings.TrimSpace(project) == "" {
					return errs.Field("project", "--project takes a project id or name.")
				}
				id, err := projectID(ctx, s, project)
				if err != nil {
					return err
				}
				// A filter on a missing id would only list nothing.
				if id > 0 {
					if _, err := s.GetProject(ctx, id); err != nil {
						return err
					}
				}
				add("project", query.Is("project_id", id))
			}
			if len(labels) > 0 {
				add("label", query.IsAll("labels", labels))
			}
			if changed("person") {
				if strings.TrimSpace(person) == "" {
					return errs.Field("person", "--person takes a person id or name.")
				}
				// Read, not only resolved, since a filter on a missing id
				// would only list nothing.
				p, err := findPerson(ctx, s, person)
				if err != nil {
					return err
				}
				add("person", query.Is("person", p.ID))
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
			b.view.Search = text
			if err := vf.apply(cmd, &b.view, "priority"); err != nil {
				return err
			}
			return listPage(ctx, a, issueLister, b.view, &b)
		},
	}
	fl := cmd.Flags()
	fl.StringSliceVar(&statuses, "status", nil, "open, doing, waiting, someday, done or dropped (repeatable)")
	fl.BoolVar(&all, "all", false, "every status, snoozed or not")
	fl.StringVar(&text, "text", "", "text in the title or notes")
	fl.StringVar(&due, "due", "", "due on or before this date")
	fl.Int64Var(&parent, "parent", 0, "only direct sub-issues of this issue")
	fl.BoolVar(&top, "top", false, "only issues without a parent")
	fl.StringVar(&project, "project", "", "project id or name")
	fl.StringArrayVar(&labels, "label", nil, "issues carrying this label (repeatable; all must match)")
	fl.StringVar(&person, "person", "", "waiting on or owed to this person, by id or name")
	fl.StringSliceVar(&priorities, "priority", nil, "only these priorities (repeatable)")
	fl.StringVar(&link, "link", "", "issues linking to this URL or ref")
	fl.StringVar(&closedSince, "closed-since", "", "closed on or after this date")
	fl.BoolVar(&snoozed, "snoozed", false, "include snoozed issues")
	fl.BoolVar(&deleted, "deleted", false, "only deleted issues")
	fl.BoolVar(&blocked, "blocked", false, "only issues blocked by an issue not done or dropped")
	vf.register(cmd, "priority, due_on, created_at, updated_at, closed_at, title or id", "issues")
	return cmd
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
	var title, notes, priority, status, due, snooze, project, comment string
	var waitOn, owedTo []string
	var parent int64
	var today bool
	cmd := &cobra.Command{
		Use:   "edit <id>",
		Short: "Change an issue's fields; an empty value clears an optional one",
		Args:  args(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			id, err := parseID("an issue", argv[0])
			if err != nil {
				return err
			}
			if !anyChanged(cmd, "title", "notes", "priority", "status", "wait-on", "owed-to", "due", "snooze", "today", "parent", "project", "comment") {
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
				ids, err := personIDs(ctx, s, "wait-on", waitOn)
				if err != nil {
					return err
				}
				p.WaitingOn = &ids
			}
			if changed("owed-to") {
				ids, err := personIDs(ctx, s, "owed-to", owedTo)
				if err != nil {
					return err
				}
				p.OwedTo = &ids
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
			if changed("today") {
				p.Today = &today
			}
			if changed("parent") {
				p.ParentID = &parent
			}
			if changed("project") {
				pid, err := projectID(ctx, s, project)
				if err != nil {
					return err
				}
				p.ProjectID = &pid
			}
			if p.Comment, err = a.commentFlag(cmd, comment); err != nil {
				return err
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
	f.StringVar(&status, "status", "", "open, doing, waiting, someday, done or dropped")
	f.StringArrayVar(&waitOn, "wait-on", nil, "a person it waits on, by id or name (repeatable); empty clears")
	f.StringArrayVar(&owedTo, "owed-to", nil, "a person it is owed to, by id or name (repeatable); empty clears")
	f.StringVar(&due, "due", "", "due date: YYYY-MM-DD, today or tomorrow")
	f.StringVar(&snooze, "snooze", "", "hide it until this date")
	f.BoolVar(&today, "today", false, "pick it for today; --today=false unpicks it")
	f.Int64Var(&parent, "parent", 0, "parent issue id; 0 makes it top level")
	f.StringVar(&project, "project", "", "project id or name; empty removes it")
	addCommentFlag(cmd, &comment)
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
