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

// openPanel asks for the panel alone, as an issue link or Close does.
func (s *site) openPanel(path string) answer {
	s.t.Helper()
	r := httptest.NewRequest("GET", path, nil)
	r.Header.Set("HX-Request", "true")
	r.Header.Set("HX-Target", "issue-panel")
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
	var subs []store.Issue
	for i, status := range []*store.Status{&done, &dropped, nil} {
		sub := addWork(t, s, store.NewIssue{Title: fmt.Sprintf("Stage %d", i+1), ParentID: is.ID})
		if status != nil {
			must(s.st.UpdateIssue(ctx, sub.ID, store.IssuePatch{Status: status}))
		}
		subs = append(subs, sub)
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
		a := s.get(fmt.Sprintf("/backlog?issue=%d", is.ID))
		panel := issuePanelOf(a.body)
		for _, want := range []string{
			`<h2 class="issue-panel__heading" id="issue-panel-heading" tabindex="-1">Draft the migration plan</h2>`,
			`project-color--` + string(launch.Color) + `" aria-hidden="true"></span>Launch</dd>`,
			"<dd>review</dd>",
			`<dd class="issue-panel__value--waiting">Sam Lee</dd>`,
			`<dd class="issue-panel__value--alert">2026-10-25</dd>`,
			`href="https://github.com/acme/repo/pull/12" target="_blank" rel="noopener">acme/repo#12</a>`,
			"Rollback per stage.\nSign-off by Sam.",
			"Sub-issues, 2 of 3 closed",
			`issue-panel__issue--alert`, `<span class="issue-panel__relation">Blocked by</span>`,
			fmt.Sprintf(`href="/backlog?issue=%d"`, blocker.ID), `<span class="issue-panel__issue-title">Answer the pricing question</span>`,
			"Sam wants billing first.",
		} {
			if !strings.Contains(panel, want) {
				t.Errorf("the panel lacks %q:\n%s", want, panel)
			}
		}
		for _, sub := range subs {
			if !strings.Contains(panel, fmt.Sprintf(`href="/backlog?issue=%d"`, sub.ID)) {
				t.Errorf("sub-issue %d is not a link opening it", sub.ID)
			}
		}
		if strings.Contains(panel, "Settled question") {
			t.Errorf("a closed blocker is listed:\n%s", panel)
		}
		if a.status != http.StatusOK || !strings.Contains(panel, `<aside class="issue-panel" id="issue-panel" aria-labelledby="issue-panel-heading">`) {
			t.Errorf("answered %d, the panel not named by its heading: %.200s", a.status, panel)
		}
	})

	t.Run("What does not apply", func(t *testing.T) {
		panel := issuePanelOf(s.get(fmt.Sprintf("/backlog?issue=%d", bare.ID)).body)
		for _, want := range []string{
			`<dd class="issue-panel__none">No project</dd>`,
			`<dd class="issue-panel__none">No due date</dd>`,
			`<dd class="issue-panel__none">No labels</dd>`,
			`<p class="issue-panel__none">No notes</p>`,
		} {
			if !strings.Contains(panel, want) {
				t.Errorf("the panel lacks %q:\n%s", want, panel)
			}
		}
	})

	t.Run("Actions in the panel", func(t *testing.T) {
		path := fmt.Sprintf("/backlog?issue=%d", bare.ID)
		panel := issuePanelOf(s.get(path).body)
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
		back := s.hx("GET", path, nil)
		if _, listed := rows(back.body)[bare.ID]; listed || !strings.Contains(issuePanelOf(back.body), fmt.Sprintf(`action="/issues/%d/unpick"`, bare.ID)) {
			t.Errorf("the list or the panel kept the unpicked issue:\n%s", back.body)
		}
	})

	t.Run("Reading records no history", func(t *testing.T) {
		before := must(s.st.History(ctx, query.View{PerPage: query.EveryMatch})).Total
		s.get(fmt.Sprintf("/backlog?issue=%d", is.ID))
		s.openPanel(fmt.Sprintf("/backlog?issue=%d", is.ID))
		if after := must(s.st.History(ctx, query.View{PerPage: query.EveryMatch})).Total; after != before {
			t.Errorf("history went from %d to %d entries", before, after)
		}
	})
}

