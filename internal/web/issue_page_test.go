package web

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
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
		for _, want := range []string{
			"<title>Draft the plan</title>",
			`<h1 class="issue-panel__heading" id="issue-heading">Draft the plan</h1>`,
			"Launch</dd>", "acme/repo#12", "Two\nlines", "Billing first.",
			fmt.Sprintf(`<a class="issue-panel__issue-link" href="/issues/%d">`, sub.ID),
		} {
			if !strings.Contains(a.body, want) {
				t.Errorf("the page lacks %q", want)
			}
		}
		if a.status != http.StatusOK || section == "" || strings.Contains(a.body, `aria-current="page"`) || strings.Contains(section, "issue-panel__close") || strings.Contains(section, "data-select") {
			t.Errorf("answered %d; a view is current, or the page has the panel's Close or selection:\n%s", a.status, section)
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
		if !strings.HasPrefix(back.body, `<section id="issue" class="issue-panel issue-page" tabindex="-1" autofocus`) || strings.Contains(back.body, "<html") ||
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
