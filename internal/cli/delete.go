package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"todos/internal/store"
)

// deleteCmd builds rm and restore, which print each issue after the change.
func (a *app) deleteCmd(name, short string, change func(s store.Service, ctx context.Context, id int64) error) *cobra.Command {
	return &cobra.Command{
		Use:   name + " <id>...",
		Short: short,
		Args:  args(cobra.MinimumNArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			ids, err := parseIDs("an issue", argv)
			if err != nil {
				return err
			}
			return a.eachIssue(cmd.Context(), ids, func(s store.Service, id int64) (store.Issue, error) {
				if err := change(s, cmd.Context(), id); err != nil {
					return store.Issue{}, err
				}
				d, err := s.GetIssue(cmd.Context(), id)
				return d.Issue, err
			})
		},
	}
}

func (a *app) purgeCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "purge <id> --yes",
		Short: "Remove a deleted issue, its sub-issues and their history for good",
		Args:  args(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			id, err := parseID("an issue", argv[0])
			if err != nil {
				return err
			}
			if !yes {
				return usagef("purge cannot be undone; run it again with --yes")
			}
			ctx := cmd.Context()
			s, err := a.open(ctx)
			if err != nil {
				return err
			}
			// Read first: afterwards there is nothing left to print.
			d, err := s.GetIssue(ctx, id)
			if err != nil {
				return err
			}
			if err := s.PurgeIssue(ctx, id); err != nil {
				return err
			}
			if a.json {
				return a.printJSON(toIssue(d.Issue))
			}
			fmt.Fprintf(a.stdout, "Purged issue %d, %s.\n", id, clean(d.Title))
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "confirm that the issue is removed for good")
	return cmd
}
