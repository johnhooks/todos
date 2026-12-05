package web

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"todos/internal/store"
)

var (
	titleText = regexp.MustCompile(`<span class="issue__title">([^<]*)</span>`)
	iconDecl  = regexp.MustCompile(`(?m)^templ icon\w+\(\)`)
)

// between is the part of s after start and before the next end.
func between(s, start, end string) string {
	_, rest, _ := strings.Cut(s, start)
	part, _, _ := strings.Cut(rest, end)
	return part
}

// level is one level's section of the design page.
func level(body, name string) string {
	return between(body, `<h2 class="design__title">`+name+`</h2>`, `<h2 class="design__title">`)
}

func TestDesignPage(t *testing.T) {
	t.Parallel()

	t.Run("Every colour", func(t *testing.T) {
		body := newSite(t).get("/design").body
		s := readSheet(t)
		n := 0
		for name := range properties(s.root) {
			role, ok := strings.CutPrefix(name, "--color-")
			if !ok {
				continue
			}
			n++
			rule := regexp.MustCompile(`\.design__swatch--` + role + ` \{\s*background: var\(--color-` + role + `\);\s*\}`)
			if !strings.Contains(body, `<span class="design__swatch design__swatch--`+role+`"></span>`) || !rule.MatchString(s.rules) {
				t.Errorf("%s has no swatch on the page or no swatch rule", name)
			}
		}
		if n == 0 {
			t.Error("found no colour roles in :root")
		}
		for _, c := range store.ProjectColors() {
			rule := regexp.MustCompile(`\.project-color--` + string(c) + ` \{\s*background: var\(--color-project-` + string(c) + `\);\s*\}`)
			if !rule.MatchString(s.rules) {
				t.Errorf("project colour %s has no rule", c)
			}
		}
	})

	t.Run("Every token", func(t *testing.T) {
		body := newSite(t).get("/design").body
		s := readSheet(t)
		root := properties(s.root)
		prims := primitives(root)
		n := 0
		for name, value := range root {
			if strings.HasPrefix(name, "--color-") || prims[name] != "" {
				continue
			}
			n++
			tok := strings.TrimPrefix(name, "--")
			rule := regexp.MustCompile(`\.design__sample--` + regexp.QuoteMeta(tok) + ` \{[^}]*var\(` + regexp.QuoteMeta(name) + `\)`)
			shown := `<span class="design__name">` + name + `: ` + html.EscapeString(value) + `</span>`
			if !strings.Contains(body, ` design__sample--`+tok+`"`) || !rule.MatchString(s.rules) || !strings.Contains(body, shown) {
				t.Errorf("%s has no sample on the page, no rule reading it, or a value other than %q", name, value)
			}
		}
		if n == 0 {
			t.Error("found no tokens in :root")
		}
	})

	t.Run("Every state on one page", func(t *testing.T) {
		a := newSite(t).get("/design")
		if a.status != http.StatusOK || !isHTML(a) {
			t.Fatalf("answered %d:\n%s", a.status, a.body)
		}
		atoms, molecules, organisms := level(a.body, "Atoms"), level(a.body, "Molecules"), level(a.body, "Organisms")
		// A priority draws an icon too, so icons are looked for in their own group.
		iconGroup := between(atoms, `<h3 class="design__label">Icons</h3>`, `<h3 `)
		colorGroup := between(atoms, `<h3 class="design__label">Project colour</h3>`, `</ul>`)
		menuGroup := between(molecules, `<h3 class="design__label">Priority menu</h3>`, `<h3 `)
		variations := between(molecules, `<ul class="design__rows">`, `<h2 `)
		bars := strings.Split(between(molecules, `<h3 class="design__label">Bar</h3>`, `<h3 `), `<header class="bar">`)[1:]
		panels := strings.Split(organisms, `<section class="today" tabindex="-1">`)
		if len(panels) != 4 || len(bars) != 2 {
			t.Fatalf("%d Today panels and %d bars:\n%s", len(panels)-1, len(bars), a.body)
		}
		got := rows(variations)
		for _, kind := range []string{"open", "doing", "waiting", "someday"} {
			if !strings.Contains(variations, `<span class="status status--`+kind+`">`) {
				t.Errorf("no row shows the %s glyph", kind)
			}
		}
		if !strings.Contains(between(molecules, `<h3 class="design__label">Status menu</h3>`, `<h3 `), `status-menu--static`) {
			t.Error("the status menu is not drawn")
		}

		digits := map[int]bool{}
		for id := range got {
			digits[len(strconv.FormatInt(id, 10))] = true
		}
		long := false
		for _, m := range titleText.FindAllStringSubmatch(variations, -1) {
			long = long || len(m[1]) > 120
		}
		noPriority := false
		for _, row := range got {
			noPriority = noPriority || strings.Contains(row, `class="priority priority--none" title="No priority"`)
		}
		bareBar, fullBar := false, false
		for _, b := range bars {
			b, _, _ = strings.Cut(b, "</header>")
			bareBar = bareBar || !strings.Contains(b, `class="display"`)
			fullBar = fullBar || strings.Contains(b, `<time class="display"`) && strings.Contains(b, `<p class="display">`)
		}
		detail := func(kind, text string) bool {
			class := "issue__detail"
			if kind != "" {
				class += " issue__detail--" + kind
			}
			return strings.Contains(variations, `<li class="`+class+`">`+text)
		}
		type check struct {
			state string
			ok    bool
		}
		checks := []check{
			{"display of a date", strings.Contains(atoms, `<time class="display" datetime="`+day.Format("2006-01-02")+`">`)},
			{"display of a count", strings.Contains(atoms, `<p class="display">`)},
			{"bar with a name alone", bareBar},
			{"bar with a date and a count", fullBar},
			{"priority menu with five choices and the current marked", strings.Count(menuGroup, "priority-menu__choice\"") == 5 && strings.Count(menuGroup, `aria-current="true"`) == 1},
			{"row with no priority", noPriority},
			{"ids of one, two and three digits", digits[1] && digits[2] && digits[3]},
			{"title that wraps", long},
			{"waiting with no one named", detail("waiting", "waiting</li>")},
			{"waiting on someone", detail("waiting", "waiting on ")},
			{"owed to someone", detail("", "owed to ")},
			{"due date", detail("", "due ")},
			{"overdue due date", detail("alert", "due ")},
			{"blocked by another issue", detail("alert", "blocked by ")},
			{"carried over", detail("", "picked "+day.AddDate(0, 0, -1).Format("2006-01-02")+"</li>")},
			{"doing since a time today", detail("", "doing since 09:12</li>")},
			{"doing since an earlier day", detail("", "doing since "+day.AddDate(0, 0, -1).Format("2006-01-02")+" 16:10</li>")},
			{"project with its colour", detail("", `<span class="project-color project-color--`)},
			{"labels", detail("", "labels ")},
			{"web link", strings.Contains(variations, `<a class="issue__link" href="`)},
			{"file link", strings.Contains(variations, `<span class="issue__link issue__link--file">`)},
			{"notes", strings.Contains(variations, `<details class="issue__notes">`)},
			{"Today panel with picks", len(rows(panels[1])) > 0 && !strings.Contains(panels[1], "issue-group__heading")},
			{"Today panel with picks doing and next", strings.Contains(panels[2], `<h2 class="issue-group__heading">Doing</h2>`) &&
				strings.Contains(panels[2], `<h2 class="issue-group__heading">Next</h2>`)},
			{"Today panel with nothing picked", strings.Contains(panels[3], `<p class="today__empty">Nothing is picked for today.</p>`)},
			{"error panel", strings.Contains(panels[3], `<section class="problem" tabindex="-1">`)},
			{"open notice", strings.Contains(panels[3], `<dialog class="notice"`) && strings.Contains(panels[3], " open")},
			{"open inert confirm", strings.Contains(panels[3], `<dialog class="confirm" aria-labelledby="confirm-example-title" aria-describedby="confirm-example-message" closedby="any" open>`) &&
				strings.Contains(panels[3], `<form class="confirm__form" method="dialog">`) && strings.Contains(panels[3], `value="confirm" disabled>`)},
			{"button that opens a confirm from the server", strings.Contains(organisms, `<button class="design__button" type="button" hx-get="/design/confirm" hx-target="#modal" hx-swap="modal">`)},
		}
		// The design page draws only the icons in icons, so an icon declared and
		// left out of it would go unchecked.
		if declared := iconDecl.FindAllString(string(must(os.ReadFile("atom_icons.templ"))), -1); len(icons) == 0 || len(declared) != len(icons) {
			t.Fatalf("%d icons in icons, %d declared in atom_icons.templ", len(icons), len(declared))
		}
		// Each group sits on the background it has in the pages.
		group := func(section, label string) string {
			return between(section, `<h3 class="design__label">`+label+`</h3>`, `<h3 `)
		}
		onStage := func(part, background string) bool {
			return strings.Contains(part, `<div class="design__stage design__stage--`+background+`">`)
		}
		checks = append(checks,
			check{"icons on the list's background", onStage(group(atoms, "Icons"), "view")},
			check{"priorities on the list's background", onStage(group(atoms, "Priority"), "view")},
			check{"displays on a panel's background", onStage(group(atoms, "Display"), "surface")},
			check{"project colours on the list's background", onStage(group(atoms, "Project colour"), "view")},
			check{"each bar on a panel's background", strings.Count(group(molecules, "Bar"), `<div class="design__stage design__stage--surface">`) == len(bars)},
			check{"rows on the list's background", onStage(group(molecules, "Row"), "view")},
			check{"panels on the frame", onStage(organisms, "frame")},
		)
		for _, c := range store.ProjectColors() {
			checks = append(checks, check{"project colour " + string(c), strings.Contains(colorGroup, `<span class="project-color project-color--`+string(c)+`"`)})
		}
		for name := range icons {
			checks = append(checks, check{"icon " + name, strings.Contains(iconGroup, `<svg class="icon icon--`+name+`" `)})
		}
		for _, p := range []store.Priority{store.PriorityUrgent, store.PriorityHigh, store.PriorityMedium, store.PriorityLow} {
			mark := `<span class="priority priority--` + string(p) + `"`
			checks = append(checks, check{string(p) + " priority", strings.Contains(atoms, mark)}, check{string(p) + " row", strings.Contains(variations, mark)})
		}
		for _, c := range checks {
			if !c.ok {
				t.Errorf("no %s on the page:\n%s", c.state, a.body)
			}
		}
	})

	t.Run("Nothing from the database", func(t *testing.T) {
		s := newSite(t)
		want := s.get("/design").body
		// Nothing is behind this service, so any call panics.
		s.serve(struct{ store.Service }{})
		if a := s.get("/design"); a.status != http.StatusOK || a.body != want {
			t.Errorf("answered %d:\n%s", a.status, a.body)
		}
	})

	t.Run("The confirm dialog from the server", func(t *testing.T) {
		s := newSite(t)
		check := func(a answer) {
			t.Helper()
			if a.status != http.StatusOK || !isHTML(a) || !strings.HasPrefix(a.body, `<dialog class="confirm"`) || !strings.HasSuffix(a.body, "</dialog>") ||
				strings.Count(a.body, "<dialog") != 1 || strings.Contains(a.body, "<html") || strings.Contains(a.body, " open") ||
				!strings.Contains(a.body, `value="confirm" disabled>`) || strings.Contains(a.body, "action=") || !strings.Contains(a.body, `method="dialog"`) {
				t.Errorf("answered %d:\n%s", a.status, a.body)
			}
		}
		a := s.get("/design/confirm")
		check(a)
		want := a.body
		// Nothing is behind this service, so any call panics.
		s.serve(struct{ store.Service }{})
		b := s.get("/design/confirm")
		check(b)
		if b.body != want {
			t.Errorf("differs over another database:\n%s", b.body)
		}
	})

	t.Run("Experiments listed and served", func(t *testing.T) {
		s := newSite(t)
		// An experiment made here, so the test needs none in the tree.
		h := New(s.st, s.st, func() time.Time { return day }).(*pages)
		h.experiments = []experiment{{
			Name:  "try-out",
			Title: "Try out",
			head:  templ.Raw("<style>.try { margin: 0; }</style>"),
			page: func(d designData) templ.Component {
				return templ.Join(templ.Raw(`<p class="try">`), priority(store.PriorityUrgent), templ.Raw(fmt.Sprintf(" %d made-up picks</p>", len(d.Picked.Issues))))
			},
		}}
		s.h = h
		listed := level(s.get("/design").body+`<h2 class="design__title">`, "Experiments")
		if !strings.Contains(listed, `<a class="design__link" href="/design/experiments/try-out">Try out</a>`) {
			t.Errorf("the experiment is not linked from the design page:\n%s", listed)
		}
		const want = "default-src 'none'; style-src 'self' 'unsafe-inline'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
		a := s.get("/design/experiments/try-out")
		if a.status != http.StatusOK || !isHTML(a) || a.header.Get("Content-Security-Policy") != want ||
			!strings.Contains(a.body, "<style>.try { margin: 0; }</style>") || !strings.Contains(a.body, `class="priority priority--urgent"`) ||
			!strings.Contains(a.body, "5 made-up picks") {
			t.Errorf("answered %d, policy %q:\n%s", a.status, a.header.Get("Content-Security-Policy"), a.body)
		}
	})

	t.Run("No experiments yet", func(t *testing.T) {
		s := newSite(t)
		h := New(s.st, s.st, func() time.Time { return day }).(*pages)
		h.experiments = nil
		s.h = h
		if listed := level(s.get("/design").body+`<h2 class="design__title">`, "Experiments"); !strings.Contains(listed, "None yet.") {
			t.Errorf("listed:\n%s", listed)
		}
	})

	t.Run("No such experiment", func(t *testing.T) {
		if a := newSite(t).get("/design/experiments/nothing"); !notFoundPage(a, "/design/experiments/nothing") {
			t.Errorf("answered %d:\n%s", a.status, a.body)
		}
	})
}
