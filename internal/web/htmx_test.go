package web

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"todos/internal/store"
)

func TestHTMXScripts(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	src := regexp.MustCompile(`<script[^>]*\ssrc="([^"]*)"`)
	meta := regexp.MustCompile(`<meta name="htmx-config" content="([^"]*)"`)

	t.Run("Scripts on a page with rows", func(t *testing.T) {
		for _, path := range []string{"/today", "/backlog", "/someday", "/issues"} {
			body := s.get(path).body
			var got []string
			for _, m := range src.FindAllStringSubmatch(body, -1) {
				got = append(got, m[1])
			}
			if strings.Join(got, " ") != "/assets/htmx.min.js /assets/copy.js /assets/htmx-todos.js" {
				t.Errorf("%s loads %v", path, got)
			}
			if !strings.Contains(body, `<body hx-ext="todos">`) {
				t.Errorf("%s does not switch the extension on at the body", path)
			}
			m := meta.FindStringSubmatch(body)
			if m == nil {
				t.Fatalf("%s has no htmx-config", path)
			}
			var cfg map[string]any
			if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &cfg); err != nil {
				t.Fatalf("%s htmx-config: %v", path, err)
			}
			for k, want := range map[string]any{
				"allowEval": false, "allowScriptTags": false, "includeIndicatorStyles": false,
				"scrollIntoViewOnBoost": false, "historyRestoreAsHxRequest": false,
				"historyCacheSize": float64(0), "selfRequestsOnly": true, "timeout": float64(15000),
			} {
				if cfg[k] != want {
					t.Errorf("%s %s = %v, want %v", path, k, cfg[k], want)
				}
			}
			handling, _ := json.Marshal(cfg["responseHandling"])
			if !strings.Contains(string(handling), `"code":"[45]..","error":true,"swap":true`) {
				t.Errorf("%s does not swap 4xx and 5xx: %s", path, handling)
			}
		}
	})

	t.Run("The pinned release", func(t *testing.T) {
		a := s.get("/assets/htmx.min.js")
		if a.status != http.StatusOK || !strings.Contains(a.header.Get("Content-Type"), "javascript") {
			t.Fatalf("answered %d %q", a.status, a.header.Get("Content-Type"))
		}
		sum := sha256.Sum256([]byte(a.body))
		if got := hex.EncodeToString(sum[:]); got != htmxSHA256 {
			t.Errorf("served file hashes to %s, want htmx %s at %s", got, htmxVersion, htmxSHA256)
		}
	})

	t.Run("Pages without rows", func(t *testing.T) {
		for _, path := range []string{"/nowhere", "/design/experiments/shell"} {
			body := s.get(path).body
			if strings.Contains(body, "<script") || strings.Contains(body, "htmx-config") || strings.Contains(body, "hx-ext") {
				t.Errorf("%s loads a script", path)
			}
		}
	})
}

// hx sends the request htmx would: the same as a browser's, plus HX-Request.
func (s *site) hx(method, path string, form url.Values) answer {
	s.t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
	if form != nil {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	r.Header.Set("HX-Request", "true")
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, r)
	return answer{status: w.Code, header: w.Header(), body: w.Body.String()}
}

var panelFocus = regexp.MustCompile(`<section[^>]*autofocus`)

