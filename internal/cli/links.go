package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"todos/internal/errs"
	"todos/internal/store"
)

// linkCmd builds link and unlink. Like labelCmd, each link is its own write,
// but it prints the links rather than the issue row, which shows none.
func (a *app) linkCmd(use, short string, change func(s store.Links, ctx context.Context, id int64, input string) (store.Link, error)) *cobra.Command {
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
					a.fail(in, err)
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
