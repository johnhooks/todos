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

func TestStatusRoute(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	history := func(t *testing.T, s *site) []store.Changeset {
		t.Helper()
		h, err := s.st.History(ctx, query.View{PerPage: query.EveryMatch})
		if err != nil {
			t.Fatal(err)
		}
		return h.Items
	}
	read := func(t *testing.T, s *site, id int64) store.IssueDetail {
		t.Helper()
		d, err := s.st.GetIssue(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}

	t.Run("Set a status", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "review"})
		a := s.post(idPath(is.ID, "status"), url.Values{"status": {"someday"}, "next": {"/backlog?q=review"}})
		if a.status != http.StatusSeeOther || a.header.Get("Location") != "/backlog?q=review" {
			t.Errorf("answered %d, Location %q", a.status, a.header.Get("Location"))
		}
		if d := read(t, s, is.ID); d.Status != store.StatusSomeday {
			t.Errorf("the status is %q", d.Status)
		}
		if h := history(t, s); h[len(h)-1].Via != "web" {
			t.Errorf("the last write has entry point %q, want web", h[len(h)-1].Via)
		}
	})

	t.Run("Doing picks the issue", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "start"})
		s.post(idPath(is.ID, "status"), url.Values{"status": {"doing"}})
		if d := read(t, s, is.ID); d.Status != store.StatusDoing || d.TodaySince == "" {
			t.Errorf("status %q, picked since %q", d.Status, d.TodaySince)
		}
	})

	t.Run("Done with a comment", func(t *testing.T) {
		s := newSite(t)
		id := s.pick(store.NewIssue{Title: "ship", Status: store.StatusDoing})
		before := len(history(t, s))
		s.post(idPath(id, "status"), url.Values{"status": {"done"}, "comment": {"Shipped in the release"}})
		d := read(t, s, id)
		if d.Status != store.StatusDone || d.TodaySince != "" {
			t.Errorf("status %q, picked since %q", d.Status, d.TodaySince)
		}
		if len(d.Comments) != 1 || d.Comments[0].Body != "Shipped in the release" {
			t.Errorf("comments %+v", d.Comments)
		}
		// One changeset holds the status change and the comment.
		h := history(t, s)
		if len(h) != before+1 {
			t.Fatalf("history grew from %d to %d changesets, want one more", before, len(h))
		}
		kinds := map[store.ChangeKind]bool{}
		for _, c := range h[len(h)-1].Changes {
			kinds[c.Kind] = true
		}
		if !kinds[store.IssueUpdated] || !kinds[store.CommentAdded] {
			t.Errorf("the changeset holds %v", kinds)
		}
	})

	t.Run("Done without a comment", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "drop me"})
		a := s.post(idPath(is.ID, "status"), url.Values{"status": {"dropped"}, "comment": {"  \n "}})
		if a.status != http.StatusSeeOther {
			t.Errorf("answered %d: %s", a.status, a.body)
		}
		if d := read(t, s, is.ID); d.Status != store.StatusDropped || len(d.Comments) != 0 {
			t.Errorf("status %q, comments %+v", d.Status, d.Comments)
		}
	})

	t.Run("The same status", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "steady"})
		revBefore, nBefore := read(t, s, is.ID).Revision, len(history(t, s))
		a := s.post(idPath(is.ID, "status"), url.Values{"status": {"open"}})
		if a.status != http.StatusSeeOther {
			t.Errorf("answered %d", a.status)
		}
		if rev, n := read(t, s, is.ID).Revision, len(history(t, s)); rev != revBefore || n != nBefore {
			t.Errorf("revision %d to %d, history %d to %d", revBefore, rev, nBefore, n)
		}
	})

	t.Run("A missing, repeated or unavailable status", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "keep"})
		revBefore := read(t, s, is.ID).Revision
		for name, form := range map[string]url.Values{
			"absent":     {"next": {"/today"}},
			"twice":      {"status": {"done", "done"}},
			"unknown":    {"status": {"blocked"}},
			"empty":      {"status": {""}},
			"other name": {"Status": {"done"}},
			"waiting":    {"status": {"waiting"}},
			"two notes":  {"status": {"done"}, "comment": {"a", "b"}},
		} {
			a := s.post(idPath(is.ID, "status"), form)
			want := "status: "
			if name == "two notes" {
				want = "comment: "
			}
			if a.status != http.StatusBadRequest || !isHTML(a) || !strings.Contains(a.body, want) {
				t.Errorf("%s answered %d: %s", name, a.status, a.body)
			}
			if name == "waiting" && !strings.Contains(a.body, "needs someone to wait on") {
				t.Errorf("waiting is not explained: %s", a.body)
			}
		}
		// The field is the body's: a status in the address is not one.
		if a := s.post(idPath(is.ID, "status")+"?status=done", nil); a.status != http.StatusBadRequest {
			t.Errorf("a status in the query answered %d", a.status)
		}
		if d := read(t, s, is.ID); d.Status != store.StatusOpen || d.Revision != revBefore {
			t.Errorf("the issue changed: status %q, revision %d to %d", d.Status, revBefore, d.Revision)
		}
	})

	t.Run("Someday clears a pick", func(t *testing.T) {
		s := newSite(t)
		id := s.pick(store.NewIssue{Title: "picked"})
		s.post(idPath(id, "status"), url.Values{"status": {"someday"}})
		if d := read(t, s, id); d.Status != store.StatusSomeday || d.TodaySince != "" {
			t.Errorf("status %q, picked since %q", d.Status, d.TodaySince)
		}
	})

	t.Run("The store refuses", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "keep"})
		revBefore := read(t, s, is.ID).Revision
		a := s.post(idPath(is.ID, "status"), url.Values{"status": {"done"}, "comment": {"bell\a"}})
		if a.status != http.StatusBadRequest || !strings.Contains(a.body, "comment: ") {
			t.Errorf("answered %d: %s", a.status, a.body)
		}
		if d := read(t, s, is.ID); d.Status != store.StatusOpen || d.Revision != revBefore {
			t.Errorf("the issue changed: status %q, revision %d to %d", d.Status, revBefore, d.Revision)
		}
	})

	t.Run("No such issue", func(t *testing.T) {
		s := newSite(t)
		form := url.Values{"status": {"done"}}
		if a := s.post("/issues/9999/status", form); !notFoundPage(a, "/issues/9999/status") {
			t.Errorf("unknown answered %d: %s", a.status, a.body)
		}
		gone := addWork(t, s, store.NewIssue{Title: "gone"})
		if err := s.st.DeleteIssue(ctx, gone.ID); err != nil {
			t.Fatal(err)
		}
		path := idPath(gone.ID, "status")
		if a := s.post(path, form); !notFoundPage(a, path) {
			t.Errorf("deleted answered %d: %s", a.status, a.body)
		}
		if a := s.post("/issues/abc/status", form); a.status != http.StatusBadRequest || !strings.Contains(a.body, "id: The issue id must be a positive whole number.") {
			t.Errorf("malformed answered %d: %s", a.status, a.body)
		}
	})
}

