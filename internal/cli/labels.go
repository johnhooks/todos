package cli

import (
	"context"
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"todos/internal/store"
)

type labelOut struct {
	Name       string `json:"name"`
	OpenIssues int    `json:"open_issues"`
}

// labelCmd builds label and unlabel: each name is its own write, so one bad
// name does not stop the rest, and the issue is printed as it ends up.
func (a *app) labelCmd(name, short string, change func(s store.Labels, ctx context.Context, id int64, label string) error) *cobra.Command {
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
					a.fail(l, err)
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
		Short: "List labels with their number of open, doing and waiting issues",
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
