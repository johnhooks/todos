package web

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"todos/internal/query"
	"todos/internal/store"
)

// post sends form as a browser's form post does.
func (s *site) post(path string, form url.Values) answer {
	s.t.Helper()
	r := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, r)
	return answer{status: w.Code, header: w.Header(), body: w.Body.String()}
}

func idPath(id int64, verb string) string { return "/issues/" + strconv.FormatInt(id, 10) + "/" + verb }

func TestPickActions(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// pickedSince reads the issue's pick day, and how many changesets the
	// store holds.
	state := func(t *testing.T, s *site, id int64) (string, int64, int) {
		t.Helper()
		d, err := s.st.GetIssue(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		h, err := s.st.History(ctx, query.View{PerPage: query.EveryMatch})
		if err != nil {
			t.Fatal(err)
		}
		return d.TodaySince, d.Revision, len(h.Items)
	}

	t.Run("Pick from the backlog", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "review"})
		a := s.post(idPath(is.ID, "pick"), url.Values{"next": {"/backlog?q=review"}})
		if a.status != http.StatusSeeOther || a.header.Get("Location") != "/backlog?q=review" {
			t.Errorf("answered %d, Location %q", a.status, a.header.Get("Location"))
		}
		if since, _, _ := state(t, s, is.ID); since == "" {
			t.Error("the issue is not picked")
		}
		h, err := s.st.History(ctx, query.View{PerPage: query.EveryMatch})
		if err != nil {
			t.Fatal(err)
		}
		if got := h.Items[len(h.Items)-1]; got.Via != "web" {
			t.Errorf("the last write has entry point %q, want web", got.Via)
		}
	})

	t.Run("An action returns to Issues", func(t *testing.T) {
		s := newSite(t)
		var last store.Issue
		for i := range 31 {
			last = addWork(t, s, store.NewIssue{Title: fmt.Sprintf("review %d", i)})
		}
		a := s.post(idPath(last.ID, "pick"), url.Values{"next": {"/issues?q=review&page=2"}})
		if a.status != http.StatusSeeOther || a.header.Get("Location") != "/issues?q=review&page=2" {
			t.Errorf("answered %d, Location %q", a.status, a.header.Get("Location"))
		}
		// A pick leaves the issue on Issues, so page 2 still exists.
		if b := s.get(a.header.Get("Location")); b.status != http.StatusOK || len(rows(b.body)) != 1 {
			t.Errorf("page 2 answered %d with %d rows", b.status, len(rows(b.body)))
		}
	})

	t.Run("Unpick from Today", func(t *testing.T) {
		s := newSite(t)
		id := s.pick(store.NewIssue{Title: "carry on"})
		a := s.post(idPath(id, "unpick"), url.Values{"next": {"/today"}})
		if a.status != http.StatusSeeOther || a.header.Get("Location") != "/today" {
			t.Errorf("answered %d, Location %q", a.status, a.header.Get("Location"))
		}
		if since, _, _ := state(t, s, id); since != "" {
			t.Errorf("the issue is still picked since %s", since)
		}
	})

	t.Run("Already in the wanted state", func(t *testing.T) {
		s := newSite(t)
		picked := s.pick(store.NewIssue{Title: "picked"})
		plain := addWork(t, s, store.NewIssue{Title: "plain"})
		sinceBefore, revBefore, nBefore := state(t, s, picked)
		_, plainRev, nAfterAdd := state(t, s, plain.ID)
		a, b := s.post(idPath(picked, "pick"), nil), s.post(idPath(plain.ID, "unpick"), nil)
		if a.status != http.StatusSeeOther || b.status != http.StatusSeeOther {
			t.Errorf("answered %d and %d", a.status, b.status)
		}
		since, rev, n := state(t, s, picked)
		_, plainRevAfter, nAfter := state(t, s, plain.ID)
		if since != sinceBefore || rev != revBefore || plainRevAfter != plainRev || n != nBefore || nAfter != nAfterAdd {
			t.Errorf("revisions %d to %d and %d to %d, history %d to %d", revBefore, rev, plainRev, plainRevAfter, nBefore, n)
		}
	})

	t.Run("Nowhere else to go", func(t *testing.T) {
		for _, next := range []string{"https://example.com/", "//example.com/", "/design", "", "/today?a=1\r\nX-Injected: 1", "/todayish", "/issuesx", "/issues/4/pick", "/backlog/../x"} {
			s := newSite(t)
			is := addWork(t, s, store.NewIssue{Title: "go home"})
			a := s.post(idPath(is.ID, "pick"), url.Values{"next": {next}})
			if a.status != http.StatusSeeOther || a.header.Get("Location") != "/today" {
				t.Errorf("next %q answered %d, Location %q", next, a.status, a.header.Get("Location"))
			}
		}
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "to issues"})
		if a := s.post(idPath(is.ID, "pick"), url.Values{"next": {"/issues?q=x"}}); a.header.Get("Location") != "/issues?q=x" {
			t.Errorf("next /issues?q=x answered Location %q", a.header.Get("Location"))
		}
		// Back to an issue page, but to no other route under /issues/.
		page := idPath(is.ID, "")[:len(idPath(is.ID, ""))-1]
		if a := s.post(idPath(is.ID, "unpick"), url.Values{"next": {page}}); a.header.Get("Location") != page {
			t.Errorf("next %s answered Location %q", page, a.header.Get("Location"))
		}
		for _, next := range []string{page + "/context", page + "?x=1", "/issues/0", "/issues/abc"} {
			if a := s.post(idPath(is.ID, "unpick"), url.Values{"next": {next}}); a.header.Get("Location") != "/today" {
				t.Errorf("next %s answered Location %q", next, a.header.Get("Location"))
			}
		}
		is = addWork(t, s, store.NewIssue{Title: "none given"})
		if a := s.post(idPath(is.ID, "pick"), nil); a.header.Get("Location") != "/today" {
			t.Errorf("no next answered Location %q", a.header.Get("Location"))
		}
	})

	t.Run("Refused by the store", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "working", Status: store.StatusDoing})
		_, revBefore, _ := state(t, s, is.ID)
		a := s.post(idPath(is.ID, "unpick"), url.Values{"next": {"/today"}})
		if a.status != http.StatusBadRequest || !isHTML(a) || !strings.Contains(a.body, "today: ") {
			t.Errorf("answered %d %q: %s", a.status, a.header.Get("Content-Type"), a.body)
		}
		if _, rev, _ := state(t, s, is.ID); rev != revBefore {
			t.Errorf("revision %d to %d", revBefore, rev)
		}
	})

	t.Run("Unknown or deleted issue", func(t *testing.T) {
		s := newSite(t)
		if a := s.post("/issues/9999/pick", nil); !notFoundPage(a, "/issues/9999/pick") {
			t.Errorf("unknown answered %d: %s", a.status, a.body)
		}
		gone := addWork(t, s, store.NewIssue{Title: "gone"})
		if err := s.st.DeleteIssue(ctx, gone.ID); err != nil {
			t.Fatal(err)
		}
		path := idPath(gone.ID, "unpick")
		if a := s.post(path, nil); !notFoundPage(a, path) {
			t.Errorf("deleted answered %d: %s", a.status, a.body)
		}
	})

	t.Run("Malformed id", func(t *testing.T) {
		a := newSite(t).post("/issues/abc/pick", nil)
		if a.status != http.StatusBadRequest || !isHTML(a) || !strings.Contains(a.body, "id: The issue id must be a positive whole number.") {
			t.Errorf("answered %d: %s", a.status, a.body)
		}
	})

	t.Run("Wrong method", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "get it"})
		_, revBefore, _ := state(t, s, is.ID)
		for _, m := range []string{"GET", "PUT", "DELETE"} {
			a := s.do(m, idPath(is.ID, "pick"))
			if a.status != http.StatusMethodNotAllowed || a.header.Get("Allow") != "POST" {
				t.Errorf("%s answered %d, Allow %q", m, a.status, a.header.Get("Allow"))
			}
		}
		if since, rev, _ := state(t, s, is.ID); since != "" || rev != revBefore {
			t.Errorf("the issue changed: picked since %q, revision %d to %d", since, revBefore, rev)
		}
	})
}