func TestConfirmRoute(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("Mark done", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "review the plan"})
		a := s.get(idPath(is.ID, "confirm") + "?status=done&next=/today")
		if a.status != http.StatusOK || !isHTML(a) || !strings.HasPrefix(a.body, `<dialog class="confirm"`) || !strings.HasSuffix(a.body, "</dialog>") ||
			strings.Count(a.body, "<dialog") != 1 || strings.Contains(a.body, "<html") || strings.Contains(a.body, " open") {
			t.Fatalf("answered %d: %s", a.status, a.body)
		}
		id := strconv.FormatInt(is.ID, 10)
		for _, want := range []string{
			`>Mark this issue done</h2>`,
			`Issue ` + id + `, &#34;review the plan&#34;, leaves every list.`,
			`<label class="confirm__label" for="confirm-comment">Comment, optional</label>`,
			`<form class="confirm__form" method="post" action="/issues/` + id + `/status"`,
			`<input type="hidden" name="status" value="done"> <input type="hidden" name="next" value="/today">`,
			`value="confirm">Mark done</button>`,
		} {
			if !strings.Contains(a.body, want) {
				t.Errorf("lacks %s:\n%s", want, a.body)
			}
		}
		if strings.Contains(a.body, `value="confirm" disabled`) {
			t.Errorf("the confirm is inert:\n%s", a.body)
		}
	})

	t.Run("Drop", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "stale"})
		a := s.get(idPath(is.ID, "confirm") + "?status=dropped")
		for _, want := range []string{`>Drop this issue</h2>`, `value="confirm">Drop</button>`, `name="status" value="dropped"`, `name="next" value="/today"`} {
			if !strings.Contains(a.body, want) {
				t.Errorf("lacks %s:\n%s", want, a.body)
			}
		}
	})

	t.Run("Next is a work page", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "away"})
		a := s.get(idPath(is.ID, "confirm") + "?status=done&next=https://example.com/")
		if !strings.Contains(a.body, `name="next" value="/today"`) {
			t.Errorf("an address elsewhere was kept:\n%s", a.body)
		}
	})

	t.Run("Title is text", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "<img src=x onerror=alert(1)>"})
		a := s.get(idPath(is.ID, "confirm") + "?status=done")
		if strings.Contains(a.body, "<img") || !strings.Contains(a.body, "&lt;img src=x onerror=alert(1)&gt;") {
			t.Errorf("the title is markup:\n%s", a.body)
		}
	})

	t.Run("Nothing is written", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "read only"})
		d, err := s.st.GetIssue(ctx, is.ID)
		if err != nil {
			t.Fatal(err)
		}
		h, err := s.st.History(ctx, query.View{PerPage: query.EveryMatch})
		if err != nil {
			t.Fatal(err)
		}
		s.get(idPath(is.ID, "confirm") + "?status=done")
		d2, err := s.st.GetIssue(ctx, is.ID)
		if err != nil {
			t.Fatal(err)
		}
		h2, err := s.st.History(ctx, query.View{PerPage: query.EveryMatch})
		if err != nil {
			t.Fatal(err)
		}
		if d2.Revision != d.Revision || len(h2.Items) != len(h.Items) {
			t.Errorf("revision %d to %d, history %d to %d", d.Revision, d2.Revision, len(h.Items), len(h2.Items))
		}
	})

	t.Run("A bad request", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "bad"})
		for name, path := range map[string]string{
			"absent":  idPath(is.ID, "confirm"),
			"open":    idPath(is.ID, "confirm") + "?status=open",
			"twice":   idPath(is.ID, "confirm") + "?status=done&status=done",
			"waiting": idPath(is.ID, "confirm") + "?status=waiting",
		} {
			if a := s.get(path); a.status != http.StatusBadRequest || !strings.Contains(a.body, "status: ") {
				t.Errorf("%s answered %d: %s", name, a.status, a.body)
			}
		}
		if a := s.get("/issues/9999/confirm?status=done"); !notFoundPage(a, "/issues/9999/confirm") {
			t.Errorf("unknown answered %d: %s", a.status, a.body)
		}
		gone := addWork(t, s, store.NewIssue{Title: "gone"})
		if err := s.st.DeleteIssue(context.Background(), gone.ID); err != nil {
			t.Fatal(err)
		}
		if a := s.get(idPath(gone.ID, "confirm") + "?status=done"); !notFoundPage(a, idPath(gone.ID, "confirm")) {
			t.Errorf("deleted answered %d: %s", a.status, a.body)
		}
		if a := s.get("/issues/abc/confirm?status=done"); a.status != http.StatusBadRequest || !strings.Contains(a.body, "id: The issue id must be a positive whole number.") {
			t.Errorf("malformed answered %d: %s", a.status, a.body)
		}
	})
}

