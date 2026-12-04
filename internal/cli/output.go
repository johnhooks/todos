package cli

import (
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
	"unicode"
	"unicode/utf8"

	"todos/internal/query"
	"todos/internal/store"
)

// The JSON types are the CLI's own, so a field added to a store struct does
// not change what scripts and Claude sessions read.

type issueOut struct {
	Revision            int64          `json:"revision"`
	ID                  int64          `json:"id"`
	Title               string         `json:"title"`
	Status              string         `json:"status"`
	Priority            string         `json:"priority,omitempty"`
	Notes               string         `json:"notes,omitempty"`
	WaitingOn           []personRefOut `json:"waiting_on,omitempty"`
	OwedTo              []personRefOut `json:"owed_to,omitempty"`
	DueOn               string         `json:"due_on,omitempty"`
	SnoozedUntil        string         `json:"snoozed_until,omitempty"`
	TodaySince          string         `json:"today_since,omitempty"`
	Source              string         `json:"source,omitempty"`
	ParentID            int64          `json:"parent_id,omitzero"`
	ProjectID           int64          `json:"project_id,omitzero"`
	Project             string         `json:"project,omitempty"`
	Labels              []string       `json:"labels,omitempty"`
	BlockedBy           []int64        `json:"blocked_by,omitempty"`
	SubIssueCount       int            `json:"sub_issue_count,omitzero"`
	SubIssueClosedCount int            `json:"sub_issue_closed_count,omitzero"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
	ClosedAt            *time.Time     `json:"closed_at,omitempty"`
	DeletedAt           *time.Time     `json:"deleted_at,omitempty"`
}

type personRefOut struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type issueDetailOut struct {
	issueOut
	Parent       *issueOut     `json:"parent,omitempty"`
	SubIssues    []issueOut    `json:"sub_issues,omitempty"`
	Relations    []relationOut `json:"relations,omitempty"`
	Links        []linkOut     `json:"links,omitempty"`
	Comments     []commentOut  `json:"comments,omitempty"`
	DoingSince   *time.Time    `json:"doing_since,omitempty"`
	DoingSeconds int64         `json:"doing_seconds,omitempty"`
}

type relationOut struct {
	Kind    string `json:"kind"`
	IssueID int64  `json:"issue_id"`
	Title   string `json:"title"`
	Status  string `json:"status"`
}

type linkOut struct {
	ID        int64      `json:"id"`
	Kind      string     `json:"kind"`
	Ref       string     `json:"ref"`
	URL       string     `json:"url"`
	Title     string     `json:"title,omitempty"`
	State     string     `json:"state,omitempty"`
	CheckedAt *time.Time `json:"checked_at,omitempty"`
}

type commentOut struct {
	ID        int64      `json:"id"`
	IssueID   int64      `json:"issue_id"`
	Body      string     `json:"body"`
	CreatedAt time.Time  `json:"created_at"`
	EditedAt  *time.Time `json:"edited_at,omitempty"`
	Via       string     `json:"via,omitempty"`
	// Attached is true for a comment added with a change, which Reason
	// explains when the change gave one.
	Attached bool   `json:"attached,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

func timePtr(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	u := t.UTC()
	return &u
}

func toIssue(is store.Issue) issueOut {
	o := issueOut{
		Revision: is.Revision, ID: is.ID, Title: is.Title, Status: string(is.Status), Notes: is.Notes,
		WaitingOn: toPersonRefs(is.WaitingOn), OwedTo: toPersonRefs(is.OwedTo), DueOn: is.DueOn, SnoozedUntil: is.SnoozedUntil,
		TodaySince: is.TodaySince, Source: is.Source, ParentID: is.ParentID, ProjectID: is.ProjectID, Project: is.ProjectName,
		Labels: is.Labels, BlockedBy: is.BlockedBy, SubIssueCount: is.SubIssueCount, SubIssueClosedCount: is.SubIssueClosedCount,
		CreatedAt: is.CreatedAt.UTC(), UpdatedAt: is.UpdatedAt.UTC(),
		ClosedAt: timePtr(is.ClosedAt), DeletedAt: timePtr(is.DeletedAt),
	}
	if is.Priority != store.PriorityNone {
		o.Priority = string(is.Priority)
	}
	return o
}

func toPersonRefs(refs []store.PersonRef) []personRefOut {
	var out []personRefOut
	for _, r := range refs {
		out = append(out, personRefOut{ID: r.ID, Name: r.Name})
	}
	return out
}

// names joins the names of the people on an issue, for text.
func names(refs []store.PersonRef) string {
	out := make([]string, len(refs))
	for i, r := range refs {
		out[i] = clean(r.Name)
	}
	return strings.Join(out, ", ")
}

func toIssues(issues []store.Issue) []issueOut {
	out := make([]issueOut, len(issues))
	for i, is := range issues {
		out[i] = toIssue(is)
	}
	return out
}

func toDetail(d store.IssueDetail) issueDetailOut {
	o := issueDetailOut{issueOut: toIssue(d.Issue), SubIssues: toIssues(d.SubIssues),
		DoingSince: timePtr(d.DoingSince), DoingSeconds: int64(d.DoingTime / time.Second)}
	if d.Parent != nil {
		p := toIssue(*d.Parent)
		o.Parent = &p
	}
	for _, r := range d.Relations {
		o.Relations = append(o.Relations, relationOut{Kind: string(r.Kind), IssueID: r.IssueID, Title: r.Title, Status: string(r.Status)})
	}
	if len(d.Links) > 0 {
		o.Links = toLinks(d.Links)
	}
	for _, c := range d.Comments {
		o.Comments = append(o.Comments, toComment(c))
	}
	return o
}

func toLinks(ls []store.Link) []linkOut {
	out := make([]linkOut, len(ls))
	for i, l := range ls {
		out[i] = linkOut{ID: l.ID, Kind: string(l.Kind), Ref: l.Ref, URL: l.URL,
			Title: l.Title, State: l.State, CheckedAt: timePtr(l.CheckedAt)}
	}
	return out
}

func toComment(c store.Comment) commentOut {
	o := commentOut{ID: c.ID, IssueID: c.IssueID, Body: c.Body, CreatedAt: c.CreatedAt.UTC(), EditedAt: timePtr(c.EditedAt), Via: c.Via}
	if c.Change != nil {
		o.Attached, o.Reason = true, c.Change.Reason
	}
	return o
}

// asBefore keeps the command line's JSON byte for byte as scripts have read
// it: keys in order, <, >, &, U+2028 and U+2029 escaped, and invalid UTF-8,
// which can reach a view from a flag, written as U+FFFD rather than refused.
var asBefore = jsonv2.JoinOptions(jsonv2.Deterministic(true), jsontext.EscapeForHTML(true),
	jsontext.EscapeForJS(true), jsontext.AllowInvalidUTF8(true))

func (a *app) printJSON(v any) error {
	if err := jsonv2.MarshalWrite(a.stdout, v, asBefore, jsontext.WithIndent("  ")); err != nil {
		return err
	}
	_, err := io.WriteString(a.stdout, "\n")
	return err
}

// localTime is how text output shows a stored time.
func localTime(t time.Time) string {
	return t.Local().Format("2006-01-02 15:04")
}

// hoursMinutes is d in whole minutes, as 1h 30m, 20m or 0m.
func hoursMinutes(d time.Duration) string {
	m := int(d / time.Minute)
	if m < 60 {
		return fmt.Sprintf("%dm", m)
	}
	return fmt.Sprintf("%dh %dm", m/60, m%60)
}

// issueRows writes one row per issue: id, priority, status, title, then the
// details that are set.
func issueRows(w io.Writer, issues []store.Issue, header bool) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if header {
		fmt.Fprintln(tw, "ID\tPRI\tSTATUS\tTITLE\tDETAILS")
	}
	for _, is := range issues {
		pri := "-"
		if is.Priority != store.PriorityNone {
			pri = string(is.Priority)
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\n", is.ID, pri, is.Status, clean(is.Title), strings.Join(issueDetails(is), ", "))
	}
	tw.Flush()
}

func issueDetails(is store.Issue) []string {
	var d []string
	add := func(cond bool, format string, args ...any) {
		if cond {
			d = append(d, fmt.Sprintf(format, args...))
		}
	}
	add(!is.DeletedAt.IsZero(), "deleted")
	add(is.DueOn != "", "due %s", is.DueOn)
	add(len(is.WaitingOn) > 0, "waiting on %s", names(is.WaitingOn))
	add(len(is.OwedTo) > 0, "owed to %s", names(is.OwedTo))
	add(is.SnoozedUntil != "", "snoozed until %s", is.SnoozedUntil)
	add(is.TodaySince != "", "picked %s", is.TodaySince)
	add(is.ProjectName != "", "project %s", clean(is.ProjectName))
	add(len(is.Labels) > 0, "labels %s", strings.Join(cleanAll(is.Labels), " "))
	add(len(is.BlockedBy) > 0, "blocked by %s", joinIDs(is.BlockedBy))
	add(is.SubIssueCount > 0, "%d/%d sub-issues closed", is.SubIssueClosedCount, is.SubIssueCount)
	add(is.ParentID != 0, "sub-issue of %d", is.ParentID)
	return d
}

// pageOut is a list page. The view keeps a view's own JSON names so it can
// be passed back to --view.
type pageOut[O any] struct {
	Items      []O        `json:"items"`
	Total      int        `json:"total"`
	Page       int        `json:"page"`
	PerPage    int        `json:"per_page"`
	TotalPages int        `json:"total_pages"`
	View       query.View `json:"view"`
}

// lister is one kind of record's list: how the store reads it, its JSON form,
// its rows with a header, and its plural for messages. list takes the whole
// Service so that issue and project listers share one type.
type lister[T, O any] struct {
	list func(store.Service, context.Context, query.View) (query.Page[T], error)
	out  func([]T) []O
	rows func(io.Writer, []T, bool)
	noun string
}

var (
	issueLister = lister[store.Issue, issueOut]{list: store.Service.ListIssues,
		out: toIssues, rows: issueRows, noun: "issues"}
	projectLister = lister[store.Project, projectOut]{list: store.Service.ListProjects,
		out: toProjects, rows: projectRows, noun: "projects"}
	personLister = lister[store.Person, personOut]{list: store.Service.ListPeople,
		out: toPeople, rows: personRows, noun: "people"}
)

// printPage prints a list page, or says nothing matched. When the page holds
// only part of the matches, a last line says which part.
func printPage[T, O any](a *app, l lister[T, O], p query.Page[T]) error {
	if a.json {
		return a.printJSON(pageOut[O]{Items: l.out(p.Items), Total: p.Total, Page: p.Page,
			PerPage: p.PerPage, TotalPages: p.TotalPages, View: p.View})
	}
	switch {
	case p.Total == 0:
		fmt.Fprintf(a.stdout, "No %s match.\n", l.noun)
		return nil
	case len(p.Items) == 0:
		fmt.Fprintf(a.stdout, "No %s on this page.\n", l.noun)
	default:
		l.rows(a.stdout, p.Items, true)
	}
	if len(p.Items) < p.Total {
		fmt.Fprintf(a.stdout, "Page %d of %d, %d %s.\n", p.Page, p.TotalPages, p.Total, l.noun)
	}
	return nil
}

// printIssue prints one issue as written by a command that changed it.
func (a *app) printIssue(is store.Issue) error {
	if a.json {
		return a.printJSON(toIssue(is))
	}
	issueRows(a.stdout, []store.Issue{is}, false)
	return nil
}

func (a *app) printDetail(d store.IssueDetail) error {
	if a.json {
		return a.printJSON(toDetail(d))
	}
	w := a.stdout
	is := d.Issue
	fmt.Fprintf(w, "Issue %d: %s\n", is.ID, clean(is.Title))
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	field := func(label, v string) {
		if v != "" {
			fmt.Fprintf(tw, "%s:\t%s\n", label, v)
		}
	}
	status := string(is.Status)
	if len(is.WaitingOn) > 0 {
		status += " on " + names(is.WaitingOn)
	}
	if !is.DeletedAt.IsZero() {
		status += " (deleted " + localTime(is.DeletedAt) + ")"
	}
	field("Status", status)
	if is.Priority != store.PriorityNone {
		field("Priority", string(is.Priority))
	}
	field("Due", is.DueOn)
	field("Owed to", names(is.OwedTo))
	field("Snoozed until", is.SnoozedUntil)
	if is.TodaySince != "" {
		field("Today", "since "+is.TodaySince)
	}
	if !d.DoingSince.IsZero() {
		field("Doing", "since "+localTime(d.DoingSince))
	}
	if d.DoingTime > 0 || !d.DoingSince.IsZero() {
		field("Time doing", hoursMinutes(d.DoingTime))
	}
	if is.ProjectID != 0 {
		field("Project", fmt.Sprintf("%s (%d)", clean(is.ProjectName), is.ProjectID))
	}
	if d.Parent != nil {
		field("Parent", fmt.Sprintf("%d %s", d.Parent.ID, clean(d.Parent.Title)))
	}
	field("Labels", strings.Join(cleanAll(is.Labels), " "))
	field("Source", clean(is.Source))
	field("Created", localTime(is.CreatedAt))
	field("Updated", localTime(is.UpdatedAt))
	if !is.ClosedAt.IsZero() {
		field("Closed", localTime(is.ClosedAt))
	}
	tw.Flush()

	if is.Notes != "" {
		fmt.Fprintf(w, "\nNotes:\n%s\n", indent(cleanText(is.Notes)))
	}
	if len(d.SubIssues) > 0 {
		fmt.Fprintf(w, "\nSub-issues (%d/%d closed):\n", is.SubIssueClosedCount, is.SubIssueCount)
		issueRows(&indentWriter{w: w}, d.SubIssues, false)
	}
	if len(d.Relations) > 0 {
		fmt.Fprintln(w, "\nRelations:")
		tw := tabwriter.NewWriter(&indentWriter{w: w}, 0, 0, 2, ' ', 0)
		for _, r := range d.Relations {
			fmt.Fprintf(tw, "%s\t%d\t%s\t%s\n", strings.ReplaceAll(string(r.Kind), "_", " "), r.IssueID, r.Status, clean(r.Title))
		}
		tw.Flush()
	}
	if len(d.Links) > 0 {
		fmt.Fprintln(w, "\nLinks:")
		linkRows(&indentWriter{w: w}, d.Links)
	}
	if len(d.Comments) > 0 {
		fmt.Fprintln(w, "\nComments:")
		for _, c := range d.Comments {
			head := fmt.Sprintf("comment %d", c.ID)
			if c.Via != "" {
				head += ", " + clean(c.Via)
			}
			if !c.EditedAt.IsZero() {
				head += ", edited"
			}
			fmt.Fprintf(w, "  %s (%s)\n", localTime(c.CreatedAt), head)
			if c.Change != nil {
				reason := "with a change"
				if c.Change.Reason != "" {
					reason = "with the change: " + clean(c.Change.Reason)
				}
				fmt.Fprintf(w, "    %s\n", reason)
			}
			fmt.Fprintf(w, "%s\n", indent(indent(cleanText(c.Body))))
		}
	}
	return nil
}

func linkRows(w io.Writer, ls []store.Link) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, l := range ls {
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\n", l.ID, l.Kind, clean(l.Ref), clean(l.State), clean(l.URL))
	}
	tw.Flush()
}