func TestOpeningAnIssue(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newSite(t)
	var last store.Issue
	for i := range 31 {
		last = addWork(t, s, store.NewIssue{Title: fmt.Sprintf("high %d", i), Priority: store.PriorityHigh})
	}
	picked := s.pick(store.NewIssue{Title: "picked"})

	t.Run("A row opens its issue", func(t *testing.T) {
		body := s.get("/backlog?priority=high&page=2").body
		row, ok := rows(body)[last.ID]
		if want := fmt.Sprintf(`<a class="issue__title" href="/backlog?issue=%d&amp;page=2&amp;priority=high"`, last.ID); !ok || !strings.Contains(row, want) {
			t.Errorf("row %d does not link %s:\n%s", last.ID, want, row)
		}
		opened := s.get(fmt.Sprintf("/backlog?issue=%d&page=2&priority=high", last.ID)).body
		if row := rows(opened)[last.ID]; !strings.HasPrefix(row, `issue--opened">`) || !strings.Contains(row, fmt.Sprintf(`<a class="issue__title" href="/backlog?issue=%d&amp;page=2&amp;priority=high" aria-current="true"`, last.ID)) {
			t.Errorf("the opened row is not marked:\n%s", row)
		}
	})

	t.Run("Close", func(t *testing.T) {
		body := s.get(fmt.Sprintf("/backlog?issue=%d&priority=high", last.ID)).body
		// Close hides the panel and returns without the issue, pushing that.
		panel := issuePanelOf(body)
		for _, want := range []string{`<form class="panel-toggle" method="post" action="/panel"`, `hx-push-url="true"`, `<input type="hidden" name="state" value="hide">`,
			`<input type="hidden" name="next" value="/backlog?priority=high">`, `<button class="issue-panel__close" type="submit"`} {
			if !strings.Contains(panel, want) {
				t.Errorf("Close lacks %s:\n%s", want, panel)
			}
		}
		issue := fmt.Sprintf("issue=%d", last.ID)
		for _, class := range []string{"filter-sub__value", "chip__remove", "view-header__reset", "display-chip", "display-menu__reverse", "switch"} {
			_, rest, _ := strings.Cut(body, `<a class="`+class)
			href, _, _ := strings.Cut(rest, ">")
			if !strings.Contains(href, issue) {
				t.Errorf("%s does not keep %s: %s", class, issue, href)
			}
		}
		if !strings.Contains(body, `<input type="hidden" name="issue" value="`+fmt.Sprint(last.ID)+`">`) {
			t.Errorf("the search does not keep %s", issue)
		}
	})

	t.Run("An issue that is not there", func(t *testing.T) {
		a := s.get("/today?issue=999")
		if _, ok := rows(a.body)[picked]; a.status != http.StatusOK || !ok || !strings.Contains(issuePanelOf(a.body), "Issue 999 was not found") {
			t.Errorf("answered %d:\n%s", a.status, a.body)
		}
		gone := addWork(t, s, store.NewIssue{Title: "gone", Notes: "SECRET"})
		if err := s.st.DeleteIssue(ctx, gone.ID); err != nil {
			t.Fatal(err)
		}
		panel := issuePanelOf(s.get(fmt.Sprintf("/backlog?issue=%d", gone.ID)).body)
		if !strings.Contains(panel, fmt.Sprintf("Issue %d is deleted", gone.ID)) || strings.Contains(panel, "SECRET") || strings.Contains(panel, "<dl") {
			t.Errorf("a deleted issue's panel:\n%s", panel)
		}
	})

	t.Run("Bad issue", func(t *testing.T) {
		for _, path := range []string{"/backlog?issue=abc", "/backlog?issue=7&issue=8", "/backlog?issue=0", "/today?issue=-1"} {
			if a := s.get(path); a.status != http.StatusBadRequest || !strings.Contains(a.body, "issue:") {
				t.Errorf("%s answered %d: %s", path, a.status, a.body)
			}
		}
	})

	t.Run("Not saved", func(t *testing.T) {
		s.choose(fmt.Sprintf("/backlog?issue=%d&priority=high", last.ID))
		if got := s.savedState("/backlog"); got != "priority=high" {
			t.Errorf("saved %q", got)
		}
	})
}

