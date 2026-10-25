package cli

import (
	"context"
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"todos/internal/query"
	"todos/internal/store"
)

type projectOut struct {
	ID           int64      `json:"id"`
	Name         string     `json:"name"`
	Description  string     `json:"description,omitempty"`
	Status       string     `json:"status"`
	TargetOn     string     `json:"target_on,omitempty"`
	Color        string     `json:"color"`
	OpenIssues   int        `json:"open_issues"`
	ClosedIssues int        `json:"closed_issues"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	ClosedAt     *time.Time `json:"closed_at,omitempty"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
}

type projectDetailOut struct {
	projectOut
	Issues []issueOut `json:"issues"`
}

func toProject(p store.Project) projectOut {
	return projectOut{
		ID: p.ID, Name: p.Name, Description: p.Description, Status: string(p.Status), TargetOn: p.TargetOn,
		Color: string(p.Color), OpenIssues: p.OpenIssues, ClosedIssues: p.ClosedIssues,
		CreatedAt: p.CreatedAt.UTC(), UpdatedAt: p.UpdatedAt.UTC(),
		ClosedAt: timePtr(p.ClosedAt), DeletedAt: timePtr(p.DeletedAt),
	}
}

func toProjects(ps []store.Project) []projectOut {
	out := make([]projectOut, len(ps))
	for i, p := range ps {
		out[i] = toProject(p)
	}
	return out
}

func (a *app) projectCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "Manage projects; a project is named by id or by name",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return unknownCommand(cmd, args[0])
			}
			return cmd.Help()
		},
	}
	cmd.AddCommand(
		a.projectAddCmd(), a.projectListCmd(), a.projectShowCmd(), a.projectEditCmd(),
		a.projectDeleteCmd("rm", "Delete a project; its issues keep it until a purge", store.Projects.DeleteProject),
		a.projectDeleteCmd("restore", "Restore a deleted project", store.Projects.RestoreProject),
		a.projectPurgeCmd(),
	)
	return cmd
}

func (a *app) projectAddCmd() *cobra.Command {
	var in store.NewProject
	var status, target string
	cmd := &cobra.Command{
		Use:   "add <name>",
		Short: "Create a project",
		Args:  args(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			var err error
			in.Name = argv[0]
			in.Status = store.ProjectStatus(status)
			if in.Description, err = a.text(in.Description); err != nil {
				return err
			}
			if in.TargetOn, err = a.parseDate("target", target); err != nil {
				return err
			}
			s, err := a.open(cmd.Context())
			if err != nil {
				return err
			}
			p, err := s.CreateProject(cmd.Context(), in)
			if err != nil {
				return err
			}
			return a.printProject(p)
		},
	}
	f := cmd.Flags()
	f.StringVar(&in.Description, "description", "", "what the project is; - reads it from standard input")
	f.StringVar(&status, "status", "", "active, paused, done or dropped; default active")
	f.StringVar(&target, "target", "", "target date: YYYY-MM-DD, today or tomorrow")
	return cmd
}

// projectFilterFlags are the project list flags that add filters; --view
// stands in for all of them.
var projectFilterFlags = []string{"status", "all", "deleted", "text"}

func (a *app) projectListCmd() *cobra.Command {
	var statuses []string
	var all, deleted bool
	var text string
	var vf viewFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List projects; active and paused by default",
		Args:  args(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			v, given, err := vf.parse(a, cmd, projectFilterFlags)
			if err != nil {
				return err
			}
			if given {
				return listPage[store.Project, projectOut](cmd.Context(), a, projectLister, v, nil)
			}
			var b viewBuilder
			if all {
				b.add("all", query.IsAny("status", store.ProjectStatuses()))
			} else if len(statuses) > 0 {
				b.add("status", query.IsAny("status", statuses))
			}
			if deleted {
				b.add("deleted", query.Is("deleted", true))
			}
			b.view.Search = text
			if err := vf.apply(cmd, &b.view, "target_on"); err != nil {
				return err
			}
			return listPage(cmd.Context(), a, projectLister, b.view, &b)
		},
	}
	f := cmd.Flags()
	f.StringSliceVar(&statuses, "status", nil, "only these statuses (repeatable)")
	f.BoolVar(&all, "all", false, "every status")
	f.BoolVar(&deleted, "deleted", false, "only deleted projects")
	f.StringVar(&text, "text", "", "text in the name or description")
	vf.register(cmd, "target_on, name, created_at, updated_at, closed_at or id", "projects")
	return cmd
}

func (a *app) projectShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <project>",
		Short: "Show a project and its open, doing and waiting issues",
		Args:  args(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			ctx := cmd.Context()
			s, err := a.open(ctx)
			if err != nil {
				return err
			}
			id, err := projectID(ctx, s, argv[0])
			if err != nil {
				return err
			}
			p, err := s.GetProject(ctx, id)
			if err != nil {
				return err
			}
			// Snoozed issues count among the project's open ones, so they are
			// listed too.
			page, err := s.ListIssues(ctx, query.View{Filters: []query.Filter{
				query.Is("project_id", id), query.IsAny("snoozed", []bool{true, false}),
			}, PerPage: query.EveryMatch})
			if err != nil {
				return err
			}
			issues := page.Items
			if a.json {
				return a.printJSON(projectDetailOut{toProject(p), toIssues(issues)})
			}
			printProjectDetail(a.stdout, p, issues)
			return nil
		},
	}
}

