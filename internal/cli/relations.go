package cli

import (
	"context"

	"github.com/spf13/cobra"

	"todos/internal/store"
)

// relationFlags are relate's kind flags, each naming the other issue. The
// relation runs from the issue given first.
var relationFlags = []struct {
	flag  string
	kind  store.RelationKind
	usage string
}{
	{"blocks", store.RelationBlocks, "this issue blocks `<id>`"},
	{"blocked-by", store.RelationBlockedBy, "this issue is blocked by `<id>`"},
	{"related", store.RelationRelated, "this issue is related to `<id>`"},
	{"duplicate-of", store.RelationDuplicateOf, "this issue duplicates `<id>`, and is dropped unless it is closed"},
}

// kindFlag is a kind flag's value, kept as given so it is checked as every
// id is, and counted so a second use is refused rather than replacing the first.
type kindFlag struct {
	value string
	set   int
}

func (f *kindFlag) String() string     { return f.value }
func (f *kindFlag) Type() string       { return "id" }
func (f *kindFlag) Set(v string) error { f.value, f.set = v, f.set+1; return nil }

func (a *app) relateCmd() *cobra.Command {
	kinds := make([]kindFlag, len(relationFlags))
	cmd := &cobra.Command{
		Use:   "relate <id> --blocks|--blocked-by|--related|--duplicate-of <id>",
		Short: "Relate two issues",
		Args: func(cmd *cobra.Command, argv []string) error {
			n := 0
			for i, f := range relationFlags {
				if kinds[i].set > 1 {
					return usagef("--%s is given more than once", f.flag)
				}
				n += kinds[i].set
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
				if kinds[i].set == 0 {
					continue
				}
				other, err := parseID("an issue", kinds[i].value)
				if err != nil {
					return err
				}
				return a.changeRelation(cmd.Context(), id, other, func(s store.Relations) error {
					return s.AddRelation(cmd.Context(), id, f.kind, other)
				})
			}
			return nil
		},
	}
	for i, f := range relationFlags {
		cmd.Flags().Var(&kinds[i], f.flag, f.usage)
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
			return a.changeRelation(cmd.Context(), ids[0], ids[1], func(s store.Relations) error {
				return s.RemoveRelation(cmd.Context(), ids[0], ids[1])
			})
		},
	}
}

// changeRelation runs change and prints both issues as they end up.
func (a *app) changeRelation(ctx context.Context, id, other int64, change func(s store.Relations) error) error {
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
