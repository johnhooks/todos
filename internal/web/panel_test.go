package web

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"todos/internal/query"
	"todos/internal/store"
)

// selectFrom selects issue id on the view at path, as a row's title does:
// htmx's request for the issue's panel, made from the view's page and marked
// as a choice made there.
func (s *site) selectFrom(path string, id int64) answer {
	s.t.Helper()
	r := httptest.NewRequest("GET", fmt.Sprintf("/issues/%d/panel", id), nil)
	r.Header.Set("HX-Request", "true")
	r.Header.Set("HX-Current-URL", "http://127.0.0.1:8090"+path)
	r.Header.Set("Todos-View-Choice", "true")
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, r)
	return answer{status: w.Code, header: w.Header(), body: w.Body.String()}
}

// listWith asks for a view's list as htmx does while issue id is selected on
// the page.
func (s *site) listWith(path string, id int64) answer {
	s.t.Helper()
	r := httptest.NewRequest("GET", path, nil)
	r.Header.Set("HX-Request", "true")
	r.Header.Set("Todos-Issue", fmt.Sprint(id))
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, r)
	return answer{status: w.Code, header: w.Header(), body: w.Body.String()}
}

// issuePanelOf is the issue panel a page or fragment draws, with its text
// unescaped.
func issuePanelOf(body string) string {
	_, rest, ok := strings.Cut(body, `<aside class="issue-panel`)
	if !ok {
		return ""
	}
	panel, _, _ := strings.Cut(rest, "</aside>")
	return html.UnescapeString(`<aside class="issue-panel` + panel + "</aside>")
}