func TestPickActionsOnRows(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	open := addWork(t, s, store.NewIssue{Title: "to pick"})
	picked := s.pick(store.NewIssue{Title: "picked"})
	doing := s.pick(store.NewIssue{Title: "doing", Status: store.StatusDoing})
	someday := addWork(t, s, store.NewIssue{Title: "maybe", Status: store.StatusSomeday})
	// The boosting attributes are TestBoostedForms's; here a form is what it posts.
	unboosted := regexp.MustCompile(` hx-[a-z-]+="[^"]*"`)
	// The priority menu's forms are priority_test.go's.
	menu := regexp.MustCompile(`(?s)<div class="priority-menu".*?</div>`)
	rows := func(body string) map[int64]string {
		out := map[int64]string{}
		for id, row := range rows(body) {
			out[id] = unboosted.ReplaceAllString(menu.ReplaceAllString(row, ""), "")
		}
		return out
	}
	form := func(id int64, verb, next string) string {
		return `<form class="issue__form" method="post" action="/issues/` + strconv.FormatInt(id, 10) + `/` + verb + `"><input type="hidden" name="next" value="` + next + `">`
	}

	t.Run("Backlog rows pick", func(t *testing.T) {
		row := rows(s.get("/backlog?q=pick").body)[open.ID]
		if !strings.Contains(row, form(open.ID, "pick", "/backlog?q=pick")) || !strings.Contains(row, `title="Pick for today"`) ||
			!strings.Contains(row, `<span class="issue__action-name">Pick for today</span>`) || strings.Contains(row, "/unpick") {
			t.Errorf("row:\n%s", row)
		}
	})

	t.Run("Today rows unpick unless doing", func(t *testing.T) {
		got := rows(s.get("/today").body)
		if row := got[picked]; !strings.Contains(row, form(picked, "unpick", "/today")) || !strings.Contains(row, `title="Unpick"`) || strings.Contains(row, "/pick\"") {
			t.Errorf("picked row:\n%s", row)
		}
		if row := got[doing]; row == "" || strings.Contains(row, "/pick\"") || strings.Contains(row, "/unpick\"") {
			t.Errorf("doing row:\n%s", row)
		}
	})

	t.Run("Someday rows offer neither", func(t *testing.T) {
		row := rows(s.get("/someday").body)[someday.ID]
		if row == "" || strings.Contains(row, "/pick\"") || strings.Contains(row, "/unpick\"") || strings.Contains(row, "Pick for today") {
			t.Errorf("row:\n%s", row)
		}
	})

	t.Run("Actions follow each issue's state", func(t *testing.T) {
		got := rows(s.get("/issues").body)
		if row := got[open.ID]; !strings.Contains(row, form(open.ID, "pick", "/issues")) || strings.Contains(row, "/unpick") {
			t.Errorf("open row:\n%s", row)
		}
		if row := got[picked]; !strings.Contains(row, form(picked, "unpick", "/issues")) || strings.Contains(row, "/pick\"") {
			t.Errorf("picked row:\n%s", row)
		}
		for _, id := range []int64{doing, someday.ID} {
			if row := got[id]; row == "" || strings.Contains(row, "/pick\"") || strings.Contains(row, "/unpick\"") {
				t.Errorf("row %d:\n%s", id, row)
			}
		}
		for id, row := range got {
			if !strings.Contains(row, "priority--button") || !strings.Contains(row, "status--button") {
				t.Errorf("row %d lacks its priority button or status menu:\n%s", id, row)
			}
		}
	})

	t.Run("Design page is inert", func(t *testing.T) {
		design := s.get("/design").body
		experiment := s.get("/design/experiments/shell").body
		for name, body := range map[string]string{"design": design, "experiment": experiment} {
			// The page's own filters are GET forms; only a post could write.
			if strings.Contains(body, `method="post"`) {
				t.Errorf("%s holds a form that posts", name)
			}
		}
		if !strings.Contains(design, `title="Pick for today" disabled`) || !strings.Contains(design, `title="Unpick" disabled`) {
			t.Error("the design page draws no disabled pick and unpick buttons")
		}
	})
}
