package web

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"todos/internal/query"
	"todos/internal/store"
)

func TestIssuePage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newSite(t)
	launch := must(s.st.CreateProject(ctx, store.NewProject{Name: "Launch"}))
	is := addWork(t, s, store.NewIssue{Title: "Draft the plan", ProjectID: &launch.ID, Notes: "Two\nlines", Links: []string{"https://github.com/acme/repo/pull/12"}})
	sub := addWork(t, s, store.NewIssue{Title: "First stage", ParentID: is.ID})
	must(s.st.AddComment(ctx, is.ID, "Billing first."))
	page := fmt.Sprintf("/issues/%d", is.ID)

	t.Run("Everything on its page", func(t *testing.T) {
		before := must(s.st.History(ctx, query.View{PerPage: query.EveryMatch})).Total
		a := s.get(page)
		section := between(a.body, `<section id="issue"`, "</section>")
		header, rest, _ := strings.Cut(section, `<div class="issue-main">`)
		main, properties, _ := strings.Cut(rest, `<aside class="issue-panel issue-page__properties" aria-label="Properties">`)
		if !strings.Contains(a.body, "<title>Draft the plan</title>") {
			t.Error("the page is not titled by the issue")
		}
		// A header bar, a trail to the issue; the actions are the panel's alone.
		for _, want := range []string{
			`<a class="issue-page__crumb" href="/issues">Issues</a>`,
			fmt.Sprintf(`<a class="issue-page__crumb" href="/issues?project=%d">Launch</a>`, launch.ID),
			fmt.Sprintf(`aria-current="page"><span class="issue-page__id">%d</span>Draft the plan</span>`, is.ID),
		} {
			if !strings.Contains(header, want) {
				t.Errorf("the header lacks %q", want)
			}
		}
		if strings.Contains(header, "<form") || strings.Contains(header, "popover") {
			t.Error("the header repeats the actions")
		}
		// The links read under the notes, before the comments.
		if notes, links, comments := strings.Index(main, "Two"), strings.Index(main, "acme/repo#12"), strings.Index(main, "Billing first."); notes < 0 || links < notes || comments < links {
			t.Errorf("the main column's order: notes %d, links %d, comments %d", notes, links, comments)
		}
		for _, want := range []string{
			`<h1 class="issue-main__title" id="issue-heading">Draft the plan</h1>`, `<p class="issue-main__notes">Two` + "\n" + `lines</p>`, "Billing first.", "Sub-issues, 0 of 1 closed",
			fmt.Sprintf(`<a class="issue-panel__issue-link" href="/issues/%d">`, sub.ID),
		} {
			if !strings.Contains(main, want) {
				t.Errorf("the main column lacks %q", want)
			}
		}
		// The panel as beside a list, actions and all, but for the title.
		for _, want := range []string{"Launch</dd>", `class="issue-panel__actions"`, fmt.Sprintf(`id="priority-menu-%d-page"`, is.ID)} {
			if !strings.Contains(properties, want) {
				t.Errorf("the properties panel lacks %q", want)
			}
		}
		for _, gone := range []string{"Draft the plan", "issue-panel__more", "issue-panel__open", "issue-panel__close", "Two\nlines", "acme/repo#12"} {
			if strings.Contains(properties, gone) {
				t.Errorf("the properties panel holds %q", gone)
			}
		}
		if a.status != http.StatusOK || regexp.MustCompile(`<a class="shell-menu__link"[^>]*aria-current`).MatchString(a.body) || strings.Contains(section, "data-select") {
			t.Errorf("answered %d; a view is current, or the page selects:\n%s", a.status, section)
		}
		if after := must(s.st.History(ctx, query.View{PerPage: query.EveryMatch})).Total; after != before {
			t.Errorf("reading the page wrote history")
		}
	})

	t.Run("Unknown or deleted issue", func(t *testing.T) {
		gone := addWork(t, s, store.NewIssue{Title: "gone"})
		if err := s.st.DeleteIssue(ctx, gone.ID); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{"/issues/999", fmt.Sprintf("/issues/%d", gone.ID)} {
			if a := s.get(path); !notFoundPage(a, path) {
				t.Errorf("%s answered %d", path, a.status)
			}
		}
	})

	t.Run("Malformed id", func(t *testing.T) {
		if a := s.get("/issues/abc"); a.status != http.StatusBadRequest || !strings.Contains(a.body, "id:") {
			t.Errorf("answered %d: %s", a.status, a.body)
		}
	})

	t.Run("Picked from its page", func(t *testing.T) {
		body := s.get(page).body
		for _, want := range []string{fmt.Sprintf(`action="/issues/%d/pick" hx-boost="true" hx-target="#issue"`, is.ID), `hx-sync="#issue:replace"`,
			`<input type="hidden" name="next" value="` + page + `">`, fmt.Sprintf(`id="priority-menu-%d-page"`, is.ID)} {
			if !strings.Contains(body, want) {
				t.Errorf("the page's actions lack %s", want)
			}
		}
		if a := s.post(idPath(is.ID, "pick"), url.Values{"next": {page}}); a.status != http.StatusSeeOther || a.header.Get("Location") != page {
			t.Fatalf("answered %d to %q", a.status, a.header.Get("Location"))
		}
		back := s.hx("GET", page, nil)
		if !strings.HasPrefix(back.body, `<section id="issue" class="issue-page" tabindex="-1" autofocus`) || strings.Contains(back.body, "<html") ||
			!strings.Contains(back.body, fmt.Sprintf(`action="/issues/%d/unpick"`, is.ID)) || !strings.Contains(back.body, `<p id="swap-status" hx-swap-oob="innerHTML">`) {
			t.Errorf("the answer is not the page's issue, picked:\n%.400s", back.body)
		}
	})

	t.Run("Done from its page", func(t *testing.T) {
		dialog := s.get(fmt.Sprintf("/issues/%d/confirm?status=done&next=%s", is.ID, url.QueryEscape(page))).body
		if !strings.Contains(dialog, `hx-target="#issue"`) || !strings.Contains(dialog, `<input type="hidden" name="next" value="`+page+`">`) {
			t.Errorf("the confirm does not return to the page:\n%s", dialog)
		}
		if a := s.post(idPath(is.ID, "status"), url.Values{"status": {"done"}, "next": {page}}); a.header.Get("Location") != page {
			t.Errorf("answered Location %q", a.header.Get("Location"))
		}
		if body := s.get(page).body; !strings.Contains(body, "status--done") {
			t.Error("the page does not show it done")
		}
		if list := s.get(fmt.Sprintf("/issues/%d/confirm?status=done&next=/backlog", is.ID)).body; !strings.Contains(list, `hx-target="#list"`) {
			t.Error("a confirm from a list does not swap the list")
		}
	})

	t.Run("Without script", func(t *testing.T) {
		other := addWork(t, s, store.NewIssue{Title: "other"})
		if row := rows(s.get("/backlog").body)[other.ID]; !strings.Contains(row, fmt.Sprintf(`<a class="issue__title" href="/issues/%d"`, other.ID)) {
			t.Errorf("the title does not link the page:\n%s", row)
		}
	})
}
