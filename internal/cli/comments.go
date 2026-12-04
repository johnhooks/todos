package cli

import (
	"context"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"todos/internal/store"
)

// commentCmd adds a comment; its subcommands change one by the comment's id.
// An issue id is a number, so it never matches a subcommand's name.
func (a *app) commentCmd() *cobra.Command {
	cmd := &cobra.Command{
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
	cmd.AddCommand(
		a.commentEditCmd(),
		a.commentEachCmd("rm", "Delete comments", "deleted", store.Comments.DeleteComment),
		a.commentEachCmd("restore", "Restore deleted comments", "restored", store.Comments.RestoreComment),
		a.commentPurgeCmd(),
	)
	return cmd
}

func (a *app) commentEditCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "edit <comment-id> <text>",
		Short: "Replace a comment's text; - reads it from standard input",
		Args:  args(cobra.ExactArgs(2)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			id, err := parseID("a comment", argv[0])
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
			c, err := s.EditComment(cmd.Context(), id, store.CommentPatch{Body: body})
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(toComment(c))
			}
			fmt.Fprintf(a.stdout, "Comment %d on issue %d:\n%s\n", c.ID, c.IssueID, indent(cleanText(c.Body)))
			return nil
		},
	}
}

// commentEachCmd builds rm and restore: each id is its own write, so one
// failure does not stop the rest.
func (a *app) commentEachCmd(name, short, done string, change func(s store.Comments, ctx context.Context, id int64) (store.Comment, error)) *cobra.Command {
	return &cobra.Command{
		Use:   name + " <comment-id>...",
		Short: short,
		Args:  args(cobra.MinimumNArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			ids, err := parseIDs("a comment", argv)
			if err != nil {
				return err
			}
			s, err := a.open(cmd.Context())
			if err != nil {
				return err
			}
			changed := []commentOut{}
			failed := false
			for _, id := range ids {
				c, err := change(s, cmd.Context(), id)
				if err != nil {
					a.fail(strconv.FormatInt(id, 10), err)
					failed = true
					continue
				}
				changed = append(changed, toComment(c))
				if !a.json {
					fmt.Fprintf(a.stdout, "Comment %d on issue %d %s.\n", c.ID, c.IssueID, done)
				}
			}
			if a.json {
				if err := a.printJSON(changed); err != nil {
					return err
				}
			}
			if failed {
				return errReported
			}
			return nil
		},
	}
}

func (a *app) commentPurgeCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "purge <comment-id>... --yes",
		Short: "Remove deleted comments and their history for good",
		Args:  args(cobra.MinimumNArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			ids, err := parseIDs("a comment", argv)
			if err != nil {
				return err
			}
			if !yes {
				return usagef("purge cannot be undone; run it again with --yes")
			}
			s, err := a.open(cmd.Context())
			if err != nil {
				return err
			}
			purged := []int64{}
			failed := false
			for _, id := range ids {
				if err := s.PurgeComment(cmd.Context(), id); err != nil {
					a.fail(strconv.FormatInt(id, 10), err)
					failed = true
					continue
				}
				purged = append(purged, id)
				if !a.json {
					fmt.Fprintf(a.stdout, "Purged comment %d.\n", id)
				}
			}
			if a.json {
				if err := a.printJSON(purged); err != nil {
					return err
				}
			}
			if failed {
				return errReported
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "confirm that the comments are removed for good")
	return cmd
}