func TestListFragments(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	picked := s.pick(store.NewIssue{Title: "picked"})
	review := addWork(t, s, store.NewIssue{Title: "review the thing"})
	someday := addWork(t, s, store.NewIssue{Title: "someday thing", Status: store.StatusSomeday})

	t.Run("Panel only", func(t *testing.T) {
		for _, tt := range []struct{ path, said string }{
			{"/today", "Today, 1 picked"},
			{"/backlog?q=review", "Backlog, 1 found"},
			{"/someday", "Someday, 1 found"},
			{"/issues?q=review", "Issues, 1 found"},
		} {
			full, part := s.get(tt.path), s.hx("GET", tt.path, nil)
			if part.status != full.status || part.header.Get("Content-Type") != full.header.Get("Content-Type") ||
				part.header.Get("Content-Security-Policy") != full.header.Get("Content-Security-Policy") {
				t.Errorf("%s: answered %d %q, the page %d %q", tt.path, part.status, part.header, full.status, full.header)
			}
			panel, after, _ := strings.Cut(part.body, "</section>")
			panel += "</section>"
			if !strings.HasPrefix(panel, "<section ") || strings.Count(part.body, "<section") != 1 || strings.Contains(part.body, "<html") {
				t.Errorf("%s: not one section and its status: %s", tt.path, part.body)
			}
			// The panel is the page's own once it takes focus; the page must not.
			if !strings.Contains(full.body, strings.Replace(panel, " autofocus", "", 1)) || !strings.Contains(panel, ` tabindex="-1" autofocus>`) {
				t.Errorf("%s: the panel is not the page's own with autofocus", tt.path)
			}
			// The header and the issue panel's slot follow the panel out of
			// band, as the page draws them.
			header, rest, _ := strings.Cut(after, `<aside`)
			if !strings.HasPrefix(header, `<div id="view-header" class="view-header" hx-swap-oob="true">`) ||
				!strings.Contains(full.body, strings.Replace(header, ` hx-swap-oob="true"`, "", 1)) {
				t.Errorf("%s: no out-of-band header the page has after the panel: %q", tt.path, after)
			}
			slot, rest, _ := strings.Cut(`<aside`+rest, `<p id="swap-status"`)
			rest = `<p id="swap-status"` + rest
			if !strings.Contains(slot, `id="issue-panel" hx-swap-oob="true"`) || !strings.Contains(full.body, strings.Replace(slot, ` hx-swap-oob="true"`, "", 1)) {
				t.Errorf("%s: no out-of-band panel the page has after the header: %q", tt.path, slot)
			}
			if want := `<p id="swap-status" hx-swap-oob="innerHTML">` + tt.said + `</p>` + clearDock; rest != want {
				t.Errorf("%s: after the header %q, want %q", tt.path, rest, want)
			}
			// The notice's template holds a Close with autofocus; a panel must not.
			if panelFocus.MatchString(full.body) || strings.Contains(full.body, "hx-swap-oob") {
				t.Errorf("%s: the page itself asks for focus or a status update", tt.path)
			}
		}
		if a := s.hx("GET", "/backlog?q=review", nil); !strings.Contains(a.body, "review the thing") || strings.Contains(a.body, "someday thing") {
			t.Errorf("filter lost: %s", a.body)
		}
	})

	t.Run("Each list", func(t *testing.T) {
		for path, id := range map[string]int64{"/today": picked, "/backlog": review.ID, "/someday": someday.ID, "/issues": review.ID} {
			if _, ok := rows(s.hx("GET", path, nil).body)[id]; !ok {
				t.Errorf("%s panel holds no row %d", path, id)
			}
		}
	})

	t.Run("Without the header", func(t *testing.T) {
		if a := s.get("/backlog"); !strings.HasPrefix(a.body, "<!doctype html>") {
			t.Errorf("a plain request got %.40s", a.body)
		}
	})

	t.Run("Cached apart", func(t *testing.T) {
		for _, a := range []answer{s.get("/today"), s.hx("GET", "/today", nil), s.get("/nowhere"), s.hx("GET", "/nowhere", nil)} {
			if !strings.Contains(a.header.Get("Vary"), "HX-Request") || !strings.Contains(a.header.Get("Vary"), "HX-Target") {
				t.Errorf("answer %d carries Vary %q", a.status, a.header.Get("Vary"))
			}
		}
	})

	t.Run("Errors are sections", func(t *testing.T) {
		doing := addWork(t, s, store.NewIssue{Title: "working", Status: store.StatusDoing})
		for _, tt := range []struct {
			name   string
			a      answer
			status int
		}{
			{"unknown path", s.hx("GET", "/nowhere", nil), http.StatusNotFound},
			{"wrong method", s.hx("DELETE", "/today", nil), http.StatusMethodNotAllowed},
			{"unknown issue", s.hx("POST", "/issues/9999/pick", url.Values{}), http.StatusNotFound},
			{"malformed id", s.hx("POST", "/issues/abc/pick", url.Values{}), http.StatusBadRequest},
			{"refused pick", s.hx("POST", idPath(doing.ID, "unpick"), url.Values{"next": {"/today"}}), http.StatusBadRequest},
			{"bad filter", s.hx("GET", "/backlog?page=abc", nil), http.StatusBadRequest},
		} {
			full := s.get("/nowhere")
			if tt.a.status != tt.status || !strings.HasPrefix(tt.a.body, `<section class="problem" tabindex="-1" autofocus>`) || strings.Count(tt.a.body, "<section") != 1 ||
				strings.Contains(tt.a.body, "<!doctype") || !isHTML(tt.a) || tt.a.header.Get("Content-Security-Policy") != full.header.Get("Content-Security-Policy") {
				t.Errorf("%s: answered %d: %s", tt.name, tt.a.status, tt.a.body)
			}
			// The title is what the status region is told.
			title := regexp.MustCompile(`<h1 class="problem__heading">(.*?)</h1>`).FindStringSubmatch(tt.a.body)
			if title == nil || !strings.HasSuffix(tt.a.body, `</section><p id="swap-status" hx-swap-oob="innerHTML">`+title[1]+`</p>`+clearDock) {
				t.Errorf("%s: the status update is not the title: %s", tt.name, tt.a.body)
			}
			if panelFocus.MatchString(full.body) || strings.Contains(full.body, "hx-swap-oob") {
				t.Errorf("%s: the full error page asks for focus", tt.name)
			}
		}
	})
}

