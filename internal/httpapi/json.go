// Package httpapi is the JSON HTTP API over store.Service: the server that
// todos serve runs, and the client the command line uses against it.
package httpapi

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"time"

	"todos/internal/links"
	"todos/internal/query"
	"todos/internal/store"
)

// The API's JSON carries every field of a record, unlike the command line's
// --json output, so the client rebuilds each record whole. Absent ids and
// times are null; empty text is "". Each type converts both ways.

type issueJSON struct {
	Revision            int64           `json:"revision"`
	ID                  int64           `json:"id"`
	ParentID            *int64          `json:"parent_id"`
	ProjectID           *int64          `json:"project_id"`
	Project             string          `json:"project"`
	Title               string          `json:"title"`
	Notes               string          `json:"notes"`
	Status              string          `json:"status"`
	Priority            string          `json:"priority"`
	WaitingOn           []personRefJSON `json:"waiting_on"`
	OwedTo              []personRefJSON `json:"owed_to"`
	DueOn               string          `json:"due_on"`
	SnoozedUntil        string          `json:"snoozed_until"`
	TodaySince          string          `json:"today_since"`
	Source              string          `json:"source"`
	Labels              []string        `json:"labels"`
	BlockedBy           []int64         `json:"blocked_by"`
	SubIssueCount       int             `json:"sub_issue_count"`
	SubIssueClosedCount int             `json:"sub_issue_closed_count"`
	CommentCount        int             `json:"comment_count"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
	ClosedAt            *time.Time      `json:"closed_at"`
	DeletedAt           *time.Time      `json:"deleted_at"`
}

type personRefJSON struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type issueDetailJSON struct {
	issueJSON
	Parent       *issueJSON     `json:"parent"`
	SubIssues    []issueJSON    `json:"sub_issues"`
	Links        []linkJSON     `json:"links"`
	Comments     []commentJSON  `json:"comments"`
	Relations    []relationJSON `json:"relations"`
	DoingSince   *time.Time     `json:"doing_since"`
	DoingSeconds int64          `json:"doing_seconds"`
}

type linkJSON struct {
	ID        int64      `json:"id"`
	IssueID   int64      `json:"issue_id"`
	Kind      string     `json:"kind"`
	Ref       string     `json:"ref"`
	URL       string     `json:"url"`
	Title     string     `json:"title"`
	State     string     `json:"state"`
	Detail    string     `json:"detail"`
	CheckedAt *time.Time `json:"checked_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type commentJSON struct {
	ID        int64              `json:"id"`
	IssueID   int64              `json:"issue_id"`
	Body      string             `json:"body"`
	CreatedAt time.Time          `json:"created_at"`
	EditedAt  *time.Time         `json:"edited_at"`
	Via       string             `json:"via"`
	Change    *commentChangeJSON `json:"change"`
}

type commentChangeJSON struct {
	Reason string               `json:"reason"`
	Fields map[string]fieldPair `json:"fields"`
}

type relationJSON struct {
	Kind    string `json:"kind"`
	IssueID int64  `json:"issue_id"`
	Title   string `json:"title"`
	Status  string `json:"status"`
}

type projectJSON struct {
	ID           int64      `json:"id"`
	Name         string     `json:"name"`
	Description  string     `json:"description"`
	Status       string     `json:"status"`
	TargetOn     string     `json:"target_on"`
	Color        string     `json:"color"`
	OpenIssues   int        `json:"open_issues"`
	ClosedIssues int        `json:"closed_issues"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	ClosedAt     *time.Time `json:"closed_at"`
	DeletedAt    *time.Time `json:"deleted_at"`
}

type personJSON struct {
	Revision     int64      `json:"revision"`
	ID           int64      `json:"id"`
	Name         string     `json:"name"`
	Email        []string   `json:"email"`
	GitHub       []string   `json:"github"`
	LinearID     []string   `json:"linear_id"`
	SlackID      []string   `json:"slack_id"`
	Notes        string     `json:"notes"`
	PrivateNotes string     `json:"private_notes"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at"`
}

type labelJSON struct {
	Name       string `json:"name"`
	OpenIssues int    `json:"open_issues"`
}

