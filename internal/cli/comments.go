package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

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
