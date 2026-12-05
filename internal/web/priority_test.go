package web

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"todos/internal/query"
	"todos/internal/store"
)

func TestPriorityRoute(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// state is the issue's priority and revision, and how many changesets the
	// store holds.
	state := func(t *testing.T, s *site, id int64) (store.Priority, int64, int) {
		t.Helper()
		d, err := s.st.GetIssue(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		h, err := s.st.History(ctx, query.View{PerPage: query.EveryMatch})
		if err != nil {
			t.Fatal(err)
		}
		return priorityKind(d.Priority), d.Revision, len(h.Items)
	}

	t.Run("Set a priority", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "review"})
		a := s.post(idPath(is.ID, "priority"), url.Values{"priority": {"high"}, "next": {"/backlog?q=review"}})
		if a.status != http.StatusSeeOther || a.header.Get("Location") != "/backlog?q=review" {
			t.Errorf("answered %d, Location %q", a.status, a.header.Get("Location"))
		}
		if p, _, _ := state(t, s, is.ID); p != store.PriorityHigh {
			t.Errorf("the priority is %q", p)
		}
		h, err := s.st.History(ctx, query.View{PerPage: query.EveryMatch})
		if err != nil {
			t.Fatal(err)
		}
		if got := h.Items[len(h.Items)-1]; got.Via != "web" {
			t.Errorf("the last write has entry point %q, want web", got.Via)
		}
	})

	t.Run("Back to none", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "demote", Priority: store.PriorityHigh})
		a := s.post(idPath(is.ID, "priority"), url.Values{"priority": {"none"}})
		if a.status != http.StatusSeeOther {
			t.Errorf("answered %d", a.status)
		}
		if p, _, _ := state(t, s, is.ID); p != store.PriorityNone {
			t.Errorf("the priority is %q", p)
		}
	})

	t.Run("The same priority", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "steady", Priority: store.PriorityHigh})
		_, revBefore, nBefore := state(t, s, is.ID)
		a := s.post(idPath(is.ID, "priority"), url.Values{"priority": {"high"}})
		if a.status != http.StatusSeeOther {
			t.Errorf("answered %d", a.status)
		}
		if _, rev, n := state(t, s, is.ID); rev != revBefore || n != nBefore {
			t.Errorf("revision %d to %d, history %d to %d", revBefore, rev, nBefore, n)
		}
	})

	t.Run("A missing or unknown priority", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "keep", Priority: store.PriorityMedium})
		_, revBefore, _ := state(t, s, is.ID)
		for name, form := range map[string]url.Values{
			"absent":     {"next": {"/today"}},
			"twice":      {"priority": {"urgent", "urgent"}},
			"unknown":    {"priority": {"critical"}},
			"empty":      {"priority": {""}},
			"other name": {"Priority": {"high"}},
		} {
			a := s.post(idPath(is.ID, "priority"), form)
			if a.status != http.StatusBadRequest || !isHTML(a) || !strings.Contains(a.body, "priority: ") {
				t.Errorf("%s answered %d: %s", name, a.status, a.body)
			}
		}
		// The field is the body's: a priority in the address is not one.
		if a := s.post(idPath(is.ID, "priority")+"?priority=urgent", nil); a.status != http.StatusBadRequest {
			t.Errorf("a priority in the query answered %d", a.status)
		}
		if p, rev, _ := state(t, s, is.ID); p != store.PriorityMedium || rev != revBefore {
			t.Errorf("the issue changed: priority %q, revision %d to %d", p, revBefore, rev)
		}
	})

	t.Run("No such issue", func(t *testing.T) {
		s := newSite(t)
		form := url.Values{"priority": {"high"}}
		if a := s.post("/issues/9999/priority", form); !notFoundPage(a, "/issues/9999/priority") {
			t.Errorf("unknown answered %d: %s", a.status, a.body)
		}
		gone := addWork(t, s, store.NewIssue{Title: "gone"})
		if err := s.st.DeleteIssue(ctx, gone.ID); err != nil {
			t.Fatal(err)
		}
		path := idPath(gone.ID, "priority")
		if a := s.post(path, form); !notFoundPage(a, path) {
			t.Errorf("deleted answered %d: %s", a.status, a.body)
		}
		if a := s.post("/issues/abc/priority", form); a.status != http.StatusBadRequest || !strings.Contains(a.body, "id: The issue id must be a positive whole number.") {
			t.Errorf("malformed answered %d: %s", a.status, a.body)
		}
	})
}