func (a *app) projectEditCmd() *cobra.Command {
	var name, description, status, target string
	cmd := &cobra.Command{
		Use:   "edit <project>",
		Short: "Change a project's fields; an empty value clears an optional one",
		Args:  args(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			if !anyChanged(cmd, "name", "description", "status", "target") {
				return usagef("edit needs at least one field to change")
			}
			ctx := cmd.Context()
			s, err := a.open(ctx)
			if err != nil {
				return err
			}
			id, err := projectID(ctx, s, argv[0])
			if err != nil {
				return err
			}
			changed := cmd.Flags().Changed
			var p store.ProjectPatch
			if changed("name") {
				p.Name = &name
			}
			if changed("description") {
				if description, err = a.text(description); err != nil {
					return err
				}
				p.Description = &description
			}
			if changed("status") {
				st := store.ProjectStatus(status)
				p.Status = &st
			}
			if changed("target") {
				if target, err = a.parseDate("target", target); err != nil {
					return err
				}
				p.TargetOn = &target
			}
			updated, err := s.UpdateProject(ctx, id, p)
			if err != nil {
				return err
			}
			return a.printProject(updated)
		},
	}
	f := cmd.Flags()
	f.StringVar(&name, "name", "", "name")
	f.StringVar(&description, "description", "", "description; - reads it from standard input")
	f.StringVar(&status, "status", "", "active, paused, done or dropped")
	f.StringVar(&target, "target", "", "target date: YYYY-MM-DD, today or tomorrow")
	return cmd
}

// projectDeleteCmd builds project rm and restore.
func (a *app) projectDeleteCmd(name, short string, change func(s store.Projects, ctx context.Context, id int64) error) *cobra.Command {
	return &cobra.Command{
		Use:   name + " <project>",
		Short: short,
		Args:  args(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			ctx := cmd.Context()
			s, err := a.open(ctx)
			if err != nil {
				return err
			}
			id, err := projectID(ctx, s, argv[0])
			if err != nil {
				return err
			}
			if err := change(s, ctx, id); err != nil {
				return err
			}
			p, err := s.GetProject(ctx, id)
			if err != nil {
				return err
			}
			return a.printProject(p)
		},
	}
}

func (a *app) projectPurgeCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "purge <project> --yes",
		Short: "Remove a deleted project and its history for good; its issues stay",
		Args:  args(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			if !yes {
				return usagef("purge cannot be undone; run it again with --yes")
			}
			ctx := cmd.Context()
			s, err := a.open(ctx)
			if err != nil {
				return err
			}
			id, err := projectID(ctx, s, argv[0])
			if err != nil {
				return err
			}
			p, err := s.GetProject(ctx, id)
			if err != nil {
				return err
			}
			if err := s.PurgeProject(ctx, id); err != nil {
				return err
			}
			if a.json {
				return a.printJSON(toProject(p))
			}
			fmt.Fprintf(a.stdout, "Purged project %d, %s.\n", p.ID, clean(p.Name))
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "confirm that the project is removed for good")
	return cmd
}

func (a *app) printProject(p store.Project) error {
	if a.json {
		return a.printJSON(toProject(p))
	}
	projectRows(a.stdout, []store.Project{p}, false)
	return nil
}

func projectRows(w io.Writer, projects []store.Project, header bool) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if header {
		fmt.Fprintln(tw, "ID\tSTATUS\tNAME\tTARGET\tISSUES")
	}
	for _, p := range projects {
		target := p.TargetOn
		if target == "" {
			target = "-"
		}
		status := string(p.Status)
		if !p.DeletedAt.IsZero() {
			status += " (deleted)"
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%d open, %d closed\n", p.ID, status, clean(p.Name), target, p.OpenIssues, p.ClosedIssues)
	}
	tw.Flush()
}

func printProjectDetail(w io.Writer, p store.Project, issues []store.Issue) {
	fmt.Fprintf(w, "Project %d: %s\n", p.ID, clean(p.Name))
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	field := func(label, v string) {
		if v != "" {
			fmt.Fprintf(tw, "%s:\t%s\n", label, v)
		}
	}
	status := string(p.Status)
	if !p.DeletedAt.IsZero() {
		status += " (deleted " + localTime(p.DeletedAt) + ")"
	}
	field("Status", status)
	field("Target", p.TargetOn)
	field("Colour", string(p.Color))
	field("Issues", fmt.Sprintf("%d open, %d closed", p.OpenIssues, p.ClosedIssues))
	field("Created", localTime(p.CreatedAt))
	field("Updated", localTime(p.UpdatedAt))
	if !p.ClosedAt.IsZero() {
		field("Closed", localTime(p.ClosedAt))
	}
	tw.Flush()
	if p.Description != "" {
		fmt.Fprintf(w, "\nDescription:\n%s\n", indent(cleanText(p.Description)))
	}
	if len(issues) > 0 {
		fmt.Fprintln(w, "\nOpen, doing and waiting issues:")
		issueRows(&indentWriter{w: w}, issues, false)
	}
}
