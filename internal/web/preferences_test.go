package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"todos/internal/store"
)

// choose sends what a header control's boosted link sends: htmx's header and
// the mark that makes it a choice made on the page.
func (s *site) choose(path string) answer {
	s.t.Helper()
	r := httptest.NewRequest("GET", path, nil)
	r.Header.Set("HX-Request", "true")
	r.Header.Set("Todos-View-Choice", "true")
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, r)
	return answer{status: w.Code, header: w.Header(), body: w.Body.String()}
}

// savedState is the view's preference, or "" for none.
func (s *site) savedState(path string) string {
	s.t.Helper()
	v, _, err := s.st.Preference(context.Background(), "view:"+path)
	if err != nil {
		s.t.Fatal(err)
	}
	return v
}

func TestViewPreferences(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	addWork(t, s, store.NewIssue{Title: "high", Priority: store.PriorityHigh, Labels: []string{"review"}})
	set := func(path, state string) {
		t.Helper()
		if err := s.st.SetPreference(context.Background(), "view:"+path, state); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("What is saved", func(t *testing.T) {
		s.choose("/backlog?q=plan&page=2&priority=high&order=due")
		if got := s.savedState("/backlog"); got != "order=due&priority=high" {
			t.Errorf("saved %q", got)
		}
	})

	t.Run("A filter saves", func(t *testing.T) {
		set("/issues", "order=title")
		s.choose("/backlog?priority=high")
		if got := s.savedState("/backlog"); got != "priority=high" {
			t.Errorf("Backlog saved %q", got)
		}
		if got := s.savedState("/issues"); got != "order=title" {
			t.Errorf("Issues' saved state became %q", got)
		}
	})

	t.Run("Reset saves the defaults", func(t *testing.T) {
		set("/backlog", "priority=high")
		s.choose("/backlog")
		if got := s.savedState("/backlog"); got != "" {
			t.Errorf("saved %q after Reset", got)
		}
	})

	t.Run("A link saves nothing", func(t *testing.T) {
		set("/backlog", "priority=high")
		if a := s.get("/backlog?label=review"); a.status != http.StatusOK {
			t.Fatalf("answered %d", a.status)
		}
		if got := s.savedState("/backlog"); got != "priority=high" {
			t.Errorf("saved %q after a link", got)
		}
	})

	t.Run("An action saves nothing", func(t *testing.T) {
		set("/backlog", "priority=high")
		// What htmx sends when it follows an action's redirect back to the view:
		// its own header, without the mark a choice carries.
		s.hx("GET", "/backlog?label=review", nil)
		if got := s.savedState("/backlog"); got != "priority=high" {
			t.Errorf("saved %q after an action", got)
		}
	})

	t.Run("A refused request saves nothing", func(t *testing.T) {
		set("/backlog", "priority=high")
		if a := s.choose("/backlog?priority=soon"); a.status != http.StatusBadRequest {
			t.Fatalf("answered %d", a.status)
		}
		if got := s.savedState("/backlog"); got != "priority=high" {
			t.Errorf("saved %q after a refusal", got)
		}
	})

	t.Run("Back to the last state", func(t *testing.T) {
		set("/backlog", "order=due&priority=high")
		a := s.get("/backlog")
		if a.status != http.StatusFound || a.header.Get("Location") != "/backlog?order=due&priority=high" {
			t.Errorf("answered %d to %q", a.status, a.header.Get("Location"))
		}
		if a := s.get("/backlog?"); a.status != http.StatusOK {
			t.Errorf("an empty query is a link, answered %d", a.status)
		}
		set("/today", "order=due")
		if a := s.get("/today"); a.status != http.StatusFound || a.header.Get("Location") != "/today?order=due" {
			t.Errorf("Today answered %d to %q", a.status, a.header.Get("Location"))
		}
	})

	t.Run("Nothing saved", func(t *testing.T) {
		if a := s.get("/someday"); a.status != http.StatusOK {
			t.Errorf("answered %d", a.status)
		}
	})

	t.Run("A saved state that no longer reads", func(t *testing.T) {
		set("/backlog", "props=gone")
		if a := s.get("/backlog"); a.status != http.StatusOK {
			t.Errorf("answered %d to %q", a.status, a.header.Get("Location"))
		}
		if got := s.savedState("/backlog"); got != "" {
			t.Errorf("kept %q", got)
		}
	})
}
