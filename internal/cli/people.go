package cli

import (
	"context"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"todos/internal/query"
	"todos/internal/store"
)

type personOut struct {
	ID           int64      `json:"id"`
	Name         string     `json:"name"`
	Email        []string   `json:"email,omitempty"`
	GitHub       []string   `json:"github,omitempty"`
	LinearID     []string   `json:"linear_id,omitempty"`
	SlackID      []string   `json:"slack_id,omitempty"`
	Notes        string     `json:"notes,omitempty"`
	PrivateNotes string     `json:"private_notes,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
}

// personDetailOut is a person with the open and waiting issues that wait on
// them or are owed to them.
type personDetailOut struct {
	personOut
	Issues []issueOut `json:"issues"`
}

func toPerson(p store.Person) personOut {
	return personOut{
		ID: p.ID, Name: p.Name, Email: p.Emails, GitHub: p.GitHubLogins, LinearID: p.LinearIDs, SlackID: p.SlackIDs,
		Notes: p.Notes, PrivateNotes: p.PrivateNotes, CreatedAt: p.CreatedAt.UTC(), UpdatedAt: p.UpdatedAt.UTC(), DeletedAt: timePtr(p.DeletedAt),
	}
}

func toPeople(ps []store.Person) []personOut {
	out := make([]personOut, len(ps))
	for i, p := range ps {
		out[i] = toPerson(p)
	}
	return out
}

func (a *app) personCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "person",
		Short: "Manage people; a person is named by id or by name",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return unknownCommand(cmd, args[0])
			}
			return cmd.Help()
		},
	}
	cmd.AddCommand(
		a.personAddCmd(), a.personListCmd(), a.personShowCmd(), a.personEditCmd(),
		a.personDeleteCmd("rm", "Delete a person; they keep their name and ids until a purge", store.People.DeletePerson),
		a.personDeleteCmd("restore", "Restore a deleted person", store.People.RestorePerson),
		a.personPurgeCmd(),
	)
	return cmd
}

func (a *app) personAddCmd() *cobra.Command {
	var in store.NewPerson
	cmd := &cobra.Command{
		Use:   "add <name>",
		Short: "Add a person",
		Args:  args(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			var err error
			in.Name = argv[0]
			if in.Notes == "-" && in.PrivateNotes == "-" {
				return usagef(bothFromStdin)
			}
			if in.Notes, err = a.text(in.Notes); err != nil {
				return err
			}
			if in.PrivateNotes, err = a.text(in.PrivateNotes); err != nil {
				return err
			}
			s, err := a.open(cmd.Context())
			if err != nil {
				return err
			}
			p, err := s.CreatePerson(cmd.Context(), in)
			if err != nil {
				return err
			}
			return a.printPerson(p)
		},
	}
	f := cmd.Flags()
	f.StringArrayVar(&in.Emails, "email", nil, "email address (repeatable)")
	f.StringArrayVar(&in.GitHubLogins, "github", nil, "GitHub login (repeatable)")
	f.StringArrayVar(&in.LinearIDs, "linear-id", nil, "Linear user id, a UUID (repeatable)")
	f.StringArrayVar(&in.SlackIDs, "slack-id", nil, "Slack member id, such as U0123ABCD (repeatable)")
	f.StringVar(&in.Notes, "notes", "", "notes on them, which agents may read; - reads them from standard input")
	f.StringVar(&in.PrivateNotes, "private-notes", "", "notes for you alone, never given to an agent; - reads them from standard input")
	return cmd
}

// Standard input can be read once.
const bothFromStdin = "--notes and --private-notes cannot both read standard input"

// personFilterFlags are the person list flags that add filters; --view
// stands in for all of them.
var personFilterFlags = []string{"deleted", "text", "email", "github", "linear-id", "slack-id"}

func (a *app) personListCmd() *cobra.Command {
	var deleted bool
	var text, email, github, linearID, slackID string
	var vf viewFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List people by name",
		Args:  args(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			v, given, err := vf.parse(a, cmd, personFilterFlags)
			if err != nil {
				return err
			}
			if given {
				return listPage[store.Person, personOut](cmd.Context(), a, personLister, v, nil)
			}
			var b viewBuilder
			if deleted {
				b.add("deleted", query.Is("deleted", true))
			}
			changed := cmd.Flags().Changed
			for _, id := range []struct{ flag, field, value string }{
				{"email", "email", email}, {"github", "github", github},
				{"linear-id", "linear_id", linearID}, {"slack-id", "slack_id", slackID},
			} {
				if changed(id.flag) {
					b.add(id.flag, query.Is(id.field, id.value))
				}
			}
			b.view.Search = text
			if err := vf.apply(cmd, &b.view, "name"); err != nil {
				return err
			}
			return listPage(cmd.Context(), a, personLister, b.view, &b)
		},
	}
	f := cmd.Flags()
	f.BoolVar(&deleted, "deleted", false, "only deleted people")
	f.StringVar(&text, "text", "", "text in the name, email or notes")
	f.StringVar(&email, "email", "", "only the person with this email")
	f.StringVar(&github, "github", "", "only the person with this GitHub login")
	f.StringVar(&linearID, "linear-id", "", "only the person with this Linear id")
	f.StringVar(&slackID, "slack-id", "", "only the person with this Slack id")
	vf.register(cmd, "name, created_at, updated_at or id", "people")
	return cmd
}

func (a *app) personShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <person>",
		Short: "Show a person with their ids, notes and the issues that wait on them or are owed to them",
		Args:  args(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			ctx := cmd.Context()
			s, err := a.open(ctx)
			if err != nil {
				return err
			}
			id, err := personID(ctx, s, argv[0])
			if err != nil {
				return err
			}
			p, err := s.GetPerson(ctx, id)
			if err != nil {
				return err
			}
			// Snoozed issues are still owed, so they are listed too.
			page, err := s.ListIssues(ctx, query.View{Filters: []query.Filter{
				query.Is("person", id), query.IsAny("snoozed", []bool{true, false}),
			}, PerPage: query.EveryMatch})
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(personDetailOut{toPerson(p), toIssues(page.Items)})
			}
			printPersonDetail(a.stdout, p, page.Items)
			return nil
		},
	}
}

func (a *app) personEditCmd() *cobra.Command {
	var name, notes, privateNotes string
	var email, github, linearID, slackID []string
	cmd := &cobra.Command{
		Use:   "edit <person>",
		Short: "Change a person's fields; an empty value clears an id or the notes",
		Args:  args(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			if !anyChanged(cmd, "name", "email", "github", "linear-id", "slack-id", "notes", "private-notes") {
				return usagef("edit needs at least one field to change")
			}
			if notes == "-" && privateNotes == "-" {
				return usagef(bothFromStdin)
			}
			ctx := cmd.Context()
			s, err := a.open(ctx)
			if err != nil {
				return err
			}
			id, err := personID(ctx, s, argv[0])
			if err != nil {
				return err
			}
			changed := cmd.Flags().Changed
			var p store.PersonPatch
			if changed("name") {
				p.Name = &name
			}
			for _, f := range []struct {
				flag   string
				values []string
				to     **[]string
			}{
				{"email", email, &p.Emails}, {"github", github, &p.GitHubLogins},
				{"linear-id", linearID, &p.LinearIDs}, {"slack-id", slackID, &p.SlackIDs},
			} {
				if changed(f.flag) {
					list, err := listFlag(f.flag, f.values)
					if err != nil {
						return err
					}
					*f.to = &list
				}
			}
			if changed("notes") {
				if notes, err = a.text(notes); err != nil {
					return err
				}
				p.Notes = &notes
			}
			if changed("private-notes") {
				if privateNotes, err = a.text(privateNotes); err != nil {
					return err
				}
				p.PrivateNotes = &privateNotes
			}
			updated, err := s.UpdatePerson(ctx, id, p)
			if err != nil {
				return err
			}
			return a.printPerson(updated)
		},
	}
	f := cmd.Flags()
	f.StringVar(&name, "name", "", "name")
	f.StringArrayVar(&email, "email", nil, "email address (repeatable); replaces their emails, empty clears them")
	f.StringArrayVar(&github, "github", nil, "GitHub login (repeatable); replaces their logins, empty clears them")
	f.StringArrayVar(&linearID, "linear-id", nil, "Linear user id, a UUID (repeatable); replaces their ids, empty clears them")
	f.StringArrayVar(&slackID, "slack-id", nil, "Slack member id, such as U0123ABCD (repeatable); replaces their ids, empty clears them")
	f.StringVar(&notes, "notes", "", "notes on them, which agents may read; - reads them from standard input")
	f.StringVar(&privateNotes, "private-notes", "", "notes for you alone, never given to an agent; - reads them from standard input")
	return cmd
}

// personDeleteCmd builds person rm and restore.
func (a *app) personDeleteCmd(name, short string, change func(s store.People, ctx context.Context, id int64) error) *cobra.Command {
	return &cobra.Command{
		Use:   name + " <person>",
		Short: short,
		Args:  args(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, argv []string) error {
			ctx := cmd.Context()
			s, err := a.open(ctx)
			if err != nil {
				return err
			}
			id, err := personID(ctx, s, argv[0])
			if err != nil {
				return err
			}
			if err := change(s, ctx, id); err != nil {
				return err
			}
			p, err := s.GetPerson(ctx, id)
			if err != nil {
				return err
			}
			return a.printPerson(p)
		},
	}
}

func (a *app) personPurgeCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "purge <person> --yes",
		Short: "Remove a deleted person and their history for good",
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
			id, err := personID(ctx, s, argv[0])
			if err != nil {
				return err
			}
			p, err := s.GetPerson(ctx, id)
			if err != nil {
				return err
			}
			if err := s.PurgePerson(ctx, id); err != nil {
				return err
			}
			if a.json {
				return a.printJSON(toPerson(p))
			}
			fmt.Fprintf(a.stdout, "Purged person %d, %s.\n", p.ID, clean(p.Name))
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "confirm that the person is removed for good")
	return cmd
}

func (a *app) printPerson(p store.Person) error {
	if a.json {
		return a.printJSON(toPerson(p))
	}
	personRows(a.stdout, []store.Person{p}, false)
	return nil
}

func personRows(w io.Writer, people []store.Person, header bool) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if header {
		fmt.Fprintln(tw, "ID\tNAME\tEMAIL\tGITHUB\tSLACK")
	}
	or := func(vs []string) string {
		if len(vs) == 0 {
			return "-"
		}
		return clean(strings.Join(vs, ", "))
	}
	for _, p := range people {
		name := clean(p.Name)
		if !p.DeletedAt.IsZero() {
			name += " (deleted)"
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\n", p.ID, name, or(p.Emails), or(p.GitHubLogins), or(p.SlackIDs))
	}
	tw.Flush()
}

func printPersonDetail(w io.Writer, p store.Person, issues []store.Issue) {
	fmt.Fprintf(w, "Person %d: %s\n", p.ID, clean(p.Name))
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	field := func(label, v string) {
		if v != "" {
			fmt.Fprintf(tw, "%s:\t%s\n", label, clean(v))
		}
	}
	if !p.DeletedAt.IsZero() {
		field("Status", "deleted "+localTime(p.DeletedAt))
	}
	field("Email", strings.Join(p.Emails, ", "))
	field("GitHub", strings.Join(p.GitHubLogins, ", "))
	field("Linear", strings.Join(p.LinearIDs, ", "))
	field("Slack", strings.Join(p.SlackIDs, ", "))
	field("Created", localTime(p.CreatedAt))
	field("Updated", localTime(p.UpdatedAt))
	tw.Flush()
	if p.Notes != "" {
		fmt.Fprintf(w, "\nNotes:\n%s\n", indent(cleanText(p.Notes)))
	}
	if p.PrivateNotes != "" {
		fmt.Fprintf(w, "\nPrivate notes:\n%s\n", indent(cleanText(p.PrivateNotes)))
	}
	if len(issues) > 0 {
		fmt.Fprintln(w, "\nOpen and waiting issues:")
		issueRows(&indentWriter{w: w}, issues, false)
	}
}
