package cli

import (
	"context"
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"todos/internal/errs"
	"todos/internal/store"
)

type labelOut struct {
	Name       string `json:"name"`
	OpenIssues int    `json:"open_issues"`
}

func (a *app) commentCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "comment <id> <text>",
		Short: "Add a comment to an issue; - reads it from standard input",
		Args:  args(cobra.ExactArgs(2)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			id, err := parseID("an issue", argv[0])
			if err != nil {
				return err
			}
			body, err := a.text(argv[1])
			if err != nil {
				return err
			}
			s, err := a.open(cmd.Context())
			if err != nil {
				return err
			}
			c, err := s.AddComment(cmd.Context(), id, body)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(toComment(c))
			}
			fmt.Fprintf(a.stdout, "Comment %d added to issue %d.\n", c.ID, c.IssueID)
			return nil
		},
	}
}

// labelCmd builds label and unlabel: each name is its own write, so one bad
// name does not stop the rest, and the issue is printed as it ends up.
func (a *app) labelCmd(name, short string, change func(s *store.Store, ctx context.Context, id int64, label string) error) *cobra.Command {
	return &cobra.Command{
		Use:   name + " <id> <label>...",
		Short: short,
		Args:  args(cobra.MinimumNArgs(2)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			ctx := cmd.Context()
			id, err := parseID("an issue", argv[0])
			if err != nil {
				return err
			}
			s, err := a.open(ctx)
			if err != nil {
				return err
			}
			// A missing issue would fail once per label; checking first reports it once.
			if _, err := s.GetIssue(ctx, id); err != nil {
				return err
			}
			failed := false
			for _, l := range argv[1:] {
				if err := change(s, ctx, id, l); err != nil {
					a.printStoreError(err)
					failed = true
				}
			}
			d, err := s.GetIssue(ctx, id)
			if err != nil {
				return err
			}
			if err := a.printIssue(d.Issue); err != nil {
				return err
			}
			if failed {
				return errReported
			}
			return nil
		},
	}
}

func (a *app) labelsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "labels",
		Short: "List labels with their number of open and waiting issues",
		Args:  args(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := a.open(cmd.Context())
			if err != nil {
				return err
			}
			labels, err := s.ListLabels(cmd.Context())
			if err != nil {
				return err
			}
			if a.json {
				out := make([]labelOut, len(labels))
				for i, l := range labels {
					out[i] = labelOut{Name: l.Name, OpenIssues: l.Open}
				}
				return a.printJSON(out)
			}
			if len(labels) == 0 {
				fmt.Fprintln(a.stdout, "No labels.")
				return nil
			}
			tw := tabwriter.NewWriter(a.stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(tw, "LABEL\tOPEN")
			for _, l := range labels {
				fmt.Fprintf(tw, "%s\t%d\n", clean(l.Name), l.Open)
			}
			return tw.Flush()
		},
	}
}

// linkCmd builds link and unlink. Like labelCmd, each link is its own write,
// but it prints the links rather than the issue row, which shows none.
func (a *app) linkCmd(use, short string, change func(s *store.Store, ctx context.Context, id int64, input string) (store.Link, error)) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		Args:  args(cobra.MinimumNArgs(2)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			ctx := cmd.Context()
			id, err := parseID("an issue", argv[0])
			if err != nil {
				return err
			}
			s, err := a.open(ctx)
			if err != nil {
				return err
			}
			// A missing or deleted issue would fail once per link; checking
			// first reports it once.
			d, err := s.GetIssue(ctx, id)
			if err != nil {
				return err
			}
			if !d.DeletedAt.IsZero() {
				return errs.New(errs.CodeConflict, fmt.Sprintf("Issue %d is deleted.", id))
			}
			failed := false
			for _, in := range argv[1:] {
				if _, err := change(s, ctx, id, in); err != nil {
					a.printStoreError(err)
					failed = true
				}
			}
			if d, err = s.GetIssue(ctx, id); err != nil {
				return err
			}
			if err := a.printLinks(d.Links); err != nil {
				return err
			}
			if failed {
				return errReported
			}
			return nil
		},
	}
}