func TestListPanelID(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.pick(store.NewIssue{Title: "picked"})
	addWork(t, s, store.NewIssue{Title: "plain"})
	for _, path := range []string{"/today", "/backlog", "/someday", "/issues"} {
		for name, a := range map[string]answer{"page": s.get(path), "fragment": s.hx("GET", path, nil)} {
			if strings.Count(a.body, `<section id="list" `) != 1 || strings.Count(a.body, "<section") != 1 {
				t.Errorf("%s %s: want one panel with id list", path, name)
			}
		}
	}
}

// The letter and menu are drawn into every live row; these read them from the
// pages.
func TestStatusMenus(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newSite(t)
	sam, err := s.st.CreatePerson(ctx, store.NewPerson{Name: "Sam Lee"})
	if err != nil {
		t.Fatal(err)
	}
	open := s.pick(store.NewIssue{Title: "menu open"})
	doing := s.pick(store.NewIssue{Title: "menu doing", Status: store.StatusDoing})
	waiting := s.pick(store.NewIssue{Title: "menu waiting", WaitingOn: []int64{sam.ID}})
	backlog := addWork(t, s, store.NewIssue{Title: "menu backlog"})
	someday := addWork(t, s, store.NewIssue{Title: "menu someday", Status: store.StatusSomeday})
	menu := regexp.MustCompile(`(?s)<div class="status-menu" popover.*?</ul>`)
	glyph := regexp.MustCompile(`<button class="status status--(\w+) status--button"[^>]*><svg class="icon icon--([\w-]+)"`)
	name := regexp.MustCompile(`<span class="status-menu__name">(\w+)</span>`)
	choiceGlyph := regexp.MustCompile(`<span class="status status--\w+"><svg class="icon icon--([\w-]+)"`)
	form := regexp.MustCompile(`<form[^>]*action="[^"]*/status"[^>]*>`)

	t.Run("A glyph on every row", func(t *testing.T) {
		for _, tt := range []struct {
			path  string
			id    int64
			kind  string
			glyph string
		}{
			{"/today", open, "open", "circle"},
			{"/today", doing, "doing", "circle-half"},
			{"/today", waiting, "waiting", "circle-pause"},
			{"/backlog?q=menu", backlog.ID, "open", "circle"},
			{"/someday", someday.ID, "someday", "circle-dashed"},
		} {
			row := rows(s.get(tt.path).body)[tt.id]
			m := glyph.FindStringSubmatch(row)
			if m == nil || m[1] != tt.kind || m[2] != tt.glyph {
				t.Errorf("%s %d: glyph %v, want %s %s:\n%s", tt.path, tt.id, m, tt.kind, tt.glyph, row)
				continue
			}
			id := strconv.FormatInt(tt.id, 10)
			if !strings.Contains(row, `popovertarget="status-menu-`+id+`"`) || !strings.Contains(row, `<div class="status-menu" popover id="status-menu-`+id+`">`) {
				t.Errorf("%s %d: no button for its menu:\n%s", tt.path, tt.id, row)
			}
			// Priority, id, status, then the preview and the title.
			at := func(s string) int { return strings.Index(row, s) }
			inOrder := at("priority--button") < at(`<span class="issue__id">`) && at(`<span class="issue__id">`) < at(`status--button`) &&
				at(`status--button`) < at(`<a class="issue__preview" href="/issues/`+id+`"`) && at(`<a class="issue__preview"`) < at(`<a class="issue__title" href="/issues/`+id+`">`)
			if !inOrder {
				t.Errorf("%s %d: the glyph is out of place:\n%s", tt.path, tt.id, row)
			}
		}
	})

	t.Run("The choices", func(t *testing.T) {
		for _, tt := range []struct {
			path string
			id   int64
		}{{"/today", open}, {"/today", waiting}, {"/backlog?q=menu", backlog.ID}, {"/someday", someday.ID}} {
			var got []string
			for _, m := range name.FindAllStringSubmatch(menu.FindString(rows(s.get(tt.path).body)[tt.id]), -1) {
				got = append(got, m[1])
			}
			if strings.Join(got, ",") != "Open,Doing,Someday,Done,Dropped" {
				t.Errorf("%s %d: the choices are %v", tt.path, tt.id, got)
			}
			var glyphs []string
			for _, m := range choiceGlyph.FindAllStringSubmatch(menu.FindString(rows(s.get(tt.path).body)[tt.id]), -1) {
				glyphs = append(glyphs, m[1])
			}
			if strings.Join(glyphs, ",") != "circle,circle-half,circle-dashed,circle-check,circle-x" {
				t.Errorf("%s %d: the choices' glyphs are %v", tt.path, tt.id, glyphs)
			}
		}
	})

	t.Run("The current choice is marked", func(t *testing.T) {
		for _, tt := range []struct {
			id   int64
			path string
			want int
		}{{doing, "/today", 1}, {someday.ID, "/someday", 1}, {waiting, "/today", 0}} {
			m := menu.FindString(rows(s.get(tt.path).body)[tt.id])
			if n := strings.Count(m, "aria-current"); n != tt.want {
				t.Errorf("%d: %d marked choices, want %d:\n%s", tt.id, n, tt.want, m)
			}
		}
		if m := menu.FindString(rows(s.get("/today").body)[doing]); !strings.Contains(m, `value="doing" aria-current="true"`) {
			t.Errorf("doing is not the marked choice:\n%s", m)
		}
		if strings.Contains(menu.FindString(rows(s.get("/today").body)[waiting]), "Waiting") {
			t.Error("a Waiting choice is offered")
		}
	})

	t.Run("Boosted like pick", func(t *testing.T) {
		want := []string{`hx-boost="true"`, `hx-target="closest section"`, `hx-swap="outerHTML"`, `hx-push-url="false"`, `hx-disabled-elt="find button"`, `hx-sync="closest section:replace"`, `class="issue__form"`}
		forms := form.FindAllString(rows(s.get("/backlog?q=menu").body)[backlog.ID], -1)
		if len(forms) != 3 {
			t.Fatalf("%d forms, want one each for open, doing and someday", len(forms))
		}
		for _, f := range forms {
			for _, w := range want {
				if !strings.Contains(f, w) {
					t.Errorf("the form lacks %s: %s", w, f)
				}
			}
		}
	})

	t.Run("Done and dropped open the dialog", func(t *testing.T) {
		row := rows(s.get("/backlog?q=menu").body)[backlog.ID]
		id := strconv.FormatInt(backlog.ID, 10)
		for _, st := range []string{"done", "dropped"} {
			want := `popovertargetaction="hide" hx-get="/issues/` + id + `/confirm?status=` + st + `&amp;next=`
			if !strings.Contains(row, want) {
				t.Errorf("no %s button loading the dialog:\n%s", st, row)
			}
		}
		if strings.Count(row, `hx-target="#modal" hx-swap="modal"`) != 2 {
			t.Errorf("the dialog buttons do not swap into the dock:\n%s", row)
		}
	})

	t.Run("Design page and experiments are inert", func(t *testing.T) {
		design := s.get("/design").body
		pages := map[string]string{"design": design}
		for _, e := range experiments {
			pages[e.Name] = s.get("/design/experiments/" + e.Name).body
		}
		for n, body := range pages {
			if strings.Contains(body, "status--button") || strings.Contains(body, `class="status-menu" popover`) {
				t.Errorf("%s draws a live status button or menu", n)
			}
			if strings.Contains(body, `action="/issues/`) && strings.Contains(body, "/status") {
				t.Errorf("%s draws a status form", n)
			}
		}
		static := regexp.MustCompile(`(?s)<div class="status-menu status-menu--static".*?</div>`).FindString(design)
		if static == "" || strings.Contains(static, "popover") || strings.Contains(static, "<form") ||
			strings.Count(static, "disabled") != 5 || strings.Count(static, `aria-current="true"`) != 1 {
			t.Errorf("the design page's menu:\n%s", static)
		}
	})
}

