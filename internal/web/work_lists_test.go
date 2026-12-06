package web

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"todos/internal/query"
	"todos/internal/store"
)

func addWork(t *testing.T, s *site, in store.NewIssue) store.Issue {
	t.Helper()
	is, err := s.st.AddIssue(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return is
}

func TestWorkLists(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	ctx := context.Background()
	person, err := s.st.CreatePerson(ctx, store.NewPerson{Name: "Sam", PrivateNotes: "PRIVATE"})
	if err != nil {
		t.Fatal(err)
	}
	project, err := s.st.CreateProject(ctx, store.NewProject{Name: "Launch"})
	if err != nil {
		t.Fatal(err)
	}
	backlog := addWork(t, s, store.NewIssue{Title: "review draft", Notes: "<script>notes</script>", Priority: store.PriorityHigh, ProjectID: &project.ID, OwedTo: []int64{person.ID}, DueOn: "2020-01-01", Links: []string{"https://example.com/review"}})
	other := addWork(t, s, store.NewIssue{Title: "review other"})
	someday := addWork(t, s, store.NewIssue{Title: "maybe <script>", Status: store.StatusSomeday})
	later := addWork(t, s, store.NewIssue{Title: "later", Status: store.StatusSomeday})
	gone := addWork(t, s, store.NewIssue{Title: "gone"})
	if err := s.st.DeleteIssue(ctx, gone.ID); err != nil {
		t.Fatal(err)
	}
	added := map[string]int64{}
	for _, is := range []store.NewIssue{
		{Title: "picked", Today: true}, {Title: "snoozed", SnoozedUntil: "2099-01-01"},
		{Title: "waiting", WaitingOn: []int64{person.ID}}, {Title: "doing", Status: store.StatusDoing},
		{Title: "done", Status: store.StatusDone}, {Title: "dropped", Status: store.StatusDropped},
		// Each matches every filter Backlog and Someday accept, so only their
		// locked filters can keep the other two out.
		{Title: "shared open", ProjectID: &project.ID, OwedTo: []int64{person.ID}},
		{Title: "shared waiting", ProjectID: &project.ID, WaitingOn: []int64{person.ID}},
		{Title: "shared someday", Status: store.StatusSomeday, ProjectID: &project.ID, OwedTo: []int64{person.ID}},
		{Title: "review waiting", WaitingOn: []int64{person.ID}}, {Title: "review done", Status: store.StatusDone},
	} {
		added[is.Title] = addWork(t, s, is).ID
	}
	for _, id := range []int64{backlog.ID, later.ID, other.ID} {
		if err := s.st.AddRelation(ctx, someday.ID, store.RelationBlocks, id); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.st.DeleteIssue(ctx, other.ID); err != nil {
		t.Fatal(err)
	}
	wrongProject := addWork(t, s, store.NewIssue{Title: "review ungrouped", OwedTo: []int64{person.ID}})
	wrongPerson := addWork(t, s, store.NewIssue{Title: "review unassigned", ProjectID: &project.ID})
	before, err := s.st.History(ctx, query.View{PerPage: query.EveryMatch})
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		path string
		ids  []int64
	}{
		{"/backlog", []int64{backlog.ID, wrongProject.ID, wrongPerson.ID, added["shared open"]}},
		{"/someday", []int64{someday.ID, later.ID, added["shared someday"]}},
		{"/issues", []int64{backlog.ID, someday.ID, later.ID, wrongProject.ID, wrongPerson.ID, added["picked"], added["snoozed"], added["waiting"],
			added["doing"], added["shared open"], added["shared waiting"], added["shared someday"], added["review waiting"]}},
		{fmt.Sprintf("/backlog?q=shared&project=%d&person=%d", project.ID, person.ID), []int64{added["shared open"]}},
		{fmt.Sprintf("/someday?q=shared&project=%d&person=%d", project.ID, person.ID), []int64{added["shared someday"]}},
		{"/issues?q=review", []int64{backlog.ID, wrongProject.ID, wrongPerson.ID, added["review waiting"]}},
		{fmt.Sprintf("/backlog?q=review&project=%d&person=%d", project.ID, person.ID), []int64{backlog.ID}},
		{fmt.Sprintf("/backlog?q=other&project=%d&person=%d", project.ID, person.ID), nil},
		{"/backlog?q=&person=&project=", []int64{backlog.ID, wrongProject.ID, wrongPerson.ID, added["shared open"]}},
		{"/backlog?q=notes", []int64{backlog.ID}},
	} {
		a := s.get(tt.path)
		got := rows(a.body)
		if a.status != 200 || len(got) != len(tt.ids) || !strings.Contains(a.body, fmt.Sprintf("%d found", len(tt.ids))) {
			t.Fatalf("%s: %d, %d rows: %s", tt.path, a.status, len(got), a.body)
		}
		for _, id := range tt.ids {
			if got[id] == "" {
				t.Errorf("%s missing %d", tt.path, id)
			}
		}
		if strings.Contains(a.body, "<script>") || strings.Contains(a.body, "PRIVATE") {
			t.Fatal("unsafe content")
		}
	}
	for _, path := range []string{"/today", "/backlog", "/someday"} {
		if rows(s.get(path).body)[added["waiting"]] != "" {
			t.Errorf("%s lists the unpicked waiting issue", path)
		}
	}
	if !strings.Contains(s.get("/issues").body, "<h1") || !strings.Contains(between(s.get("/issues").body, "<h1", "</h1>"), "Issues") {
		t.Error("Issues has no Issues heading")
	}
	opened := s.listWith("/backlog", backlog.ID).body
	if !strings.Contains(rows(opened)[backlog.ID], "due 2020-01-01") {
		t.Errorf("row lacks its due date")
	}
	// The panel raw, so the notes are seen escaped.
	_, panel, _ := strings.Cut(opened, `<aside class="issue-panel"`)
	for _, text := range []string{`<span class="issue-panel__relation">Blocked by</span>`, fmt.Sprintf(`<span class="issue-panel__issue-id">%d</span>`, someday.ID), "https://example.com/review"} {
		if !strings.Contains(panel, text) {
			t.Errorf("panel lacks %s", text)
		}
	}
	// The notes are the issue page's, seen escaped.
	if page := s.get(fmt.Sprintf("/issues/%d", backlog.ID)).body; !strings.Contains(page, "&lt;script&gt;notes&lt;/script&gt;") {
		t.Error("the issue page lacks the notes, escaped")
	}
	panel = issuePanelOf(s.selectFrom("/someday?q=maybe", someday.ID).body)
	for _, id := range []int64{backlog.ID, later.ID} {
		title := must(s.st.GetIssue(ctx, id)).Title
		if !strings.Contains(panel, fmt.Sprintf(`<span class="issue-panel__issue-id">%d</span> <span class="issue-panel__issue-title">%s</span>`, id, title)) {
			t.Errorf("dependency missing: blocks %d: %s", id, title)
		}
	}
	if strings.Contains(panel, "review other") {
		t.Fatal("deleted target shown")
	}
	for _, path := range []string{"/today", "/backlog", "/someday", "/issues", "/someday?q=maybe&page=1", "/backlog?person=1", "/issues?q=review&page=1"} {
		body := s.get(path).body
		for _, destination := range []string{"/today", "/backlog", "/someday", "/issues"} {
			if !strings.Contains(body, `href="`+destination+`"`) {
				t.Errorf("%s lacks %s", path, destination)
			}
		}
		current, _, _ := strings.Cut(path, "?")
		if !strings.Contains(body, `href="`+current+`" aria-current="page"`) || strings.Count(body, `aria-current="page"`) != 1 {
			t.Errorf("%s not current", path)
		}

		if !strings.Contains(body, `<p class="shell-menu__heading" aria-hidden="true">Views</p>`) {
			t.Errorf("%s menu is not labelled Views", path)
		}
		menu := between(body, `<nav class="shell-menu__links"`, `</nav>`)
		if strings.Index(menu, `href="/someday"`) > strings.Index(menu, `href="/issues"`) {
			t.Errorf("%s menu does not end with Issues", path)
		}
		for _, destination := range []string{"/today", "/backlog", "/someday", "/issues"} {
			if !strings.Contains(menu, `href="`+destination+`"`) {
				t.Errorf("%s menu lost base link %s", path, destination)
			}
		}
		if strings.Count(body, "<main") != 1 || strings.Count(body, `id="main-content"`) != 1 || !strings.Contains(body, `<main class="shell__content" id="main-content" tabindex="-1">`) || !strings.Contains(body, `href="#main-content">Skip to issues</a>`) {
			t.Errorf("%s has no unique keyboard skip destination", path)
		}
		if strings.Index(body, "</nav>") > strings.Index(body, "<main") {
			t.Errorf("%s navigation is inside the main landmark", path)
		}
	}
	after, err := s.st.History(ctx, query.View{PerPage: query.EveryMatch})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatal("GET changed history")
	}
}

