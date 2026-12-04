package httpapi

import (
	jsonv2 "encoding/json/v2"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"todos/internal/links"
	"todos/internal/query"
	"todos/internal/store"
)

var (
	t0 = time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC)
	t1 = time.Date(2026, 10, 15, 17, 30, 5, 0, time.UTC)
)

func fullIssue(id int64) store.Issue {
	return store.Issue{Revision: 9007199254740990,
		ID: id, ParentID: 2, ProjectID: 3, ProjectName: "Billing migration", Title: "Review acme/repo#12",
		Notes: "- [ ] read", Status: store.StatusDone, Priority: store.PriorityHigh,
		WaitingOn: []store.PersonRef{{ID: 4, Name: "Sam Lee"}}, OwedTo: []store.PersonRef{{ID: 5, Name: "Ana"}, {ID: 6, Name: "Bo"}}, DueOn: "2026-10-20", SnoozedUntil: "2026-10-16", TodaySince: "2026-10-15", Source: "acme/repo#12",
		CreatedAt: t0, UpdatedAt: t1, ClosedAt: t1, DeletedAt: t1, Labels: []string{"review", "q4"},
		BlockedBy: []int64{7, 9}, SubIssueCount: 3, SubIssueClosedCount: 1, CommentCount: 2,
	}
}

func fullLink() store.Link {
	return store.Link{
		ID: 5, IssueID: 1, Kind: links.GitHubPR, Ref: "acme/repo#12", URL: "https://github.com/acme/repo/pull/12",
		Title: "Fix the thing", State: "merged", Detail: `{"reviews":2}`, CheckedAt: t1, CreatedAt: t0,
	}
}

// noZero fails when a field of v, or of a struct it embeds, is left at its
// zero value, so a field added to a store type cannot be skipped here and in
// the conversions without notice.
func noZero(t *testing.T, name string, v any) {
	t.Helper()
	rv := reflect.ValueOf(v)
	for i := range rv.NumField() {
		f, field := rv.Field(i), rv.Type().Field(i)
		if field.Anonymous && f.Kind() == reflect.Struct {
			noZero(t, name+"."+field.Name, f.Interface())
			continue
		}
		if f.IsZero() {
			t.Errorf("%s.%s is not set; fill it so the round trip checks it", name, field.Name)
		}
	}
}

// roundTrip sends v through its JSON type and back.
func roundTrip[T, J any](t *testing.T, v T, to func(T) J, from func(J) T) T {
	t.Helper()
	data, err := jsonv2.Marshal(to(v), jsonv2.Deterministic(true))
	if err != nil {
		t.Fatal(err)
	}
	var j J
	if err := jsonv2.Unmarshal(data, &j); err != nil {
		t.Fatal(err)
	}
	return from(j)
}