type changesetJSON struct {
	ID      int64        `json:"id"`
	At      time.Time    `json:"at"`
	Op      string       `json:"op"`
	Via     string       `json:"via"`
	Reason  string       `json:"reason"`
	Changes []changeJSON `json:"changes"`
}

type changeJSON struct {
	ID        int64                `json:"id"`
	Kind      string               `json:"kind"`
	IssueID   *int64               `json:"issue_id"`
	ProjectID *int64               `json:"project_id"`
	PersonID  *int64               `json:"person_id"`
	CommentID *int64               `json:"comment_id"`
	RelatedID *int64               `json:"related_id"`
	Fields    map[string]fieldPair `json:"fields"`
}

type pageJSON[T any] struct {
	Items      []T        `json:"items"`
	Total      int        `json:"total"`
	Page       int        `json:"page"`
	PerPage    int        `json:"per_page"`
	TotalPages int        `json:"total_pages"`
	View       query.View `json:"view"`
}

func nullID(v int64) *int64 {
	if v == 0 {
		return nil
	}
	return &v
}

func fromID(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

func when(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	u := t.UTC()
	return &u
}

func fromWhen(p *time.Time) time.Time {
	if p == nil {
		return time.Time{}
	}
	return p.UTC()
}

// list keeps an empty list an empty JSON array, and nonEmpty turns it back
// into nil, as the store returns no labels or links as nil.
func list[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func nonEmpty[T any](s []T) []T {
	if len(s) == 0 {
		return nil
	}
	return s
}

func each[T, U any](s []T, f func(T) U) []U {
	out := make([]U, len(s))
	for i, v := range s {
		out[i] = f(v)
	}
	return out
}

func toIssue(is store.Issue) issueJSON {
	return issueJSON{
		Revision: is.Revision, ID: is.ID, ParentID: nullID(is.ParentID), ProjectID: nullID(is.ProjectID), Project: is.ProjectName,
		Title: is.Title, Notes: is.Notes, Status: string(is.Status), Priority: string(is.Priority),
		WaitingOn: each(is.WaitingOn, toPersonRef), OwedTo: each(is.OwedTo, toPersonRef), DueOn: is.DueOn, SnoozedUntil: is.SnoozedUntil,
		TodaySince: is.TodaySince,
		Source:     is.Source, Labels: list(is.Labels), BlockedBy: list(is.BlockedBy),
		SubIssueCount: is.SubIssueCount, SubIssueClosedCount: is.SubIssueClosedCount, CommentCount: is.CommentCount,
		CreatedAt: is.CreatedAt.UTC(), UpdatedAt: is.UpdatedAt.UTC(),
		ClosedAt: when(is.ClosedAt), DeletedAt: when(is.DeletedAt),
	}
}

func (j issueJSON) store() store.Issue {
	return store.Issue{
		Revision: j.Revision, ID: j.ID, ParentID: fromID(j.ParentID), ProjectID: fromID(j.ProjectID), ProjectName: j.Project,
		Title: j.Title, Notes: j.Notes, Status: store.Status(j.Status), Priority: store.Priority(j.Priority),
		WaitingOn: nonEmpty(each(j.WaitingOn, personRefJSON.store)), OwedTo: nonEmpty(each(j.OwedTo, personRefJSON.store)),
		DueOn: j.DueOn, SnoozedUntil: j.SnoozedUntil, TodaySince: j.TodaySince,
		Source: j.Source, Labels: nonEmpty(j.Labels), BlockedBy: nonEmpty(j.BlockedBy),
		SubIssueCount: j.SubIssueCount, SubIssueClosedCount: j.SubIssueClosedCount, CommentCount: j.CommentCount,
		CreatedAt: j.CreatedAt.UTC(), UpdatedAt: j.UpdatedAt.UTC(),
		ClosedAt: fromWhen(j.ClosedAt), DeletedAt: fromWhen(j.DeletedAt),
	}
}

func toPersonRef(p store.PersonRef) personRefJSON { return personRefJSON{ID: p.ID, Name: p.Name} }

func (j personRefJSON) store() store.PersonRef { return store.PersonRef{ID: j.ID, Name: j.Name} }

func toDetail(d store.IssueDetail) issueDetailJSON {
	o := issueDetailJSON{
		issueJSON:    toIssue(d.Issue),
		SubIssues:    each(d.SubIssues, toIssue),
		Links:        each(d.Links, toLink),
		Comments:     each(d.Comments, toComment),
		Relations:    each(d.Relations, toRelation),
		DoingSince:   when(d.DoingSince),
		DoingSeconds: int64(d.DoingTime / time.Second),
	}
	if d.Parent != nil {
		p := toIssue(*d.Parent)
		o.Parent = &p
	}
	return o
}

func (j issueDetailJSON) store() store.IssueDetail {
	d := store.IssueDetail{
		Issue: j.issueJSON.store(),
		// Sub-issues are read as a list page, which is never nil.
		SubIssues:  each(j.SubIssues, issueJSON.store),
		Links:      nonEmpty(each(j.Links, linkJSON.store)),
		Comments:   nonEmpty(each(j.Comments, commentJSON.store)),
		Relations:  nonEmpty(each(j.Relations, relationJSON.store)),
		DoingSince: fromWhen(j.DoingSince),
		DoingTime:  time.Duration(j.DoingSeconds) * time.Second,
	}
	if j.Parent != nil {
		p := j.Parent.store()
		d.Parent = &p
	}
	return d
}

func toLink(l store.Link) linkJSON {
	return linkJSON{
		ID: l.ID, IssueID: l.IssueID, Kind: string(l.Kind), Ref: l.Ref, URL: l.URL,
		Title: l.Title, State: l.State, Detail: l.Detail,
		CheckedAt: when(l.CheckedAt), CreatedAt: l.CreatedAt.UTC(),
	}
}

func (j linkJSON) store() store.Link {
	return store.Link{
		ID: j.ID, IssueID: j.IssueID, Kind: links.Kind(j.Kind), Ref: j.Ref, URL: j.URL,
		Title: j.Title, State: j.State, Detail: j.Detail,
		CheckedAt: fromWhen(j.CheckedAt), CreatedAt: j.CreatedAt.UTC(),
	}
}

func toComment(c store.Comment) commentJSON {
	j := commentJSON{ID: c.ID, IssueID: c.IssueID, Body: c.Body, CreatedAt: c.CreatedAt.UTC(), EditedAt: when(c.EditedAt), Via: c.Via}
	if c.Change != nil {
		j.Change = &commentChangeJSON{Reason: c.Change.Reason, Fields: toFieldPairs(c.Change.Fields)}
	}
	return j
}

func (j commentJSON) store() store.Comment {
	c := store.Comment{ID: j.ID, IssueID: j.IssueID, Body: j.Body, CreatedAt: j.CreatedAt.UTC(), EditedAt: fromWhen(j.EditedAt), Via: j.Via}
	if j.Change != nil {
		c.Change = &store.CommentChange{Reason: j.Change.Reason, Fields: fromFieldPairs(j.Change.Fields)}
	}
	return c
}

func toRelation(r store.Relation) relationJSON {
	return relationJSON{Kind: string(r.Kind), IssueID: r.IssueID, Title: r.Title, Status: string(r.Status)}
}

func (j relationJSON) store() store.Relation {
	return store.Relation{Kind: store.RelationKind(j.Kind), IssueID: j.IssueID, Title: j.Title, Status: store.Status(j.Status)}
}

func toProject(p store.Project) projectJSON {
	return projectJSON{
		ID: p.ID, Name: p.Name, Description: p.Description, Status: string(p.Status), TargetOn: p.TargetOn,
		Color: string(p.Color), OpenIssues: p.OpenIssues, ClosedIssues: p.ClosedIssues,
		CreatedAt: p.CreatedAt.UTC(), UpdatedAt: p.UpdatedAt.UTC(),
		ClosedAt: when(p.ClosedAt), DeletedAt: when(p.DeletedAt),
	}
}

func (j projectJSON) store() store.Project {
	return store.Project{
		ID: j.ID, Name: j.Name, Description: j.Description, Status: store.ProjectStatus(j.Status), TargetOn: j.TargetOn,
		Color: store.ProjectColor(j.Color), OpenIssues: j.OpenIssues, ClosedIssues: j.ClosedIssues,
		CreatedAt: j.CreatedAt.UTC(), UpdatedAt: j.UpdatedAt.UTC(),
		ClosedAt: fromWhen(j.ClosedAt), DeletedAt: fromWhen(j.DeletedAt),
	}
}

func toPerson(p store.Person) personJSON {
	return personJSON{
		Revision: p.Revision, ID: p.ID, Name: p.Name, Email: list(p.Emails), GitHub: list(p.GitHubLogins), LinearID: list(p.LinearIDs), SlackID: list(p.SlackIDs),
		Notes: p.Notes, PrivateNotes: p.PrivateNotes, CreatedAt: p.CreatedAt.UTC(), UpdatedAt: p.UpdatedAt.UTC(), DeletedAt: when(p.DeletedAt),
	}
}

func (j personJSON) store() store.Person {
	return store.Person{
		Revision: j.Revision, ID: j.ID, Name: j.Name, Emails: nonEmpty(j.Email), GitHubLogins: nonEmpty(j.GitHub), LinearIDs: nonEmpty(j.LinearID),
		SlackIDs: nonEmpty(j.SlackID), Notes: j.Notes, PrivateNotes: j.PrivateNotes,
		CreatedAt: j.CreatedAt.UTC(), UpdatedAt: j.UpdatedAt.UTC(), DeletedAt: fromWhen(j.DeletedAt),
	}
}

func toLabel(l store.LabelCount) labelJSON { return labelJSON{Name: l.Name, OpenIssues: l.Open} }

func (j labelJSON) store() store.LabelCount {
	return store.LabelCount{Name: j.Name, Open: j.OpenIssues}
}

func toChangeset(c store.Changeset) changesetJSON {
	return changesetJSON{ID: c.ID, At: c.At.UTC(), Op: c.Op, Via: c.Via, Reason: c.Reason, Changes: each(c.Changes, toChange)}
}

func (j changesetJSON) store() store.Changeset {
	return store.Changeset{ID: j.ID, At: j.At.UTC(), Op: j.Op, Via: j.Via, Reason: j.Reason, Changes: nonEmpty(each(j.Changes, changeJSON.store))}
}

func toChange(c store.Change) changeJSON {
	return changeJSON{
		ID: c.ID, Kind: string(c.Kind), IssueID: nullID(c.IssueID), ProjectID: nullID(c.ProjectID), PersonID: nullID(c.PersonID),
		CommentID: nullID(c.CommentID), RelatedID: nullID(c.RelatedID), Fields: toFieldPairs(c.Fields),
	}
}

func (j changeJSON) store() store.Change {
	return store.Change{
		ID: j.ID, Kind: store.ChangeKind(j.Kind), IssueID: fromID(j.IssueID), ProjectID: fromID(j.ProjectID), PersonID: fromID(j.PersonID),
		CommentID: fromID(j.CommentID), RelatedID: fromID(j.RelatedID), Fields: fromFieldPairs(j.Fields),
	}
}

func toFieldPairs(diffs map[string]store.FieldDiff) map[string]fieldPair {
	out := make(map[string]fieldPair, len(diffs))
	for k, d := range diffs {
		out[k] = fieldPair{d.Old, d.New}
	}
	return out
}

func fromFieldPairs(pairs map[string]fieldPair) map[string]store.FieldDiff {
	out := make(map[string]store.FieldDiff, len(pairs))
	for k, p := range pairs {
		out[k] = store.FieldDiff{Old: p[0], New: p[1]}
	}
	return out
}

func toPage[T, J any](p query.Page[T], f func(T) J) pageJSON[J] {
	return pageJSON[J]{Items: each(p.Items, f), Total: p.Total, Page: p.Page, PerPage: p.PerPage, TotalPages: p.TotalPages, View: p.View}
}

func fromPage[J, T any](p pageJSON[J], f func(J) T) query.Page[T] {
	return query.Page[T]{Items: each(p.Items, f), Total: p.Total, Page: p.Page, PerPage: p.PerPage, TotalPages: p.TotalPages, View: p.View}
}

// fieldPair is a field's value before and after, read back as the store reads
// it, so an id compares with the store's own types instead of arriving as
// float64.
type fieldPair [2]any

func (p *fieldPair) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var raw [2]jsontext.Value
	if err := jsonv2.UnmarshalDecode(dec, &raw); err != nil {
		return err
	}
	for i, v := range raw {
		var err error
		if p[i], err = store.FieldValue(v); err != nil {
			return err
		}
	}
	return nil
}