func TestWorkListInputs(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	for _, tt := range []struct{ query, field string }{
		{"colour=red", "colour"}, {"q=a&q=b", "q"}, {"project=1&project=2", "project"}, {"person=1&person=2", "person"}, {"page=1&page=2", "page"},
		{"person=0", "person"}, {"project=-1", "project"}, {"project=1.2", "project"}, {"person=%2B1", "person"}, {"person=9223372036854775808", "person"},
		{"page=0", "page"}, {"page=", "page"}, {"page=abc", "page"}, {"page=9223372036854775807", "page"},
		{"q=%00", "q"}, {"q=" + strings.Repeat("x", 1001), "q"}, {"q=%xx", "query"}, {"%3Cscript%3E=1", "&lt;script&gt;"},
	} {
		for _, path := range []string{"/backlog", "/someday", "/issues"} {
			a := s.get(path + "?" + tt.query)
			if a.status != 400 || !isHTML(a) || !strings.Contains(a.body, tt.field+":") || strings.Contains(a.body, "<script>") {
				t.Errorf("%s?%s: %d %s", path, tt.query, a.status, a.body)
			}
		}
	}
	for _, path := range []string{"/backlog", "/someday", "/issues"} {
		for _, method := range []string{"POST", "PUT", "PATCH", "DELETE"} {
			a := s.do(method, path)
			if a.status != 405 || a.header.Get("Allow") != "GET, HEAD" {
				t.Errorf("%s %s: %d", method, path, a.status)
			}
		}
	}
}