func TestIssuePanel(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newSite(t)
	sam := must(s.st.CreatePerson(ctx, store.NewPerson{Name: "Sam Lee"}))
	launch := must(s.st.CreateProject(ctx, store.NewProject{Name: "Launch"}))
	blocker := addWork(t, s, store.NewIssue{Title: "Answer the pricing question"})
	// The site's day is 2026-10-26, so a due date of the 25th is overdue.
	is := addWork(t, s, store.NewIssue{Title: "Draft the migration plan", ProjectID: &launch.ID, Labels: []string{"review"},
		WaitingOn: []int64{sam.ID}, DueOn: "2026-10-25", Notes: "Rollback per stage.\nSign-off by Sam."})
	must(s.st.AddLink(ctx, is.ID, "https://github.com/acme/repo/pull/12"))
	done, dropped := store.StatusDone, store.StatusDropped
	for i, status := range []*store.Status{&done, &dropped, nil} {
		sub := addWork(t, s, store.NewIssue{Title: fmt.Sprintf("Stage %d", i+1), ParentID: is.ID})
		if status != nil {
			must(s.st.UpdateIssue(ctx, sub.ID, store.IssuePatch{Status: status}))
		}
	}
	if err := s.st.AddRelation(ctx, blocker.ID, store.RelationBlocks, is.ID); err != nil {
		t.Fatal(err)
	}
	// A closed blocker no longer blocks.
	settled := addWork(t, s, store.NewIssue{Title: "Settled question"})
	if err := s.st.AddRelation(ctx, settled.ID, store.RelationBlocks, is.ID); err != nil {
		t.Fatal(err)
	}
	must(s.st.UpdateIssue(ctx, settled.ID, store.IssuePatch{Status: &done}))
	must(s.st.AddComment(ctx, is.ID, "Sam wants billing first."))
	bare := addWork(t, s, store.NewIssue{Title: "Renew the domain"})

	t.Run("Everything about an issue", func(t *testing.T) {
		a := s.selectFrom("/backlog", is.ID)
		panel := issuePanelOf(a.body)
		for _, want := range []string{
			`<h2 class="issue-panel__heading" id="issue-panel-heading" tabindex="-1" autofocus>Draft the migration plan</h2>`,
			fmt.Sprintf(`<a class="issue-panel__open" href="/issues/%d">Open</a>`, is.ID),
			`project-color--` + string(launch.Color) + `" aria-hidden="true"></span>Launch</dd>`,
			"<dd>review</dd>",
			`<dd class="issue-panel__value--waiting">Sam Lee</dd>`,
			`<dd class="issue-panel__value--alert">2026-10-25</dd>`,
			`href="https://github.com/acme/repo/pull/12" target="_blank" rel="noopener">acme/repo#12</a>`,
			`<h3 class="issue-panel__box-heading">Sub-issues</h3><p>2 of 3 closed</p>`,
			`issue-panel__issue--alert`, `<span class="issue-panel__relation">Blocked by</span>`,
			fmt.Sprintf(`href="/issues/%d" data-select="%d"`, blocker.ID, blocker.ID), `<span class="issue-panel__issue-title">Answer the pricing question</span>`,
			fmt.Sprintf(`<a class="issue-panel__more" href="/issues/%d">Notes and 1 comment</a>`, is.ID),
		} {
			if !strings.Contains(panel, want) {
				t.Errorf("the panel lacks %q:\n%s", want, panel)
			}
		}
		// The notes, the sub-issues' titles and the comment are the page's.
		for _, gone := range []string{"Rollback per stage.", "Stage 1", "Sam wants billing first."} {
			if strings.Contains(panel, gone) {
				t.Errorf("the panel holds %q", gone)
			}
		}
		if strings.Contains(panel, "Settled question") {
			t.Errorf("a closed blocker is listed:\n%s", panel)
		}
		if a.status != http.StatusOK || !strings.Contains(panel, fmt.Sprintf(`<aside class="issue-panel" id="issue-panel" aria-labelledby="issue-panel-heading" data-selected="%d">`, is.ID)) {
			t.Errorf("answered %d, the panel not named by its heading: %.200s", a.status, panel)
		}
	})

	t.Run("What does not apply", func(t *testing.T) {
		panel := issuePanelOf(s.selectFrom("/backlog", bare.ID).body)
		for _, want := range []string{
			`<dd class="issue-panel__none">No project</dd>`,
			`<dd class="issue-panel__none">No due date</dd>`,
			`<dd class="issue-panel__none">No labels</dd>`,
		} {
			if !strings.Contains(panel, want) {
				t.Errorf("the panel lacks %q:\n%s", want, panel)
			}
		}
		if strings.Contains(panel, "issue-panel__more") || strings.Contains(panel, "No notes") {
			t.Errorf("the panel says something about notes or comments:\n%s", panel)
		}
	})

	t.Run("Notes alone, comments alone", func(t *testing.T) {
		noted := addWork(t, s, store.NewIssue{Title: "noted", Notes: "a note"})
		discussed := addWork(t, s, store.NewIssue{Title: "discussed"})
		must(s.st.AddComment(ctx, discussed.ID, "one"))
		must(s.st.AddComment(ctx, discussed.ID, "two"))
		for id, want := range map[int64]string{noted.ID: ">Notes</a>", discussed.ID: ">2 comments</a>"} {
			if panel := issuePanelOf(s.selectFrom("/backlog", id).body); !strings.Contains(panel, want) {
				t.Errorf("issue %d's line lacks %s:\n%s", id, want, panel)
			}
		}
	})

	t.Run("Actions in the panel", func(t *testing.T) {
		path := "/backlog?priority=none"
		panel := issuePanelOf(s.selectFrom(path, bare.ID).body)
		for _, want := range []string{
			fmt.Sprintf(`id="priority-menu-%d-panel"`, bare.ID),
			fmt.Sprintf(`id="status-menu-%d-panel"`, bare.ID),
			fmt.Sprintf(`action="/issues/%d/pick"`, bare.ID),
			`<input type="hidden" name="next" value="` + path + `">`,
			fmt.Sprintf(`href="/issues/%d/context"`, bare.ID),
		} {
			if !strings.Contains(panel, want) {
				t.Errorf("the panel lacks %q:\n%s", want, panel)
			}
		}
		a := s.post(idPath(bare.ID, "pick"), url.Values{"next": {path}})
		if a.status != http.StatusSeeOther || a.header.Get("Location") != path {
			t.Fatalf("pick answered %d to %q", a.status, a.header.Get("Location"))
		}
		if d := must(s.st.GetIssue(ctx, bare.ID)); d.TodaySince != "2026-10-26" && d.TodaySince == "" {
			t.Errorf("not picked: %q", d.TodaySince)
		}
		back := s.listWith(path, bare.ID)
		if _, listed := rows(back.body)[bare.ID]; listed || !strings.Contains(issuePanelOf(back.body), fmt.Sprintf(`action="/issues/%d/unpick"`, bare.ID)) {
			t.Errorf("the list or the panel kept the unpicked issue:\n%s", back.body)
		}
	})

	t.Run("Reading records no history", func(t *testing.T) {
		before := must(s.st.History(ctx, query.View{PerPage: query.EveryMatch})).Total
		s.selectFrom("/backlog", is.ID)
		s.get("/backlog")
		if after := must(s.st.History(ctx, query.View{PerPage: query.EveryMatch})).Total; after != before {
			t.Errorf("history went from %d to %d entries", before, after)
		}
	})
}