func TestBoostedForms(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	picked := s.pick(store.NewIssue{Title: "picked"})
	plain := addWork(t, s, store.NewIssue{Title: "plain"})
	form := regexp.MustCompile(`<form[^>]*action="/issues/\d+/(?:un)?pick"[^>]*>`)
	hxAttr := regexp.MustCompile(`\shx-[a-z-]+=`)

	t.Run("Boosted forms", func(t *testing.T) {
		want := []string{`hx-boost="true"`, `hx-target="closest section"`, `hx-swap="outerHTML"`, `hx-push-url="false"`, `hx-disabled-elt="find button"`, `hx-sync="closest section:replace"`}
		for _, tt := range []struct {
			path string
			id   int64
		}{{"/today", picked}, {"/backlog", plain.ID}} {
			f := form.FindString(rows(s.get(tt.path).body)[tt.id])
			for _, w := range want {
				if !strings.Contains(f, w) {
					t.Errorf("%s: the form lacks %s: %s", tt.path, w, f)
				}
			}
		}
	})

	t.Run("Filter and ordering links push their address", func(t *testing.T) {
		want := []string{`hx-boost="true"`, `hx-target="#list"`, `hx-swap="outerHTML"`, `hx-push-url="true"`, `hx-sync="#list:replace"`, `hx-headers="{&#34;Todos-View-Choice&#34;: &#34;true&#34;}"`}
		// An ordering, so the Display popover has its Reset too.
		body := s.get("/backlog?order=due&priority=high").body
		for _, class := range []string{"filter-sub__value", "chip__remove", "view-header__reset", "display-menu__reverse", "switch", "display-chip", "display-menu__reset"} {
			link := regexp.MustCompile(`<a class="` + class + `[ "][^>]*>`).FindString(body)
			for _, w := range want {
				if !strings.Contains(link, w) {
					t.Errorf("%s lacks %s: %s", class, w, link)
				}
			}
		}
	})

	t.Run("Issue links select without moving the address", func(t *testing.T) {
		// A child selected, so the panel links its parent.
		child := addWork(t, s, store.NewIssue{Title: "child", ParentID: plain.ID})
		body := s.get("/backlog").body + s.selectFrom("/backlog", child.ID).body
		for _, tt := range []struct {
			class string
			id    int64
		}{{"issue__preview", plain.ID}, {"issue-panel__issue-link", plain.ID}} {
			link := regexp.MustCompile(fmt.Sprintf(`<a class="%s" href="/issues/%d"[^>]*>`, tt.class, tt.id)).FindString(body)
			for _, w := range []string{fmt.Sprintf(`hx-get="/issues/%d/panel"`, tt.id), `hx-target="#issue-panel"`, `hx-swap="outerHTML"`, `hx-sync="#issue-panel:replace"`,
				`hx-headers="{&#34;Todos-View-Choice&#34;: &#34;true&#34;}"`, fmt.Sprintf(`data-select="%d"`, tt.id)} {
				if link == "" || !strings.Contains(link, w) || strings.Contains(link, "hx-push-url") || strings.Contains(link, "hx-boost") {
					t.Errorf("%s lacks %s, or moves the address: %s", tt.class, w, link)
				}
			}
		}
		// The title is a plain link to the issue's page.
		if title := regexp.MustCompile(fmt.Sprintf(`<a class="issue__title" href="/issues/%d"[^>]*>`, plain.ID)).FindString(body); title != fmt.Sprintf(`<a class="issue__title" href="/issues/%d">`, plain.ID) {
			t.Errorf("the title is not a plain link to the page: %s", title)
		}
		// The panel's actions swap the list by its id, as no section holds them.
		_, panel, _ := strings.Cut(body, `<aside class="issue-panel" id="issue-panel" aria-labelledby="issue-panel-heading" data-selected`)
		f := form.FindString(panel)
		for _, w := range []string{`hx-target="#list"`, `hx-sync="#list:replace"`} {
			if !strings.Contains(f, w) {
				t.Errorf("the panel's pick lacks %s: %s", w, f)
			}
		}
	})

	t.Run("Only opt-in forms", func(t *testing.T) {
		for _, path := range []string{"/today", "/backlog", "/someday", "/issues", "/design", fmt.Sprintf("/issues/%d", plain.ID)} {
			body := s.get(path).body
			for _, m := range hxAttr.FindAllStringIndex(body, -1) {
				start := strings.LastIndex(body[:m[0]], "<")
				tag := body[start:m[0]]
				confirmLoad := strings.HasPrefix(tag, `<button class="status-menu__choice"`)
				opener := path == "/design" && strings.HasPrefix(tag, `<button class="design__button"`)
				issueLink := strings.HasPrefix(tag, `<a class="issue__preview"`) || strings.HasPrefix(tag, `<a class="issue-panel__issue-link"`)
				filter := strings.HasPrefix(tag, `<a class="filter-sub__value"`) || strings.HasPrefix(tag, `<a class="chip__remove"`) || strings.HasPrefix(tag, `<a class="view-header__reset"`) || strings.HasPrefix(tag, `<a class="display-menu__reverse"`) || strings.HasPrefix(tag, `<a class="switch`) || strings.HasPrefix(tag, `<a class="display-chip`) || strings.HasPrefix(tag, `<a class="display-menu__reset"`)
				if allowed := strings.HasPrefix(tag, `<form class="issue__form"`) || strings.HasPrefix(tag, `<form class="panel-toggle"`) || tag == "<body" || opener || confirmLoad || filter || issueLink; !allowed {
					t.Errorf("%s: hx- attribute outside an issue form and the body: %s", path, tag)
				}
			}
		}
	})
}