func TestWorkListPaging(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	ctx := context.Background()
	person, err := s.st.CreatePerson(ctx, store.NewPerson{Name: "Sam"})
	if err != nil {
		t.Fatal(err)
	}
	project, err := s.st.CreateProject(ctx, store.NewProject{Name: "Launch"})
	if err != nil {
		t.Fatal(err)
	}
	for range 35 {
		addWork(t, s, store.NewIssue{Title: "Maybe & later", Status: store.StatusSomeday, ProjectID: &project.ID, OwedTo: []int64{person.ID}})
	}
	q := url.Values{"q": {"Maybe &"}, "project": {fmt.Sprint(project.ID)}, "person": {fmt.Sprint(person.ID)}}
	path := "/someday?" + q.Encode()
	first := s.get(path)
	q.Set("page", "2")
	secondURL := "/someday?" + q.Encode()
	if len(rows(first.body)) != 30 || !strings.Contains(first.body, "35 found") || !strings.Contains(first.body, html.EscapeString(secondURL)) {
		t.Fatalf("first page: %s", first.body)
	}
	// The same 35 someday issues are live work, so Issues pages them alike.
	if issues := s.get("/issues"); len(rows(issues.body)) != 30 || !strings.Contains(issues.body, "35 found") ||
		!strings.Contains(between(issues.body, "<h1", "</h1>"), "Issues") || !strings.Contains(issues.body, `href="/issues?page=2"`) {
		t.Fatalf("Issues page: %s", issues.body)
	}
	second := s.get(secondURL)
	if len(rows(second.body)) != 5 || !strings.Contains(second.body, `value="Maybe &amp;"`) || !strings.Contains(second.body, ">Project is Launch<") ||
		!strings.Contains(second.body, ">Person is Sam<") || strings.Contains(second.body, `name="page"`) {
		t.Fatalf("second page: %s", second.body)
	}
	for id := range rows(first.body) {
		if rows(second.body)[id] != "" {
			t.Fatal("page overlap")
		}
	}

	t.Run("Page beyond the last", func(t *testing.T) {
		q.Set("page", "99")
		a := s.get("/someday?" + q.Encode())
		q.Set("page", "2")
		if a.status != http.StatusFound || a.header.Get("Location") != "/someday?"+q.Encode() {
			t.Errorf("answered %d, Location %q, want 302 to %q", a.status, a.header.Get("Location"), "/someday?"+q.Encode())
		}
	})

	t.Run("Page past an empty list", func(t *testing.T) {
		a := s.get("/backlog?page=3")
		if a.status != http.StatusFound || a.header.Get("Location") != "/backlog?page=1" {
			t.Fatalf("answered %d, Location %q", a.status, a.header.Get("Location"))
		}
		if b := s.get("/backlog?page=1"); b.status != 200 || !strings.Contains(b.body, "No matching issues") {
			t.Errorf("the empty state: %d %s", b.status, b.body)
		}
	})
}