// A status change moves the row between lists, as a priority change reorders
// them: the next request for the list gives the panel the server wants shown.
func TestStatusSwapsTheList(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	is := addWork(t, s, store.NewIssue{Title: "move me"})
	path := idPath(is.ID, "status")

	if _, ok := rows(s.hx("GET", "/backlog", nil).body)[is.ID]; !ok {
		t.Fatal("setup: not in the backlog")
	}
	a := s.hx("POST", path, url.Values{"status": {"someday"}, "next": {"/backlog"}})
	if a.status != http.StatusSeeOther {
		t.Fatalf("answered %d", a.status)
	}
	backlog := s.hx("GET", "/backlog", nil).body
	if _, ok := rows(backlog)[is.ID]; ok || !strings.Contains(backlog, `id="list"`) {
		t.Errorf("the row is still in the backlog panel, or the panel has no id:\n%s", backlog)
	}
	if _, ok := rows(s.hx("GET", "/someday", nil).body)[is.ID]; !ok {
		t.Error("the row is not in the someday panel")
	}
}

func TestStatusStyle(t *testing.T) {
	t.Parallel()
	s := readSheet(t)
	rule := func(selector string) string {
		return regexp.MustCompile(`(?s)` + regexp.QuoteMeta(selector) + `\s*\{[^}]*\}`).FindString(s.rules)
	}

	t.Run("Colour reinforces the glyph", func(t *testing.T) {
		for sel, want := range map[string]string{
			".status":        "color: var(--color-muted)",
			".status--doing": "color: var(--color-doing)",
		} {
			if r := rule(sel); !strings.Contains(r, want) {
				t.Errorf("%s is %q, want %s", sel, r, want)
			}
		}
	})

	t.Run("Doing is a purple role", func(t *testing.T) {
		for name, scope := range map[string]string{"light": s.root, "dark": s.dark} {
			if v := properties(scope)["--color-doing"]; !strings.HasPrefix(v, "var(--lavender-") {
				t.Errorf("--color-doing in %s is %q, want a lavender primitive", name, v)
			}
		}
	})

	t.Run("Flat and never alert red", func(t *testing.T) {
		for _, sel := range []string{".status", ".status--doing", ".status--button", ".status-menu", ".status-menu__choice"} {
			r := rule(sel)
			if r == "" {
				t.Errorf("no rule for %s", sel)
			}
			for _, bad := range []string{"shadow", "gradient", "transition", "--color-alert", "--color-accent"} {
				if strings.Contains(r, bad) {
					t.Errorf("%s uses %s: %s", sel, bad, r)
				}
			}
		}
	})

	t.Run("The current choice is dashed", func(t *testing.T) {
		if r := rule(".status-menu__choice"); !strings.Contains(r, "border: var(--line) dashed transparent") || !strings.Contains(r, "min-height: var(--row-height)") {
			t.Errorf("the choice rule is %q", r)
		}
		if r := rule(".status-menu__choice[aria-current]"); !strings.Contains(r, "border-color: var(--color-line)") {
			t.Errorf("the current rule is %q", r)
		}
	})
}