// A boosted pick posts, follows the redirect and swaps what that list request
// returns; these run the two requests as htmx would.
func TestPickSwapsTheList(t *testing.T) {
	t.Parallel()

	t.Run("A row leaves a paged list", func(t *testing.T) {
		s := newSite(t)
		for i := range 31 {
			addWork(t, s, store.NewIssue{Title: fmt.Sprintf("item %02d", i)})
		}
		before := s.hx("GET", "/backlog", nil)
		if !strings.Contains(before.body, "31 found") {
			t.Fatalf("setup: %s", before.body)
		}
		var first int64
		for id := range rows(before.body) {
			first = id
		}
		post := s.hx("POST", idPath(first, "pick"), url.Values{"next": {"/backlog"}})
		if post.status != http.StatusSeeOther || post.header.Get("Location") != "/backlog" {
			t.Fatalf("answered %d to %q", post.status, post.header.Get("Location"))
		}
		after := s.hx("GET", post.header.Get("Location"), nil)
		if _, ok := rows(after.body)[first]; ok || !strings.Contains(after.body, "30 found") || len(rows(after.body)) != 30 {
			t.Errorf("the panel still holds %d or counts wrong: %d rows", first, len(rows(after.body)))
		}
		if strings.Contains(after.body, "<main") {
			t.Errorf("the swap is more than the panel")
		}
	})

	t.Run("The last row of the last page", func(t *testing.T) {
		s := newSite(t)
		for i := range 31 {
			addWork(t, s, store.NewIssue{Title: fmt.Sprintf("item %02d", i)})
		}
		var only int64
		for id := range rows(s.hx("GET", "/backlog?page=2", nil).body) {
			only = id
		}
		post := s.hx("POST", idPath(only, "pick"), url.Values{"next": {"/backlog?page=2"}})
		land := s.hx("GET", post.header.Get("Location"), nil)
		if land.status != http.StatusFound || land.header.Get("Location") != "/backlog?page=1" {
			t.Fatalf("page 2 answered %d to %q", land.status, land.header.Get("Location"))
		}
		panel := s.hx("GET", land.header.Get("Location"), nil)
		if len(rows(panel.body)) != 30 || !strings.Contains(panel.body, "30 found") {
			t.Errorf("the panel after the clamp: %d rows", len(rows(panel.body)))
		}
	})
}

