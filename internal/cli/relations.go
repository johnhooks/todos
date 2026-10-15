package cli

import (
	"context"

	"github.com/spf13/cobra"

	"todos/internal/store"
)

// relationFlags are relate's kind flags, each naming the other issue.
var relationFlags = []struct {
	flag  string
	kind  store.RelationKind
	usage string
}{
	{"blocks", store.RelationBlocks, "the issue blocks this one"},
	{"blocked-by", store.RelationBlockedBy, "the issue is blocked by this one"},
	{"related", store.RelationRelated, "the issue is related to this one"},
	{"duplicate-of", store.RelationDuplicateOf, "the issue duplicates this one, and is dropped if open"},
}

func (a *app) relateCmd() *cobra.Command {
	others := make([]int64, len(relationFlags))
	cmd := &cobra.Command{
		Use:   "relate <id> --blocks|--blocked-by|--related|--duplicate-of <id>",
		Short: "Relate two issues",
		Args: func(cmd *cobra.Command, argv []string) error {
			n := 0
			for _, f := range relationFlags {
				if cmd.Flags().Changed(f.flag) {
					n++
				}
			}
			if n != 1 {
				return usagef("relate needs exactly one of --blocks, --blocked-by, --related or --duplicate-of")
			}
			return args(cobra.ExactArgs(1))(cmd, argv)
		},
		RunE: func(cmd *cobra.Command, argv []string) error {
			id, err := parseID("an issue", argv[0])
			if err != nil {
				return err
			}
			for i, f := range relationFlags {
				if cmd.Flags().Changed(f.flag) {
					return a.changeRelation(cmd.Context(), id, others[i], func(s *store.Store) error {
						return s.AddRelation(cmd.Context(), id, f.kind, others[i])
					})
				}
			}
			return nil
		},
	}
	for i, f := range relationFlags {
		cmd.Flags().Int64Var(&others[i], f.flag, 0, f.usage)
	}
	return cmd
}

func (a *app) unrelateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "unrelate <id> <id>",
		Short: "Remove the relation between two issues",
		Args:  args(cobra.ExactArgs(2)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			ids, err := parseIDs("an issue", argv)
			if err != nil {
				return err
			}
			return a.changeRelation(cmd.Context(), ids[0], ids[1], func(s *store.Store) error {
				return s.RemoveRelation(cmd.Context(), ids[0], ids[1])
			})
		},
	}
}

// changeRelation runs change and prints both issues as they end up.
func (a *app) changeRelation(ctx context.Context, id, other int64, change func(s *store.Store) error) error {
	s, err := a.open(ctx)
	if err != nil {
		return err
	}
	if err := change(s); err != nil {
		return err
	}
	var issues []store.Issue
	for _, i := range []int64{id, other} {
		d, err := s.GetIssue(ctx, i)
		if err != nil {
			return err
		}
		issues = append(issues, d.Issue)
	}
	if a.json {
		return a.printJSON(toIssues(issues))
	}
	issueRows(a.stdout, issues, false)
	return nil
}