func TestSelectingAnIssue(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newSite(t)
	var last store.Issue
	for i := range 31 {
		last = addWork(t, s, store.NewIssue{Title: fmt.Sprintf("high %d", i), Priority: store.PriorityHigh})
	}
	picked := s.pick(store.NewIssue{Title: "picked"})

	t.Run("A row's title", func(t *testing.T) {
		body := s.get("/backlog?priority=high&page=2").body
		row, ok := rows(body)[last.ID]
		for _, want := range []string{fmt.Sprintf(`<a class="issue__title" href="/issues/%d">`, last.ID), fmt.Sprintf(`<a class="issue__preview" href="/issues/%d"`, last.ID), fmt.Sprintf(`data-select="%d" hx-get="/issues/%d/panel"`, last.ID, last.ID)} {
			if !ok || !strings.Contains(row, want) {
				t.Errorf("row %d lacks %s:\n%s", last.ID, want, row)
			}
		}
		if strings.Contains(body, "?issue=") || strings.Contains(body, "&amp;issue=") {
			t.Error("a link names an issue as a parameter")
		}
	})

	t.Run("The panel's route", func(t *testing.T) {
		full, part := s.get("/backlog"), s.selectFrom("/backlog", last.ID)
		if part.status != http.StatusOK || part.header.Get("Content-Type") != full.header.Get("Content-Type") ||
			part.header.Get("Content-Security-Policy") != full.header.Get("Content-Security-Policy") {
			t.Errorf("answered %d %q", part.status, part.header)
		}
		panel, rest, _ := strings.Cut(part.body, "</aside>")
		if !strings.HasPrefix(panel, `<aside class="issue-panel" id="issue-panel"`) || strings.Contains(part.body, "<section") || strings.Contains(panel, "hx-swap-oob") {
			t.Errorf("not the panel alone:\n%s", part.body)
		}
		if want := fmt.Sprintf(`<p id="swap-status" hx-swap-oob="innerHTML">Issue %d, high 30</p>`, last.ID); rest != want {
			t.Errorf("after the panel %q, want %q", rest, want)
		}
	})

	t.Run("An issue that is not there", func(t *testing.T) {
		if a := s.hx("GET", "/issues/999/panel", nil); a.status != http.StatusOK || !strings.Contains(issuePanelOf(a.body), "Issue 999 was not found") {
			t.Errorf("answered %d:\n%s", a.status, a.body)
		}
		gone := addWork(t, s, store.NewIssue{Title: "gone", Notes: "SECRET"})
		if err := s.st.DeleteIssue(ctx, gone.ID); err != nil {
			t.Fatal(err)
		}
		panel := issuePanelOf(s.selectFrom("/backlog", gone.ID).body)
		if !strings.Contains(panel, fmt.Sprintf("Issue %d is deleted", gone.ID)) || strings.Contains(panel, "SECRET") || strings.Contains(panel, "<dl") {
			t.Errorf("a deleted issue's panel:\n%s", panel)
		}
		if a := s.get("/issues/abc/panel"); a.status != http.StatusBadRequest || !strings.Contains(a.body, "id:") {
			t.Errorf("a malformed id answered %d: %s", a.status, a.body)
		}
	})

	t.Run("Kept across a list request", func(t *testing.T) {
		a := s.listWith("/backlog?priority=high", last.ID)
		panel := issuePanelOf(a.body)
		if !strings.Contains(panel, `hx-swap-oob="true"`) || !strings.Contains(panel, ">high 30</h2>") || !strings.Contains(panel, fmt.Sprintf(`data-selected="%d"`, last.ID)) {
			t.Errorf("the list fragment's panel:\n%s", panel)
		}
		if row := rows(a.body)[picked]; row != "" {
			t.Error("Backlog lists a pick")
		}
		if a := s.listWith("/backlog", 0); strings.Contains(issuePanelOf(a.body), "data-selected") {
			t.Error("a malformed header selected an issue")
		}
	})

	t.Run("Remembered for the view", func(t *testing.T) {
		s.selectFrom("/backlog?priority=high", last.ID)
		if v, _, _ := s.st.Preference(ctx, "selected:/backlog"); v != fmt.Sprint(last.ID) {
			t.Errorf("Backlog remembers %q", v)
		}
		if v, _, _ := s.st.Preference(ctx, "selected:/today"); v != "" {
			t.Errorf("Today remembers %q", v)
		}
		body := s.get("/backlog?").body
		if panel := issuePanelOf(body); !strings.Contains(panel, ">high 30</h2>") || !strings.Contains(panel, "issue-panel--auto") {
			t.Errorf("a page load does not show the remembered issue:\n%s", panel)
		}
	})

	t.Run("Not remembered from elsewhere", func(t *testing.T) {
		before, _, _ := s.st.Preference(ctx, "selected:/backlog")
		for _, r := range []*http.Request{httptest.NewRequest("GET", fmt.Sprintf("/issues/%d/panel", picked), nil), httptest.NewRequest("GET", fmt.Sprintf("/issues/%d/panel", picked), nil)} {
			r.Header.Set("HX-Request", "true")
			r.Header.Set("HX-Current-URL", "http://127.0.0.1:8090/backlog")
			s.h.ServeHTTP(httptest.NewRecorder(), r)
		}
		if v, _, _ := s.st.Preference(ctx, "selected:/backlog"); v != before {
			t.Errorf("a request without Todos-View-Choice changed the selection to %q", v)
		}
	})

	t.Run("Back as it was left", func(t *testing.T) {
		left := addWork(t, s, store.NewIssue{Title: "left the list", Priority: store.PriorityUrgent})
		s.selectFrom("/backlog", left.ID)
		s.post(idPath(left.ID, "pick"), url.Values{"next": {"/backlog"}})
		body := s.get("/backlog?").body
		if panel := issuePanelOf(body); !strings.Contains(panel, ">left the list</h2>") {
			t.Errorf("the panel left the remembered issue:\n%s", panel)
		}
		if _, ok := rows(body)[left.ID]; ok || strings.Contains(body, `class="issue issue--opened"`) {
			t.Error("a row is marked for an issue not on the list")
		}
	})

	t.Run("A remembered issue that is gone", func(t *testing.T) {
		gone := addWork(t, s, store.NewIssue{Title: "soon gone"})
		s.selectFrom("/backlog", gone.ID)
		if err := s.st.DeleteIssue(ctx, gone.ID); err != nil {
			t.Fatal(err)
		}
		if panel := issuePanelOf(s.get("/backlog?").body); strings.Contains(panel, "soon gone") || strings.Contains(panel, "is deleted") || !strings.Contains(panel, "<h2") {
			t.Errorf("not the first issue:\n%s", panel)
		}
	})

	t.Run("The old parameter", func(t *testing.T) {
		if a := s.get(fmt.Sprintf("/backlog?issue=%d", last.ID)); a.status != http.StatusBadRequest || !strings.Contains(a.body, "issue:") {
			t.Errorf("answered %d: %s", a.status, a.body)
		}
	})
}