func TestSwapMarkup(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	s.pick(store.NewIssue{Title: "picked"})
	addWork(t, s, store.NewIssue{Title: "plain"})
	panel := regexp.MustCompile(`<section id="list" class="(?:today|work-list)[^"]*" tabindex="-1">`)
	template := regexp.MustCompile(`(?s)<template id="notice-template">(.*?)</template>`)

	t.Run("A status region outside the panel", func(t *testing.T) {
		for _, path := range []string{"/today", "/backlog", "/someday", "/issues"} {
			a := s.get(path)
			region := strings.Index(a.body, `<p class="swap-status" id="swap-status" role="status"></p>`)
			section := strings.Index(a.body, "<section")
			if region < 0 || section < 0 || region > section || strings.Count(a.body, `class="swap-status"`) != 1 {
				t.Errorf("%s: region at %d, panel at %d", path, region, section)
			}
			if !panel.MatchString(a.body) {
				t.Errorf("%s: the panel cannot take focus", path)
			}
		}
	})

	t.Run("The dock is empty on a page", func(t *testing.T) {
		for _, path := range []string{"/today", "/backlog", "/someday", "/issues", "/design"} {
			body := s.get(path).body
			dock := strings.Index(body, `<div id="modal"></div>`)
			if strings.Count(body, `id="modal"`) != 1 || dock < 0 {
				t.Errorf("%s: want one empty dock", path)
				continue
			}
			// Outside every section, so a swapped panel does not take it.
			if open, shut := strings.Count(body[:dock], "<section"), strings.Count(body[:dock], "</section>"); open != shut {
				t.Errorf("%s: the dock is inside a section", path)
			}
		}
	})

	t.Run("The notice template is the component", func(t *testing.T) {
		m := template.FindStringSubmatch(s.get("/backlog").body)
		if m == nil {
			t.Fatal("no notice template")
		}
		want := renderNotice(t, noticeData{Retry: true})
		if m[1] != want {
			t.Errorf("template holds\n%s\nwant\n%s", m[1], want)
		}
		if d := s.get("/design").body; !strings.Contains(d, `<dialog class="notice"`) {
			t.Error("the design page draws no notice")
		}
	})

	t.Run("Pages without rows", func(t *testing.T) {
		for _, path := range []string{"/nowhere", "/design/experiments/notice"} {
			if body := s.get(path).body; strings.Contains(body, "notice-template") || strings.Contains(body, "swap-status") {
				t.Errorf("%s carries the swap parts", path)
			}
		}
	})
}

// clearDock is what ends every fragment, so a swapped panel takes a dialog
// away.
const clearDock = `<div id="modal" hx-swap-oob="true"></div>`

func TestExtensionServed(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	if a := s.get("/assets/htmx-todos.js"); a.status != http.StatusOK || !strings.Contains(a.header.Get("Content-Type"), "javascript") {
		t.Errorf("answered %d %q", a.status, a.header.Get("Content-Type"))
	}
	// The extension replaced it; a stale page asking for it must not get a script.
	if a := s.get("/assets/swap.js"); a.status != http.StatusNotFound {
		t.Errorf("the old script answered %d", a.status)
	}
}

func TestPanelsKeepTheirPlace(t *testing.T) {
	t.Parallel()
	rules := readSheet(t).rules
	// A swapped panel takes focus; without room above it the browser scrolls
	// the page to put its top at the window's.
	rule := regexp.MustCompile(`(?s)\.today,\s*\.work-list,\s*\.problem\s*\{[^}]*\}`).FindString(rules)
	if !strings.Contains(rule, "scroll-margin-top: var(--space-2)") {
		t.Errorf("the panels' rule is %q", rule)
	}
}
