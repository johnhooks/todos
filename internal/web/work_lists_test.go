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
	for _, is := range []store.NewIssue{
		{Title: "picked", Today: true}, {Title: "snoozed", SnoozedUntil: "2099-01-01"},
		{Title: "waiting", WaitingOn: []int64{person.ID}}, {Title: "doing", Status: store.StatusDoing},
		{Title: "done", Status: store.StatusDone}, {Title: "dropped", Status: store.StatusDropped},
	} {
		addWork(t, s, is)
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
		{"/backlog", []int64{backlog.ID, wrongProject.ID, wrongPerson.ID}}, {"/someday", []int64{someday.ID, later.ID}},
		{fmt.Sprintf("/backlog?q=review&project=%d&person=%d", project.ID, person.ID), []int64{backlog.ID}},
		{fmt.Sprintf("/backlog?q=other&project=%d&person=%d", project.ID, person.ID), nil},
		{"/backlog?q=&person=&project=", []int64{backlog.ID, wrongProject.ID, wrongPerson.ID}},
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
	row := rows(s.get("/backlog").body)[backlog.ID]
	for _, text := range []string{fmt.Sprintf("blocked by %d", someday.ID), "due 2020-01-01", "https://example.com/review", "&lt;script&gt;notes&lt;/script&gt;"} {
		if !strings.Contains(row, text) {
			t.Errorf("row lacks %s", text)
		}
	}
	row = rows(s.get("/someday?q=maybe").body)[someday.ID]
	for _, text := range []string{fmt.Sprintf("blocks %d: review draft", backlog.ID), fmt.Sprintf("blocks %d: later", later.ID)} {
		if !strings.Contains(row, text) {
			t.Errorf("dependency missing: %s", text)
		}
	}
	if strings.Contains(row, "review other") {
		t.Fatal("deleted target shown")
	}
	for _, path := range []string{"/today", "/backlog", "/someday", "/someday?q=maybe&page=1", "/backlog?person=1"} {
		body := s.get(path).body
		for _, destination := range []string{"/today", "/backlog", "/someday"} {
			if !strings.Contains(body, `href="`+destination+`"`) {
				t.Errorf("%s lacks %s", path, destination)
			}
		}
		current, _, _ := strings.Cut(path, "?")
		if !strings.Contains(body, `href="`+current+`" aria-current="page"`) || strings.Count(body, `aria-current="page"`) != 1 {
			t.Errorf("%s not current", path)
		}

		menu := between(body, `<nav class="shell-menu__links"`, `</nav>`)
		for _, destination := range []string{"/today", "/backlog", "/someday"} {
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
		{"status=doing", "status"}, {"q=a&q=b", "q"}, {"project=1&project=2", "project"}, {"person=1&person=2", "person"}, {"page=1&page=2", "page"},
		{"person=0", "person"}, {"project=-1", "project"}, {"project=1.2", "project"}, {"person=%2B1", "person"}, {"person=9223372036854775808", "person"},
		{"page=0", "page"}, {"page=", "page"}, {"page=abc", "page"}, {"page=9223372036854775807", "page"},
		{"q=%00", "q"}, {"q=" + strings.Repeat("x", 1001), "q"}, {"q=%xx", "query"}, {"%3Cscript%3E=1", "&lt;script&gt;"},
	} {
		for _, path := range []string{"/backlog", "/someday"} {
			a := s.get(path + "?" + tt.query)
			if a.status != 400 || !isHTML(a) || !strings.Contains(a.body, tt.field+":") || strings.Contains(a.body, "<script>") {
				t.Errorf("%s?%s: %d %s", path, tt.query, a.status, a.body)
			}
		}
	}
	for _, path := range []string{"/backlog", "/someday"} {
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
	second := s.get(secondURL)
	if len(rows(second.body)) != 5 || !strings.Contains(second.body, `value="Maybe &amp;"`) || !strings.Contains(second.body, `value="1" selected`) || strings.Contains(second.body, `name="page"`) {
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
	if strings.Count(body, "Option 34") != 2 || strings.Count(body, "<option ") != 72 || strings.Contains(body, "PRIVATE") {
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
		if a.status != 200 || rows(a.body)[associated.ID] == "" || !strings.Contains(a.body, `value="35" selected>Option 34 (deleted)`) {
			t.Errorf("deleted %s: %s", key, a.body)
		}
		a = s.get("/backlog?" + key + "=99999")
		if a.status != 200 || len(rows(a.body)) != 0 || !strings.Contains(a.body, `value="99999" selected>`) || !strings.Contains(a.body, "#99999") || !strings.Contains(a.body, ">Reset</a>") {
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
		for _, text := range []string{`class="work-filters"`, `class="work-paging"`, "Backlog", "Someday", "No matching issues", "blocks 51:", "31 found"} {
			if a.status != 200 || !strings.Contains(a.body, text) {
				t.Errorf("%s lacks %s (%d)", path, text, a.status)
			}
		}
		if strings.Count(a.body, "<main") != 1 || strings.Contains(a.body, `id="main-content"`) {
			t.Errorf("%s has nested landmarks or specimen skip targets", path)
		}
		if path != "/design/experiments/work-lists" {
			if strings.Count(a.body, `class="shell-menu"`) != 5 || !strings.Contains(a.body, `class="today today--wide"`) || !strings.Contains(a.body, `class="work-list work-list--wide"`) {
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
				s.serve(goneAfterList{Service: s.st, id: is.ID, purge: tt.purge})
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
