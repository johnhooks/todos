package web

import (
	"context"
	"html"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"todos/internal/store"
)

// defaultsBut is Backlog's default properties with word taken out, in order.
func defaultsBut(word string) string {
	at, _ := viewAt("/backlog")
	return strings.Join(slices.DeleteFunc(defaultProps(at), func(w string) bool { return w == word }), ",")
}

// chipLinks is a page's Display properties chips by name, each with its link
// and its spoken state.
func chipLinks(body string) map[string][2]string {
	out := map[string][2]string{}
	chip := regexp.MustCompile(`(?s)<(?:a|span) class="display-chip[^"]*"(?: href="([^"]*)")?[^>]*>([^<]*)<span class="tool__name">\s*([^<]*?)\s*</span>`)
	for _, m := range chip.FindAllStringSubmatch(body, -1) {
		out[strings.TrimSpace(m[2])] = [2]string{html.UnescapeString(m[1]), m[3]}
	}
	return out
}

func TestDisplayProperties(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	ctx := context.Background()
	due := addWork(t, s, store.NewIssue{Title: "due", DueOn: "2026-12-10", Labels: []string{"review"}})
	parent := addWork(t, s, store.NewIssue{Title: "parent"})
	for i, status := range []store.Status{store.StatusDone, store.StatusDropped, store.StatusOpen} {
		addWork(t, s, store.NewIssue{Title: "child " + string(rune('a'+i)), ParentID: parent.ID, Status: status})
	}
	s.raw("UPDATE issues SET created_at = ? WHERE id = ?", "2026-11-02T10:00:00Z", parent.ID)
	if _, err := s.st.AddComment(ctx, parent.ID, "a thought"); err != nil {
		t.Fatal(err)
	}

	t.Run("A property turned off", func(t *testing.T) {
		body := s.get("/backlog?props=" + defaultsBut("due")).body
		if row := rows(body)[due.ID]; row == "" || strings.Contains(row, "due 2026-12-10") || !strings.Contains(row, "labels review") {
			t.Errorf("row: %s", row)
		}
		if c := chipLinks(body)["Due date"]; c[1] != ", hidden" {
			t.Errorf("Due date chip %v", c)
		}
	})

	t.Run("A property turned on", func(t *testing.T) {
		at, _ := viewAt("/issues")
		row := rows(s.get("/issues?props=" + strings.Join(append(defaultProps(at), "subissues", "created", "comments"), ",")).body)[parent.ID]
		for _, want := range []string{"sub-issues 2/3", "created 2026-11-02", "1 comment"} {
			if !strings.Contains(row, want) {
				t.Errorf("row lacks %q: %s", want, row)
			}
		}
	})

	t.Run("Parts turned off", func(t *testing.T) {
		// rows finds a row by its id, so the id stays on here.
		row := rows(s.get("/backlog?props=id,due").body)[due.ID]
		if strings.Contains(row, `class="priority`) || strings.Contains(row, `class="status`) || strings.Contains(row, "labels review") || !strings.Contains(row, "due 2026-12-10") {
			t.Errorf("row: %s", row)
		}
		if strings.Contains(s.get("/backlog?props=due").body, `<span class="issue__id">`) {
			t.Error("an id is shown with ID off")
		}
	})

	t.Run("Defaults draw rows as before", func(t *testing.T) {
		chips := chipLinks(s.get("/issues").body)
		for _, name := range []string{"Created", "Updated", "Closed", "Source", "Snoozed until", "Sub-issues", "Comments"} {
			if chips[name][1] != ", hidden" {
				t.Errorf("%s chip %v", name, chips[name])
			}
		}
		if row := rows(s.get("/backlog").body)[parent.ID]; strings.Contains(row, "sub-issues") || strings.Contains(row, "created") {
			t.Errorf("a default row shows a new detail: %s", row)
		}
	})

	t.Run("Closed only on Issues", func(t *testing.T) {
		if _, ok := chipLinks(s.get("/issues").body)["Closed"]; !ok {
			t.Error("Issues offers no Closed chip")
		}
		if _, ok := chipLinks(s.get("/backlog").body)["Closed"]; ok {
			t.Error("Backlog offers a Closed chip")
		}
	})

	t.Run("A chip's link", func(t *testing.T) {
		for range 31 {
			addWork(t, s, store.NewIssue{Title: "high", Priority: store.PriorityHigh})
		}
		chips := chipLinks(s.get("/backlog?priority=high&page=2").body)
		if c := chips["Labels"]; c[1] != ", shown" || c[0] != "/backlog?priority=high&props="+defaultsBut("labels") {
			t.Errorf("Labels chip %v", c)
		}
		at, _ := viewAt("/backlog")
		withCreated := slices.Insert(defaultProps(at), slices.Index(defaultProps(at), "notes")+1, "created")
		if c := chips["Created"]; c[0] != "/backlog?priority=high&props="+strings.Join(withCreated, ",") {
			t.Errorf("Created chip %v", c)
		}
	})

	t.Run("Back to the defaults", func(t *testing.T) {
		if c := chipLinks(s.get("/backlog?props=" + defaultsBut("labels")).body)["Labels"]; c[0] != "/backlog" {
			t.Errorf("Labels chip %v", c)
		}
		if c := chipLinks(s.get("/backlog?props=id").body)["ID"]; c[0] != "/backlog?props=none" {
			t.Errorf("the last chip off links %v", c)
		}
	})

	t.Run("Bad properties", func(t *testing.T) {
		for _, path := range []string{"/backlog?props=size", "/backlog?props=due,due", "/backlog?props=none,due", "/backlog?props=closed", "/backlog?props=due&props=id"} {
			if a := s.get(path); a.status != http.StatusBadRequest || !isHTML(a) || !strings.Contains(a.body, "props:") {
				t.Errorf("%s answered %d: %s", path, a.status, a.body)
			}
		}
	})
}