// printLinks prints an issue's links as link and unlink leave them.
func (a *app) printLinks(ls []store.Link) error {
	if a.json {
		return a.printJSON(toLinks(ls))
	}
	if len(ls) == 0 {
		fmt.Fprintln(a.stdout, "No links.")
		return nil
	}
	linkRows(a.stdout, ls)
	return nil
}

// clean makes a stored value safe to print as text: a control character,
// line or paragraph separator, bidirectional control or invalid byte is
// written as a visible escape, so a value stored before the store's text
// rules cannot move the cursor, retitle the terminal, reorder the line or
// start a column. The printers' own tabs and line breaks are never passed
// through it.
func clean(s string) string { return escape(s, false) }

// cleanText is clean for notes and comments, which keep their line breaks
// and tabs.
func cleanText(s string) string { return escape(s, true) }

func escape(s string, multi bool) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			fmt.Fprintf(&b, `\x%02x`, s[i])
		case multi && (r == '\n' || r == '\t'):
			b.WriteRune(r)
		case unicode.Is(unicode.Cc, r) && r < 0x100:
			fmt.Fprintf(&b, `\x%02x`, r)
		case r == '\u2028' || r == '\u2029' || (r >= '\u202a' && r <= '\u202e') || (r >= '\u2066' && r <= '\u2069'):
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	return b.String()
}

func cleanAll(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = clean(s)
	}
	return out
}

// joinIDs separates ids with spaces, as labels are, since details are
// already separated by commas.
func joinIDs(ids []int64) string {
	s := make([]string, len(ids))
	for i, id := range ids {
		s[i] = strconv.FormatInt(id, 10)
	}
	return strings.Join(s, " ")
}

func indent(s string) string {
	return "  " + strings.ReplaceAll(s, "\n", "\n  ")
}

// indentWriter prefixes each line with two spaces, for sections under a heading.
type indentWriter struct {
	w       io.Writer
	midLine bool
}

func (iw *indentWriter) Write(p []byte) (int, error) {
	for _, line := range strings.SplitAfter(string(p), "\n") {
		if line == "" {
			continue
		}
		if !iw.midLine {
			if _, err := io.WriteString(iw.w, "  "); err != nil {
				return 0, err
			}
		}
		if _, err := io.WriteString(iw.w, line); err != nil {
			return 0, err
		}
		iw.midLine = !strings.HasSuffix(line, "\n")
	}
	return len(p), nil
}