// The menus are drawn into every live row; these read them from the pages.
func TestPriorityMenus(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	byPriority := map[store.Priority]int64{}
	for _, p := range []store.Priority{store.PriorityUrgent, store.PriorityHigh, store.PriorityMedium, store.PriorityLow, store.PriorityNone} {
		byPriority[p] = s.pick(store.NewIssue{Title: "menu " + string(p), Priority: p})
	}
	backlog := addWork(t, s, store.NewIssue{Title: "menu backlog", Priority: store.PriorityLow})
	someday := addWork(t, s, store.NewIssue{Title: "menu someday", Priority: store.PriorityHigh, Status: store.StatusSomeday})
	menu := regexp.MustCompile(`(?s)<div class="priority-menu".*?</div>`)
	choice := regexp.MustCompile(`name="priority" value="(\w+)"`)
	name := regexp.MustCompile(`priority-menu__name">([^<]*)<`)
	form := regexp.MustCompile(`<form[^>]*action="[^"]*/priority"[^>]*>`)

	t.Run("A button on every row", func(t *testing.T) {
		for _, tt := range []struct {
			path string
			id   int64
			p    store.Priority
		}{{"/today", byPriority[store.PriorityUrgent], store.PriorityUrgent}, {"/backlog?q=menu", backlog.ID, store.PriorityLow}, {"/someday", someday.ID, store.PriorityHigh}} {
			row := rows(s.get(tt.path).body)[tt.id]
			id := strconv.FormatInt(tt.id, 10)
			for _, want := range []string{
				`popovertarget="priority-menu-` + id + `"`,
				`title="Priority: ` + string(tt.p) + `, change"`,
				`<div class="priority-menu" popover id="priority-menu-` + id + `">`,
				`action="/issues/` + id + `/priority"`,
				`<input type="hidden" name="next" value="` + tt.path + `">`,
			} {
				if !strings.Contains(row, want) {
					t.Errorf("%s: the row lacks %s:\n%s", tt.path, want, row)
				}
			}
			var got []string
			for _, m := range choice.FindAllStringSubmatch(row, -1) {
				got = append(got, m[1])
			}
			if strings.Join(got, " ") != "none urgent high medium low" {
				t.Errorf("%s: the choices are %v", tt.path, got)
			}
		}
	})

	t.Run("The current choice is marked", func(t *testing.T) {
		row := rows(s.get("/today").body)[byPriority[store.PriorityMedium]]
		if strings.Count(menu.FindString(row), "aria-current") != 1 || !strings.Contains(row, `value="medium" aria-current="true"`) {
			t.Errorf("row:\n%s", row)
		}
		var got []string
		for _, m := range name.FindAllStringSubmatch(menu.FindString(row), -1) {
			got = append(got, m[1])
		}
		if strings.Join(got, ",") != "No priority,Urgent,High,Medium,Low" {
			t.Errorf("the visible names are %v", got)
		}
		if none := rows(s.get("/today").body)[byPriority[store.PriorityNone]]; !strings.Contains(none, `value="none" aria-current="true"`) {
			t.Errorf("an issue with no priority has no marked choice:\n%s", none)
		}
	})

	t.Run("Boosted like pick", func(t *testing.T) {
		want := []string{`hx-boost="true"`, `hx-target="closest section"`, `hx-swap="outerHTML"`, `hx-push-url="false"`, `hx-disabled-elt="find button"`, `hx-sync="closest section:replace"`, `class="issue__form"`}
		forms := form.FindAllString(rows(s.get("/backlog?q=menu").body)[backlog.ID], -1)
		if len(forms) != 5 {
			t.Fatalf("%d forms", len(forms))
		}
		for _, f := range forms {
			for _, w := range want {
				if !strings.Contains(f, w) {
					t.Errorf("the form lacks %s: %s", w, f)
				}
			}
		}
	})

	t.Run("Design page and experiments are inert", func(t *testing.T) {
		design := s.get("/design").body
		page := map[string]string{"design": design}
		for _, e := range experiments {
			page[e.Name] = s.get("/design/experiments/" + e.Name).body
		}
		for n, body := range page {
			// The priority experiment's own buttons open its own popovers.
			if strings.Contains(body, "priority--button") || n != "priority" && strings.Contains(body, "popovertarget") {
				t.Errorf("%s draws a priority button", n)
			}
		}
		static := regexp.MustCompile(`(?s)<div class="priority-menu priority-menu--static".*?</div>`).FindString(design)
		if static == "" || strings.Contains(static, "popover") || strings.Contains(static, "<form") ||
			strings.Count(static, "disabled") != 5 || strings.Count(static, `aria-current="true"`) != 1 {
			t.Errorf("the design page's menu:\n%s", static)
		}
	})
}