// switchLink is the link and name of a page's switch named name.
func switchLink(body, name string) (string, string) {
	m := regexp.MustCompile(`<(?:a|span) class="switch[^"]*"(?: href="([^"]*)")? title="(` + name + `: [a-z]+)"`).FindStringSubmatch(body)
	if m == nil {
		return "", ""
	}
	return html.UnescapeString(m[1]), m[2]
}

func TestDisplayToggles(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	parent := addWork(t, s, store.NewIssue{Title: "parent"})
	child := addWork(t, s, store.NewIssue{Title: "child", ParentID: parent.ID})
	// The store reads snoozing on its own clock, so the day is far off.
	snoozed := addWork(t, s, store.NewIssue{Title: "later", SnoozedUntil: "2099-01-01"})

	t.Run("Top-level work only", func(t *testing.T) {
		body := s.get("/backlog?subissues=hide").body
		// The count is the store's, so it proves the list read left the
		// sub-issue out, not only the recheck after it.
		if got := listed(body); slices.Contains(got, child.ID) || !slices.Contains(got, parent.ID) || !strings.Contains(body, "1 found") {
			t.Errorf("listed %v", got)
		}
		if href, name := switchLink(body, "Show sub-issues"); href != "/backlog" || name != "Show sub-issues: off" {
			t.Errorf("switch %q %q", href, name)
		}
	})

	t.Run("Snoozed on Backlog", func(t *testing.T) {
		if got := listed(s.get("/backlog?snoozed=show").body); !slices.Contains(got, snoozed.ID) {
			t.Errorf("shown lists %v", got)
		}
		if got := listed(s.get("/backlog").body); slices.Contains(got, snoozed.ID) {
			t.Errorf("default lists %v", got)
		}
	})

	t.Run("Snoozed hidden on Issues", func(t *testing.T) {
		body := s.get("/issues?snoozed=hide").body
		if got := listed(body); slices.Contains(got, snoozed.ID) {
			t.Errorf("listed %v", got)
		}
		if href, name := switchLink(body, "Show snoozed"); href != "/issues" || name != "Show snoozed: off" {
			t.Errorf("switch %q %q", href, name)
		}
		if got := listed(s.get("/issues").body); !slices.Contains(got, snoozed.ID) {
			t.Errorf("Issues by default lists %v", got)
		}
	})

	t.Run("Bad toggle", func(t *testing.T) {
		for _, tt := range []struct{ path, param string }{
			{"/backlog?subissues=maybe", "subissues"}, {"/backlog?snoozed=show&snoozed=hide", "snoozed"}, {"/today?snoozed=show", "snoozed"},
		} {
			if a := s.get(tt.path); a.status != http.StatusBadRequest || !strings.Contains(a.body, tt.param+":") {
				t.Errorf("%s answered %d: %s", tt.path, a.status, a.body)
			}
		}
	})

	t.Run("Today offers no Show snoozed", func(t *testing.T) {
		if href, _ := switchLink(s.get("/today").body, "Show snoozed"); href != "" {
			t.Errorf("Today's switch links %s", href)
		}
	})
}

func TestDisplayStateKeptByLinks(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	addWork(t, s, store.NewIssue{Title: "high", Priority: store.PriorityHigh})
	body := s.get("/backlog?subissues=hide&priority=high&props=id,due").body
	href := regexp.MustCompile(`<a class="([^" ]+)[^"]*" href="([^"]*)"`)
	seen := map[string]bool{}
	for _, m := range href.FindAllStringSubmatch(body, -1) {
		class, link := m[1], html.UnescapeString(m[2])
		switch class {
		case "filter-sub__value", "chip__remove", "view-header__reset", "display-menu__reverse":
		default:
			continue
		}
		seen[class] = true
		if !strings.Contains(link, "subissues=hide") || !strings.Contains(link, "props=id,due") {
			t.Errorf("%s links %s", class, link)
		}
	}
	if len(seen) != 4 {
		t.Errorf("checked %v", seen)
	}
	for _, name := range []string{"props", "subissues"} {
		if !strings.Contains(body, `<input type="hidden" name="`+name+`"`) {
			t.Errorf("the search form does not carry %s", name)
		}
	}
	button := regexp.MustCompile(`(?s)<button class="tool tool--set"[^>]*popovertarget="display-menu".*?</button>`).FindString(body)
	if !strings.Contains(button, "sub-issues hidden") || !strings.Contains(button, "properties changed") {
		t.Errorf("the Display button: %s", button)
	}
}

func TestDisplayReset(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	for range 31 {
		addWork(t, s, store.NewIssue{Title: "high", Priority: store.PriorityHigh})
	}
	reset := regexp.MustCompile(`<a class="display-menu__reset" href="([^"]*)"`)

	t.Run("Back to the default display", func(t *testing.T) {
		m := reset.FindStringSubmatch(s.get("/backlog?dir=desc&order=due&page=2&priority=high&props=id,due&subissues=hide").body)
		if m == nil || html.UnescapeString(m[1]) != "/backlog?priority=high" {
			t.Errorf("Reset %v", m)
		}
	})

	t.Run("Nothing to reset", func(t *testing.T) {
		if m := reset.FindStringSubmatch(s.get("/backlog?priority=high").body); m != nil {
			t.Errorf("Reset %v", m)
		}
	})
}