func TestWorkListOptions(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	ctx := context.Background()
	for i := range 35 {
		name := fmt.Sprintf("Option %02d", i)
		if _, err := s.st.CreatePerson(ctx, store.NewPerson{Name: name, PrivateNotes: "PRIVATE"}); err != nil {
			t.Fatal(err)
		}
		if _, err := s.st.CreateProject(ctx, store.NewProject{Name: name, Status: store.ProjectDone}); err != nil {
			t.Fatal(err)
		}
	}
	body := s.get("/backlog").body
	for _, menu := range []string{"filter-project", "filter-person"} {
		if got := strings.Count(between(body, `id="`+menu+`"`, `</div>`), `class="filter-sub__value"`); got != 35 {
			t.Errorf("%s lists %d of 35", menu, got)
		}
	}
	if !strings.Contains(between(body, `id="filter-person"`, `</div>`), "Option 34") || strings.Contains(body, "PRIVATE") {
		t.Fatal("options truncated or private")
	}
	id := int64(35)
	associated := addWork(t, s, store.NewIssue{Title: "Retained association", Status: store.StatusSomeday, ProjectID: &id, OwedTo: []int64{id}})
	if err := s.st.DeletePerson(ctx, 35); err != nil {
		t.Fatal(err)
	}
	if err := s.st.DeleteProject(ctx, 35); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"project", "person"} {
		a := s.get("/someday?" + key + "=35")
		chip := map[string]string{"project": ">Project is Option 34 (deleted)<", "person": ">Person is Option 34 (deleted)<"}[key]
		if a.status != 200 || rows(a.body)[associated.ID] == "" || !strings.Contains(a.body, chip) {
			t.Errorf("deleted %s: %s", key, a.body)
		}
		a = s.get("/backlog?" + key + "=99999")
		chip = map[string]string{"project": ">Project is Project #99999<", "person": ">Person is Person #99999<"}[key]
		if a.status != 200 || len(rows(a.body)) != 0 || !strings.Contains(a.body, chip) || !strings.Contains(a.body, ">Reset</a>") {
			t.Errorf("missing %s: %s", key, a.body)
		}
	}
}

func TestWorkListDesign(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	if err := s.st.Close(); err != nil {
		t.Fatal(err)
	} // design pages must not read the database
	for _, path := range []string{"/design", "/design/experiments/work-lists", "/design/experiments/shell"} {
		a := s.get(path)
		for _, text := range []string{`class="view-header"`, `class="work-paging"`, "Backlog", "Someday", "No matching issues", "blocks 51:", "31 found"} {
			if a.status != 200 || !strings.Contains(a.body, text) {
				t.Errorf("%s lacks %s (%d)", path, text, a.status)
			}
		}
		if strings.Count(a.body, "<main") != 1 || strings.Contains(a.body, `id="main-content"`) {
			t.Errorf("%s has nested landmarks or specimen skip targets", path)
		}
		if path != "/design/experiments/work-lists" {
			if strings.Count(a.body, `class="shell-menu"`) != 6 || !strings.Contains(a.body, `href="/issues" aria-current="page"`) || !strings.Contains(a.body, `class="today today--wide"`) || !strings.Contains(a.body, `class="work-list work-list--wide"`) {
				t.Errorf("%s lacks actual shell specimens", path)
			}
		}

	}
}

func TestWorkListChangedAfterList(t *testing.T) {
	t.Parallel()
	open, someday, done := store.StatusOpen, store.StatusSomeday, store.StatusDone
	picked, snooze := true, "2099-01-01"
	for _, tt := range []struct {
		name, path  string
		status      store.Status
		patch       store.IssuePatch
		gone, purge bool
	}{
		{name: "backlog status", path: "/backlog", status: open, patch: store.IssuePatch{Status: &done}},
		{name: "backlog pick", path: "/backlog", status: open, patch: store.IssuePatch{Today: &picked}},
		{name: "backlog snooze", path: "/backlog", status: open, patch: store.IssuePatch{SnoozedUntil: &snooze}},
		{name: "someday promoted", path: "/someday", status: someday, patch: store.IssuePatch{Status: &open}},
		{name: "deleted", path: "/someday", status: someday, gone: true},
		{name: "purged", path: "/backlog", status: open, gone: true, purge: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := newSite(t)
			is := addWork(t, s, store.NewIssue{Title: "changing", Status: tt.status})
			if tt.gone {
				s.serve(goneAfterList{Service: s.st, id: is.ID, purge: tt.purge, done: new(bool)})
			} else {
				s.serve(changedAfterList{Service: s.st, id: is.ID, patch: tt.patch})
			}
			a := s.get(tt.path)
			if a.status != 200 || len(rows(a.body)) != 0 {
				t.Fatalf("outdated row: %d %s", a.status, a.body)
			}
		})
	}
}