// A priority change is a pick's kind of write: the next request for the list
// gives the panel the server wants shown.
func TestPrioritySwapsTheList(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	first := addWork(t, s, store.NewIssue{Title: "first", Priority: store.PriorityUrgent})
	second := addWork(t, s, store.NewIssue{Title: "second", Priority: store.PriorityHigh})
	third := addWork(t, s, store.NewIssue{Title: "third", Priority: store.PriorityMedium})
	at := func(body string, id int64) int {
		return strings.Index(body, `<span class="issue__id">`+strconv.FormatInt(id, 10)+`<`)
	}

	before := s.hx("GET", "/backlog", nil).body
	if at(before, first.ID) > at(before, second.ID) || at(before, second.ID) > at(before, third.ID) {
		t.Fatalf("setup:\n%s", before)
	}
	post := s.hx("POST", idPath(first.ID, "priority"), url.Values{"priority": {"low"}, "next": {"/backlog"}})
	if post.status != http.StatusSeeOther || post.header.Get("Location") != "/backlog" {
		t.Fatalf("answered %d to %q", post.status, post.header.Get("Location"))
	}
	after := s.hx("GET", post.header.Get("Location"), nil).body
	if at(after, second.ID) > at(after, third.ID) || at(after, third.ID) > at(after, first.ID) || !strings.Contains(after, "3 found") || strings.Contains(after, "<main") {
		t.Errorf("the panel after the change:\n%s", after)
	}
}

func TestPriorityMenuStyle(t *testing.T) {
	t.Parallel()
	s := readSheet(t)
	rule := func(selector string) string {
		return regexp.MustCompile(`(?s)` + regexp.QuoteMeta(selector) + `\s*\{[^}]*\}`).FindString(s.rules)
	}

	t.Run("The current choice is dashed", func(t *testing.T) {
		if r := rule(".priority-menu__choice"); !strings.Contains(r, "border: var(--line) dashed transparent") {
			t.Errorf("the choice rule is %q", r)
		}
		if r := rule(".priority-menu__choice[aria-current]"); !strings.Contains(r, "border-color: var(--color-line)") {
			t.Errorf("the current rule is %q", r)
		}
	})

	t.Run("Choices are easy to touch", func(t *testing.T) {
		if r := rule(".priority-menu__choice"); !strings.Contains(r, "min-height: var(--row-height)") {
			t.Errorf("the choice rule is %q", r)
		}
		height := properties(s.root)["--row-height"]
		if px, err := strconv.Atoi(strings.TrimSuffix(height, "px")); err != nil || px < 24 {
			t.Errorf("--row-height is %q, under 24px", height)
		}
	})

	t.Run("Anchored under its button", func(t *testing.T) {
		// Without it the implicit anchor does not resolve and the menu opens
		// in the window's corner.
		_, inner, _ := strings.Cut(s.rules, "@supports (top: anchor(bottom)) {")
		for _, want := range []string{"position-anchor: auto", "top: anchor(bottom)", "left: anchor(left)", "position-try-fallbacks: flip-block"} {
			if !strings.Contains(inner, want) {
				t.Errorf("the anchored rule lacks %s", want)
			}
		}
	})
}