func TestPanelFragments(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	is := addWork(t, s, store.NewIssue{Title: "Draft the plan"})
	path := fmt.Sprintf("/backlog?issue=%d", is.ID)

	t.Run("The panel with the list out of band", func(t *testing.T) {
		full, part := s.get(path), s.openPanel(path)
		if part.status != full.status || part.header.Get("Content-Type") != full.header.Get("Content-Type") ||
			part.header.Get("Content-Security-Policy") != full.header.Get("Content-Security-Policy") {
			t.Errorf("answered %d %q, the page %d %q", part.status, part.header, full.status, full.header)
		}
		panel, rest, _ := strings.Cut(part.body, "</aside>")
		if !strings.HasPrefix(panel, `<aside class="issue-panel" id="issue-panel" aria-labelledby`) || strings.Contains(panel, "hx-swap-oob") ||
			!strings.Contains(panel, `tabindex="-1" autofocus>Draft the plan</h2>`) {
			t.Errorf("not the panel first, its heading taking focus:\n%s", part.body)
		}
		// The list and the header as the page draws them, out of band and
		// without focus, so their links name the opened issue.
		list, rest, _ := strings.Cut(rest, "</section>")
		if !strings.HasPrefix(list, `<section id="list" hx-swap-oob="true"`) || strings.Contains(list, "autofocus") ||
			!strings.Contains(full.body, strings.Replace(list, ` hx-swap-oob="true"`, "", 1)) || !strings.Contains(list, `<input type="hidden" name="next" value="`+html.EscapeString(path)+`">`) {
			t.Errorf("no out-of-band list the page has after the panel:\n%s", list)
		}
		header, rest, _ := strings.Cut(rest, `<p id="swap-status"`)
		if !strings.HasPrefix(header, `<div id="view-header" class="view-header" hx-swap-oob="true">`) || !strings.Contains(full.body, strings.Replace(header, ` hx-swap-oob="true"`, "", 1)) {
			t.Errorf("no out-of-band header the page has after the list:\n%s", header)
		}
		if want := fmt.Sprintf(` hx-swap-oob="innerHTML">Issue %d, Draft the plan</p>`, is.ID); rest != want {
			t.Errorf("after the header %q, want %q", rest, want)
		}
	})

	t.Run("Out of band in a list fragment", func(t *testing.T) {
		a := s.hx("GET", path, nil)
		_, rest, _ := strings.Cut(a.body, `<aside class="issue-panel" id="issue-panel" hx-swap-oob="true" aria-labelledby="issue-panel-heading"`)
		if !strings.Contains(rest, "Draft the plan") || strings.Contains(issuePanelOf(a.body), "autofocus") {
			t.Errorf("no out-of-band panel without focus:\n%s", a.body)
		}
	})

	t.Run("A change refreshes the panel", func(t *testing.T) {
		a := s.post(idPath(is.ID, "priority"), url.Values{"priority": {"urgent"}, "next": {path}})
		if a.status != http.StatusSeeOther || a.header.Get("Location") != path {
			t.Fatalf("answered %d to %q", a.status, a.header.Get("Location"))
		}
		back := s.hx("GET", path, nil)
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
	section := between(s.get("/design").body, `<h3 class="design__label">Issue panel</h3>`, `<h3 class="design__label">`)
	panels := strings.Split(section, `<aside class="issue-panel"`)[1:]
	if len(panels) != 2 || !strings.Contains(panels[0], "Sub-issues, 2 of 3 closed") || !strings.Contains(panels[1], `<p class="issue-panel__none">No notes</p>`) {
		t.Fatalf("not a full and an empty panel: %s", section)
	}
	for _, p := range panels {
		if strings.Contains(p, "<a ") || strings.Contains(p, "<form") || strings.Contains(p, "popover") || strings.Contains(p, `id="issue-panel"`) {
			t.Errorf("a design panel links, acts or takes the page's id: %s", p)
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
			return strings.Contains(rows(body)[id], fmt.Sprintf(`href="/backlog?issue=%d" aria-current="true"`, id))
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
		panel := issuePanelOf(s.get(fmt.Sprintf("/backlog?issue=%d", other.ID)).body)
		if !strings.HasPrefix(panel, `<aside class="issue-panel" id="issue-panel"`) || !strings.Contains(panel, ">Later</h2>") {
			t.Errorf("the chosen issue is not shown:\n%s", panel)
		}
		if v, _, _ := s.st.Preference(ctx, "panel"); v != "hidden" {
			t.Errorf("choosing an issue changed the preference to %q", v)
		}
	})

	t.Run("Shown again", func(t *testing.T) {
		if a := show("/backlog?priority=urgent"); a.status != http.StatusSeeOther || a.header.Get("Location") != "/backlog?priority=urgent" {
			t.Fatalf("answered %d to %q", a.status, a.header.Get("Location"))
		}
		if panel := issuePanelOf(s.get("/backlog").body); !strings.Contains(panel, ">First up</h2>") {
			t.Errorf("the panel did not come back:\n%s", panel)
		}
	})

	t.Run("Bad state", func(t *testing.T) {
		if a := s.post("/panel", url.Values{"state": {"maybe"}, "next": {"/backlog"}}); a.status != http.StatusBadRequest || !strings.Contains(a.body, "state:") {
			t.Errorf("answered %d: %s", a.status, a.body)
		}
	})
}