func TestPanelFragments(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	is := addWork(t, s, store.NewIssue{Title: "Draft the plan"})

	t.Run("A change refreshes the panel", func(t *testing.T) {
		a := s.post(idPath(is.ID, "priority"), url.Values{"priority": {"urgent"}, "next": {"/backlog"}})
		if a.status != http.StatusSeeOther || a.header.Get("Location") != "/backlog" {
			t.Fatalf("answered %d to %q", a.status, a.header.Get("Location"))
		}
		back := s.listWith("/backlog", is.ID)
		if !strings.Contains(rows(back.body)[is.ID], "priority--urgent") || !strings.Contains(issuePanelOf(back.body), "priority--urgent") {
			t.Errorf("the list and the panel do not both show urgent:\n%s", back.body)
		}
	})
}

func TestIssuePanelDesignExamples(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	if err := s.st.Close(); err != nil {
		t.Fatal(err)
	}
	body := s.get("/design").body
	section := between(body, `<h3 class="design__label">Issue panel</h3>`, `<h3 class="design__label">`)
	panels := strings.Split(section, `<aside class="issue-panel"`)[1:]
	if len(panels) != 2 || !strings.Contains(panels[0], "2 of 3 closed") || !strings.Contains(panels[0], `<span class="issue-panel__more">Notes and 1 comment</span>`) ||
		strings.Contains(panels[0], "Sam wants the billing stage first.") || strings.Contains(panels[1], "issue-panel__more") {
		t.Fatalf("not a full and an empty panel: %s", section)
	}
	page := between(body, `<h3 class="design__label">Issue page</h3>`, `<h3 class="design__label">`)
	if !strings.Contains(page, `<h1 class="issue-main__title"`) || !strings.Contains(page, "Sam wants the billing stage first.") || !strings.Contains(page, `issue-page__properties`) || strings.Contains(page, `id="issue"`) {
		t.Errorf("the design page's issue page: %s", page)
	}
	for _, p := range append(panels, page) {
		if strings.Contains(p, "<a ") || strings.Contains(p, "<form") || strings.Contains(p, "popover") || strings.Contains(p, `id="issue-panel"`) {
			t.Errorf("a design example links, acts or takes the page's id: %s", p)
		}
	}
}

