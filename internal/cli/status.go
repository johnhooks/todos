package cli

import (
	"context"
	"io"
	"strconv"
	"time"

	"github.com/spf13/cobra"

	"todos/internal/query"
	"todos/internal/store"
)

// statusCmd builds start, done, drop and reopen: each id is its own write, so
// one failure does not stop the rest.
func (a *app) statusCmd(name, short string, status store.Status) *cobra.Command {
	var comment string
	cmd := &cobra.Command{
		Use:   name + " <id>...",
		Short: short,
		Args:  args(cobra.MinimumNArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			ids, err := parseIDs("an issue", argv)
			if err != nil {
				return err
			}
			c, err := a.commentFlag(cmd, comment)
			if err != nil {
				return err
			}
			return a.eachIssue(cmd.Context(), ids, func(s store.Issues, id int64) (store.Issue, error) {
				st := status
				return s.UpdateIssue(cmd.Context(), id, store.IssuePatch{Status: &st, Comment: c})
			})
		},
	}
	addCommentFlag(cmd, &comment)
	return cmd
}

// addCommentFlag and commentFlag give a change its comment, read once so
// standard input serves every issue named.
func addCommentFlag(cmd *cobra.Command, v *string) {
	cmd.Flags().StringVar(v, "comment", "", "a comment added with the change; - reads it from standard input")
}

func (a *app) commentFlag(cmd *cobra.Command, v string) (*string, error) {
	if !cmd.Flags().Changed("comment") {
		return nil, nil
	}
	text, err := a.text(v)
	if err != nil {
		return nil, err
	}
	return &text, nil
}

func (a *app) waitCmd() *cobra.Command {
	var on []string
	var comment string
	cmd := &cobra.Command{
		Use:   "wait <id> --on <person>",
		Short: "Mark an issue as waiting on someone",
		Args:  args(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			id, err := parseID("an issue", argv[0])
			if err != nil {
				return err
			}
			// Checked here rather than with MarkFlagRequired, whose error is
			// untyped and would not exit as a usage error.
			if !cmd.Flags().Changed("on") {
				return usagef("--on is required: who the issue waits on")
			}
			ctx := cmd.Context()
			s, err := a.open(ctx)
			if err != nil {
				return err
			}
			people, err := personIDs(ctx, s, "on", on)
			if err != nil {
				return err
			}
			c, err := a.commentFlag(cmd, comment)
			if err != nil {
				return err
			}
			st := store.StatusWaiting
			is, err := s.UpdateIssue(ctx, id, store.IssuePatch{Status: &st, WaitingOn: &people, Comment: c})
			if err != nil {
				return err
			}
			return a.printIssue(is)
		},
	}
	cmd.Flags().StringArrayVar(&on, "on", nil, "a person it waits on, by id or name (repeatable)")
	addCommentFlag(cmd, &comment)
	return cmd
}

// todayCmd lists every pick at once: a Today long enough to page is a plan
// gone wrong. Picking is a field of the issue, set by add and edit. Every
// issue it lists is picked, so a pick's day shows only once it has carried
// over, which is what is piling up; the JSON keeps it on every pick.
func (a *app) todayCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "today",
		Short: "List the issues picked for today",
		Args:  args(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			v := query.View{Filters: []query.Filter{query.Is("today", true)}, PerPage: query.EveryMatch}
			day := a.now().Format(time.DateOnly)
			picks := issueLister
			picks.rows = func(w io.Writer, issues []store.Issue, header bool) {
				shown := make([]store.Issue, len(issues))
				for i, is := range issues {
					if is.TodaySince >= day {
						is.TodaySince = ""
					}
					shown[i] = is
				}
				issueRows(w, shown, header)
			}
			return listPage(cmd.Context(), a, picks, v, nil)
		},
	}
}

// eachIssue runs change for each id and prints every changed issue, as an
// array with --json. Failures are reported after, and make it exit 1.
func (a *app) eachIssue(ctx context.Context, ids []int64, change func(s store.Issues, id int64) (store.Issue, error)) error {
	s, err := a.open(ctx)
	if err != nil {
		return err
	}
	changed := []store.Issue{}
	failed := false
	for _, id := range ids {
		is, err := change(s, id)
		if err != nil {
			a.fail(strconv.FormatInt(id, 10), err)
			failed = true
			continue
		}
		changed = append(changed, is)
	}
	if a.json {
		if err := a.printJSON(toIssues(changed)); err != nil {
			return err
		}
	} else if len(changed) > 0 {
		issueRows(a.stdout, changed, false)
	}
	if failed {
		return errReported
	}
	return nil
}