func TestRecordsSurviveTheirJSON(t *testing.T) {
	t.Parallel()
	parent := fullIssue(2)
	detail := store.IssueDetail{
		Issue: fullIssue(1), Parent: &parent, SubIssues: []store.Issue{fullIssue(4)},
		Links: []store.Link{fullLink()},
		Comments: []store.Comment{
			{ID: 6, IssueID: 1, Body: "PM wants the existing flow", CreatedAt: t0, EditedAt: t1, Via: "mcp:~/Projects/acme",
				Change: &store.CommentChange{Reason: "shipped", Fields: map[string]store.FieldDiff{
					"status":     {Old: "open", New: "waiting"},
					"waiting_on": {Old: nil, New: []any{int64(3)}},
				}}},
			// A free comment, never edited: change and edited_at are null.
			{ID: 8, IssueID: 1, Body: "Pinged Sam", CreatedAt: t1, Via: "cli"},
		},
		Relations:  []store.Relation{{Kind: store.RelationBlockedBy, IssueID: 7, Title: "Deploy", Status: store.StatusWaiting}},
		DoingSince: t1, DoingTime: 90 * time.Minute,
	}
	project := store.Project{
		ID: 3, Name: "Billing migration", Description: "Move every invoice.", Status: store.ProjectDone,
		TargetOn: "2026-12-01", Color: store.ColorSky, CreatedAt: t0, UpdatedAt: t1, ClosedAt: t1, DeletedAt: t1, OpenIssues: 2, ClosedIssues: 1,
	}
	person := store.Person{Revision: 9007199254740990,
		ID: 5, Name: "Sam Lee", Emails: []string{"sam@example.com", "sam@home.example"}, GitHubLogins: []string{"samlee"},
		LinearIDs: []string{"0f8b2c4e-3d1a-4b5c-9e7f-1a2b3c4d5e6f"}, SlackIDs: []string{"U0123ABCD"}, Notes: "Prefers async reviews.", PrivateNotes: "Ready for a lead role.", CreatedAt: t0, UpdatedAt: t1, DeletedAt: t1,
	}
	changeset := store.Changeset{
		ID: 8, At: t1, Op: "update_issue", Via: "cli", Reason: "shipped",
		Changes: []store.Change{{
			ID: 9, Kind: store.IssueUpdated, IssueID: 1, ProjectID: 3, PersonID: 5, CommentID: 6, RelatedID: 7,
			Fields: map[string]store.FieldDiff{
				"status":    {Old: "open", New: "done"},
				"parent_id": {Old: int64(2), New: nil},
				"closed_at": {Old: nil, New: "2026-10-15T17:30:05Z"},
			},
		}},
	}
	label := store.LabelCount{Name: "review", Open: 2}
	page := query.Page[store.Issue]{
		Items: []store.Issue{fullIssue(1)}, Total: 3, Page: 2, PerPage: 1, TotalPages: 3,
		View: query.View{Search: "plan", Filters: []query.Filter{query.Is("status", "done")},
			Sort: &query.Sort{Field: "priority", Direction: query.Asc}, Page: 2, PerPage: 1},
	}

	for name, v := range map[string]any{
		"Issue": detail.Issue, "IssueDetail": detail, "Link": detail.Links[0], "Comment": detail.Comments[0],
		"Relation": detail.Relations[0], "Project": project, "Person": person, "LabelCount": label, "Changeset": changeset,
		"Change": changeset.Changes[0], "Page": page,
	} {
		noZero(t, name, v)
	}

	check := func(name string, got, want any) {
		t.Helper()
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s changed in its JSON:\n got %+v\nwant %+v", name, got, want)
		}
	}
	check("IssueDetail", roundTrip(t, detail, toDetail, issueDetailJSON.store), detail)
	check("Project", roundTrip(t, project, toProject, projectJSON.store), project)
	check("Person", roundTrip(t, person, toPerson, personJSON.store), person)
	check("LabelCount", roundTrip(t, label, toLabel, labelJSON.store), label)
	check("Changeset", roundTrip(t, changeset, toChangeset, changesetJSON.store), changeset)
	check("Page", roundTrip(t, page,
		func(p query.Page[store.Issue]) pageJSON[issueJSON] { return toPage(p, toIssue) },
		func(p pageJSON[issueJSON]) query.Page[store.Issue] { return fromPage(p, issueJSON.store) }), page)

	// A client that does not share these types reads records by these keys,
	// and the round trip survives a renamed one.
	issueKeys := "id parent_id project_id project title notes status priority waiting_on owed_to due_on snoozed_until today_since " +
		"revision source labels blocked_by sub_issue_count sub_issue_closed_count comment_count created_at updated_at closed_at deleted_at"
	for name, tt := range map[string]struct {
		v    any
		keys string
	}{
		"issue and its detail": {toDetail(detail), issueKeys + " parent sub_issues links comments relations doing_since doing_seconds"},
		"project":              {toProject(project), "id name description status target_on color open_issues closed_issues created_at updated_at closed_at deleted_at"},
		"person":               {toPerson(person), "revision id name email github linear_id slack_id notes private_notes created_at updated_at deleted_at"},
		"comment":              {toComment(detail.Comments[0]), "id issue_id body created_at edited_at via change"},
		"link":                 {toLink(detail.Links[0]), "id issue_id kind ref url title state detail checked_at created_at"},
		"relation":             {toRelation(detail.Relations[0]), "kind issue_id title status"},
		"changeset":            {toChangeset(changeset), "id at op via reason changes"},
		"change":               {toChange(changeset.Changes[0]), "id kind issue_id project_id person_id comment_id related_id fields"},
	} {
		data, err := jsonv2.Marshal(tt.v)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := jsonv2.Unmarshal(data, &m); err != nil {
			t.Fatal(err)
		}
		got, want := slices.Sorted(maps.Keys(m)), strings.Fields(tt.keys)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s keys = %v\nwant %v", name, got, want)
		}
	}
}

// Time doing: when the current stretch began, and the time in all in whole
// seconds.
func TestTimeDoingInJSON(t *testing.T) {
	t.Parallel()
	d := store.IssueDetail{Issue: fullIssue(4), DoingSince: t1, DoingTime: 90 * time.Minute}
	data, err := jsonv2.Marshal(toDetail(d))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := jsonv2.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got["doing_since"] != "2026-10-15T17:30:05Z" || got["doing_seconds"] != float64(5400) {
		t.Errorf("doing_since %v, doing_seconds %v; want 2026-10-15T17:30:05Z and 5400", got["doing_since"], got["doing_seconds"])
	}
	d = store.IssueDetail{Issue: fullIssue(4)}
	if data, err = jsonv2.Marshal(toDetail(d)); err != nil {
		t.Fatal(err)
	}
	got = nil
	if err := jsonv2.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if v, ok := got["doing_since"]; !ok || v != nil || got["doing_seconds"] != float64(0) {
		t.Errorf("not doing: doing_since %v (present %v), doing_seconds %v; want null and 0", v, ok, got["doing_seconds"])
	}
}

func TestEmptyFieldsInJSON(t *testing.T) {
	t.Parallel()
	is := store.Issue{Revision: 9007199254740990, ID: 1, Title: "a", Status: store.StatusOpen, Priority: store.PriorityNone, CreatedAt: t0, UpdatedAt: t0}
	data, err := jsonv2.Marshal(toIssue(is), jsonv2.Deterministic(true))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := jsonv2.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]any{
		"parent_id": nil, "project_id": nil, "closed_at": nil, "deleted_at": nil,
		"notes": "", "project": "", "priority": "none", "labels": []any{}, "blocked_by": []any{},
		"created_at": "2026-10-14T09:00:00Z",
	} {
		if !reflect.DeepEqual(got[key], want) {
			t.Errorf("%s = %#v, want %#v", key, got[key], want)
		}
	}
	if back := roundTrip(t, is, toIssue, issueJSON.store); !reflect.DeepEqual(back, is) {
		t.Errorf("empty issue changed in its JSON:\n got %+v\nwant %+v", back, is)
	}
}