func TestPanelToggle(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newSite(t)
	first := addWork(t, s, store.NewIssue{Title: "First up", Priority: store.PriorityUrgent})
	other := addWork(t, s, store.NewIssue{Title: "Later"})
	hide := func(next string) answer {
		t.Helper()
		return s.post("/panel", url.Values{"state": {"hide"}, "next": {next}})
	}
	show := func(next string) answer {
		t.Helper()
		return s.post("/panel", url.Values{"state": {"show"}, "next": {next}})
	}

	t.Run("The first issue by default", func(t *testing.T) {
		body := s.get("/backlog").body
		panel := issuePanelOf(body)
		if !strings.HasPrefix(panel, `<aside class="issue-panel issue-panel--auto" id="issue-panel"`) || !strings.Contains(panel, ">First up</h2>") {
			t.Errorf("not the first issue's panel, marked as the default:\n%s", panel)
		}
		marked := func(id int64) bool {
			return strings.Contains(rows(body)[id], fmt.Sprintf(`<a class="issue__preview" href="/issues/%d" title="Preview issue %d" aria-current="true"`, id, id))
		}
		if !marked(first.ID) || marked(other.ID) {
			t.Error("the first row is not the one marked")
		}
		if !strings.Contains(body, `<button class="tool tool--on" type="submit" title="Hide the issue panel">`) {
			t.Error("the header offers no hiding")
		}
	})

	t.Run("A list with nothing in it", func(t *testing.T) {
		if panel := issuePanelOf(s.get("/someday").body); !strings.Contains(panel, ">No issue to show</h2>") {
			t.Errorf("the empty list's panel:\n%s", panel)
		}
	})

	t.Run("Hidden on every view", func(t *testing.T) {
		before := must(s.st.History(ctx, query.View{PerPage: query.EveryMatch})).Total
		if a := hide("/backlog"); a.status != http.StatusSeeOther || a.header.Get("Location") != "/backlog" {
			t.Fatalf("answered %d to %q", a.status, a.header.Get("Location"))
		}
		for _, path := range []string{"/backlog", "/today", "/issues"} {
			body := s.get(path).body
			if !strings.Contains(body, `<aside class="issue-panel" id="issue-panel" hidden></aside>`) || !strings.Contains(body, `title="Show the issue panel"`) {
				t.Errorf("%s still shows the panel", path)
			}
		}
		if after := must(s.st.History(ctx, query.View{PerPage: query.EveryMatch})).Total; after != before {
			t.Errorf("hiding wrote history: %d to %d", before, after)
		}
	})

	t.Run("An issue chosen while hidden", func(t *testing.T) {
		panel := issuePanelOf(s.selectFrom("/backlog", other.ID).body)
		if !strings.HasPrefix(panel, `<aside class="issue-panel" id="issue-panel"`) || !strings.Contains(panel, ">Later</h2>") {
			t.Errorf("the chosen issue is not shown:\n%s", panel)
		}
		if panel := issuePanelOf(s.listWith("/backlog", other.ID).body); !strings.Contains(panel, ">Later</h2>") {
			t.Errorf("a list swap hid the chosen issue:\n%s", panel)
		}
		if body := s.get("/today").body; !strings.Contains(body, `<aside class="issue-panel" id="issue-panel" hidden></aside>`) {
			t.Error("a page load shows the panel while hidden")
		}
		if v, _, _ := s.st.Preference(ctx, "panel"); v != "hidden" {
			t.Errorf("choosing an issue changed the preference to %q", v)
		}
	})

	t.Run("Shown again", func(t *testing.T) {
		if a := show("/backlog?priority=urgent"); a.status != http.StatusSeeOther || a.header.Get("Location") != "/backlog?priority=urgent" {
			t.Fatalf("answered %d to %q", a.status, a.header.Get("Location"))
		}
		// Backlog remembers the issue chosen while hidden.
		if panel := issuePanelOf(s.get("/backlog").body); !strings.Contains(panel, ">Later</h2>") {
			t.Errorf("the panel did not come back on the remembered issue:\n%s", panel)
		}
	})

	t.Run("Close", func(t *testing.T) {
		panel := issuePanelOf(s.get("/backlog?priority=urgent").body)
		for _, want := range []string{`<form class="panel-toggle" method="post" action="/panel"`, `hx-push-url="false"`, `<input type="hidden" name="state" value="hide">`,
			`<input type="hidden" name="next" value="/backlog?priority=urgent">`, `<button class="issue-panel__close" type="submit"`} {
			if !strings.Contains(panel, want) {
				t.Errorf("Close lacks %s:\n%s", want, panel)
			}
		}
	})

	t.Run("Bad state", func(t *testing.T) {
		if a := s.post("/panel", url.Values{"state": {"maybe"}, "next": {"/backlog"}}); a.status != http.StatusBadRequest || !strings.Contains(a.body, "state:") {
			t.Errorf("answered %d: %s", a.status, a.body)
		}
	})
}
