package web

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"todos/internal/store"
)

// listed is the ids of the rows a page draws.
func listed(body string) []int64 {
	var out []int64
	for id := range rows(body) {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

func TestFilterParameters(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	ctx := context.Background()
	// The site's clock is day, 2026-10-26.
	match := addWork(t, s, store.NewIssue{Title: "match", Priority: store.PriorityUrgent, Labels: []string{"review"}, DueOn: "2026-10-20"})
	addWork(t, s, store.NewIssue{Title: "low", Priority: store.PriorityLow, Labels: []string{"review"}, DueOn: "2026-10-20"})
	addWork(t, s, store.NewIssue{Title: "unlabelled", Priority: store.PriorityHigh, DueOn: "2026-10-20"})
	addWork(t, s, store.NewIssue{Title: "not due yet", Priority: store.PriorityHigh, Labels: []string{"review"}, DueOn: "2026-10-30"})
	waiting := addWork(t, s, store.NewIssue{Title: "waiting", Status: store.StatusWaiting, WaitingOn: []int64{must(s.st.CreatePerson(ctx, store.NewPerson{Name: "Sam"})).ID}})

	t.Run("Several fields", func(t *testing.T) {
		if got := listed(s.get("/backlog?priority=urgent,high&label=review&due=overdue").body); !slices.Equal(got, []int64{match.ID}) {
			t.Errorf("listed %v, want only %d", got, match.ID)
		}
	})

	t.Run("Due presets on the server's day", func(t *testing.T) {
		today := addWork(t, s, store.NewIssue{Title: "due today", DueOn: "2026-10-26"})
		sixth := addWork(t, s, store.NewIssue{Title: "six days on", DueOn: "2026-11-01"})
		seventh := addWork(t, s, store.NewIssue{Title: "seven days on", DueOn: "2026-11-02"})
		if got := listed(s.get("/backlog?due=today").body); !slices.Equal(got, []int64{today.ID}) {
			t.Errorf("due today listed %v", got)
		}
		got := listed(s.get("/backlog?due=week").body)
		if !slices.Contains(got, today.ID) || !slices.Contains(got, sixth.ID) || slices.Contains(got, seventh.ID) {
			t.Errorf("within seven days listed %v", got)
		}
	})

	t.Run("One person", func(t *testing.T) {
		if a := s.get("/issues?person=3,4"); a.status != http.StatusBadRequest || !strings.Contains(a.body, "person:") {
			t.Errorf("answered %d: %s", a.status, a.body)
		}
	})

	t.Run("Not offered here", func(t *testing.T) {
		a := s.get("/backlog?status=waiting")
		if a.status != http.StatusBadRequest || !strings.Contains(a.body, "status:") || rows(a.body)[waiting.ID] != "" {
			t.Errorf("answered %d: %s", a.status, a.body)
		}
	})

	t.Run("Bad values", func(t *testing.T) {
		for _, tt := range []struct{ path, param string }{
			{"/backlog?priority=urgent,urgent", "priority"}, {"/backlog?priority=soon", "priority"},
			{"/backlog?due=overdue,none", "due"}, {"/backlog?project=abc", "project"},
			{"/issues?status=all,open", "status"}, {"/today?status=all", "status"}, {"/backlog?blocked=maybe", "blocked"},
		} {
			if a := s.get(tt.path); a.status != http.StatusBadRequest || !isHTML(a) || !strings.Contains(a.body, tt.param+":") {
				t.Errorf("%s answered %d: %s", tt.path, a.status, a.body)
			}
		}
	})

	t.Run("A filter that matches nothing", func(t *testing.T) {
		a := s.get("/issues?project=999")
		if a.status != http.StatusOK || len(rows(a.body)) != 0 || !strings.Contains(a.body, ">Project is Project #999<") {
			t.Errorf("answered %d: %s", a.status, a.body)
		}
	})
}

func TestDefaultFilters(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	open := addWork(t, s, store.NewIssue{Title: "open"})
	waiting := addWork(t, s, store.NewIssue{Title: "waiting", Status: store.StatusWaiting, WaitingOn: []int64{must(s.st.CreatePerson(context.Background(), store.NewPerson{Name: "Sam"})).ID}})
	done := addWork(t, s, store.NewIssue{Title: "done", Status: store.StatusDone})
	dropped := addWork(t, s, store.NewIssue{Title: "dropped", Status: store.StatusDropped})

	t.Run("Closed issues on Issues", func(t *testing.T) {
		want := []int64{open.ID, waiting.ID, done.ID, dropped.ID}
		slices.Sort(want)
		if got := listed(s.get("/issues?status=all").body); !slices.Equal(got, want) {
			t.Errorf("listed %v, want %v", got, want)
		}
	})

	t.Run("Status chosen on Issues", func(t *testing.T) {
		if got := listed(s.get("/issues?status=done").body); !slices.Equal(got, []int64{done.ID}) {
			t.Errorf("listed %v, want only %d", got, done.ID)
		}
	})
}

func TestTodayFilters(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	sam := must(s.st.CreatePerson(context.Background(), store.NewPerson{Name: "Sam"}))
	doing := addWork(t, s, store.NewIssue{Title: "doing for Sam", Status: store.StatusDoing, OwedTo: []int64{sam.ID}, Today: true})
	next := addWork(t, s, store.NewIssue{Title: "next for Sam", OwedTo: []int64{sam.ID}, Today: true})
	addWork(t, s, store.NewIssue{Title: "someone else's", Today: true})

	t.Run("Only Person on Today", func(t *testing.T) {
		for _, tt := range []struct{ path, param string }{
			{"/today?priority=high", "priority"}, {"/today?status=doing", "status"}, {"/today?q=plan", "q"},
			{"/today?label=review", "label"}, {"/today?subissues=hide", "subissues"},
		} {
			if a := s.get(tt.path); a.status != http.StatusBadRequest || !isHTML(a) || !strings.Contains(a.body, tt.param+":") {
				t.Errorf("%s answered %d: %s", tt.path, a.status, a.body)
			}
		}
	})

	t.Run("One person's picks", func(t *testing.T) {
		a := s.get(fmt.Sprintf("/today?person=%d", sam.ID))
		doingGroup := between(a.body, `<h2 class="issue-group__heading">Doing</h2>`, `</ol>`)
		nextGroup := between(a.body, `<h2 class="issue-group__heading">Next</h2>`, `</ol>`)
		if rows(doingGroup)[doing.ID] == "" || rows(nextGroup)[next.ID] == "" || len(listed(a.body)) != 2 || !strings.Contains(a.body, "2 match") {
			t.Errorf("answered %d: %s", a.status, a.body)
		}
	})

	t.Run("A plan to read, not set up", func(t *testing.T) {
		body := s.get("/today").body
		if strings.Contains(body, `name="q"`) || strings.Contains(body, `class="switch`) || !strings.Contains(body, `class="display-chip`) {
			t.Errorf("Today offers a search box or a switch, or no property chips: %s", between(body, `<div class="view-header__tools">`, `<section`))
		}
		// Its rows can show more than the defaults when a day needs it.
		if a := s.get("/today?props=id,labels"); a.status != http.StatusOK {
			t.Errorf("props on Today answered %d", a.status)
		}
	})

	t.Run("Today never pages", func(t *testing.T) {
		if a := s.get("/today?page=1"); a.status != http.StatusBadRequest || !strings.Contains(a.body, "page:") {
			t.Errorf("answered %d: %s", a.status, a.body)
		}
	})
}

func TestViewHeader(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	addWork(t, s, store.NewIssue{Title: "high", Priority: store.PriorityHigh})

	t.Run("Header above the panel", func(t *testing.T) {
		body := s.get("/backlog").body
		header := between(body, `<div id="view-header" class="view-header">`, `<section id="list"`)
		panel := between(body, `<section id="list"`, `</section>`)
		if header == "" || !strings.Contains(header, `<h1 class="bar__name">Backlog</h1>`) || strings.Index(body, `id="view-header"`) > strings.Index(body, `<section id="list"`) ||
			!strings.Contains(panel, "1 found") || strings.Contains(panel, "<h1") {
			t.Errorf("header:\n%s\npanel:\n%s", header, panel)
		}
	})

	t.Run("An empty tools row", func(t *testing.T) {
		tools := between(s.get("/backlog").body, `<div class="view-header__tools">`, `<section id="list"`)
		if !strings.Contains(tools, `name="q"`) || !strings.Contains(tools, `popovertarget="filter-menu"`) || strings.Contains(tools, `class="chip"`) || strings.Contains(tools, "Reset") {
			t.Errorf("tools:\n%s", tools)
		}
	})

	t.Run("The header follows the panel", func(t *testing.T) {
		part := s.hx("GET", "/backlog?priority=high", nil).body
		_, after, _ := strings.Cut(part, "</section>")
		if !strings.HasPrefix(after, `<div id="view-header" class="view-header" hx-swap-oob="true">`) || !strings.Contains(between(after, `<div id="view-header"`, `<p id="swap-status"`), ">Priority is high<") {
			t.Errorf("after the panel: %s", after)
		}
		if full := s.get("/backlog?priority=high").body; strings.Contains(full, "hx-swap-oob") || !strings.Contains(full, ">Priority is high<") {
			t.Errorf("the page's header: %s", full)
		}
	})
}

// submenu is the links of a field's submenu, by name, and which are current.
func submenu(t *testing.T, body, param string) (map[string]string, []string) {
	t.Helper()
	menu := between(body, `id="filter-`+param+`"`, `</div>`)
	links := map[string]string{}
	var current []string
	for _, m := range regexp.MustCompile(`(?s)<a class="filter-sub__value" href="([^"]*)"( aria-current)?.*?<span class="filter-sub__name">([^<]*)</span>`).FindAllStringSubmatch(menu, -1) {
		links[html.UnescapeString(m[3])] = html.UnescapeString(m[1])
		if m[2] != "" {
			current = append(current, html.UnescapeString(m[3]))
		}
	}
	return links, current
}

func TestFilterPopover(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	ctx := context.Background()

	t.Run("Fields per view", func(t *testing.T) {
		name := regexp.MustCompile(`<span class="filter-menu__name">([^<]*)</span>`)
		for path, want := range map[string][]string{
			"/today":   {"Person"},
			"/issues":  {"Status", "Priority", "Project", "Label", "Person", "Due date", "Blocked"},
			"/backlog": {"Priority", "Project", "Label", "Person", "Due date", "Blocked"},
			"/someday": {"Priority", "Project", "Label", "Person", "Due date", "Blocked"},
		} {
			var got []string
			for _, m := range name.FindAllStringSubmatch(s.get(path).body, -1) {
				got = append(got, m[1])
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s lists %v, want %v", path, got, want)
			}
		}
	})

	t.Run("A value toggles", func(t *testing.T) {
		for i := range 31 {
			addWork(t, s, store.NewIssue{Title: fmt.Sprintf("plan %d", i), Priority: store.PriorityUrgent})
		}
		links, current := submenu(t, s.get("/backlog?priority=urgent&q=plan&page=2").body, "priority")
		if !slices.Equal(current, []string{"Urgent"}) || links["Urgent"] != "/backlog?q=plan" || links["High"] != "/backlog?priority=urgent,high&q=plan" {
			t.Errorf("current %v, links %v", current, links)
		}
	})

	t.Run("One value replaces another", func(t *testing.T) {
		links, current := submenu(t, s.get("/issues?due=overdue").body, "due")
		if !slices.Equal(current, []string{"Overdue"}) || links["Overdue"] != "/issues" || links["No due date"] != "/issues?due=none" {
			t.Errorf("current %v, links %v", current, links)
		}
	})

	t.Run("Unchecking a default leaves no filter", func(t *testing.T) {
		links, current := submenu(t, s.get("/issues?status=open").body, "status")
		if !slices.Equal(current, []string{"Open"}) || links["Open"] != "/issues?status=all" || links["Done"] != "/issues?status=open,done" {
			t.Errorf("current %v, links %v", current, links)
		}
	})

	t.Run("Every person", func(t *testing.T) {
		for i := range 40 {
			if _, err := s.st.CreatePerson(ctx, store.NewPerson{Name: fmt.Sprintf("Person %02d", i)}); err != nil {
				t.Fatal(err)
			}
		}
		if links, _ := submenu(t, s.get("/backlog").body, "person"); len(links) != 40 {
			t.Errorf("the Person submenu lists %d of 40", len(links))
		}
	})
}

func TestFilterChips(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	launch, err := s.st.CreateProject(context.Background(), store.NewProject{Name: "Launch"})
	if err != nil {
		t.Fatal(err)
	}
	chip := regexp.MustCompile(`(?s)<li class="chip"><span class="chip__text">([^<]*)</span>\s*<a class="chip__remove" href="([^"]*)"`)
	chips := func(body string) map[string]string {
		out := map[string]string{}
		for _, m := range chip.FindAllStringSubmatch(body, -1) {
			out[html.UnescapeString(m[1])] = html.UnescapeString(m[2])
		}
		return out
	}
	reset := regexp.MustCompile(`<a class="view-header__reset" href="([^"]*)"`)

	t.Run("Chips on Backlog", func(t *testing.T) {
		body := s.get(fmt.Sprintf("/backlog?priority=urgent,high&project=%d&q=plan", launch.ID)).body
		got := chips(body)
		r := reset.FindStringSubmatch(body)
		if len(got) != 2 || got["Priority is urgent, high"] != fmt.Sprintf("/backlog?project=%d&q=plan", launch.ID) || got["Project is Launch"] == "" || r == nil || r[1] != "/backlog" {
			t.Errorf("chips %v, reset %v", got, r)
		}
	})

	t.Run("The default chip on Issues", func(t *testing.T) {
		body := s.get("/issues").body
		if got := chips(body); len(got) != 1 || got["Status is open, doing, waiting, someday"] != "/issues?status=all" || reset.MatchString(body) {
			t.Errorf("chips %v", got)
		}
	})

	t.Run("No locked chips", func(t *testing.T) {
		for _, path := range []string{"/backlog", "/someday"} {
			if body := s.get(path).body; strings.Contains(body, `class="chip"`) || reset.MatchString(body) {
				t.Errorf("%s shows a chip or Reset", path)
			}
		}
	})
}

func TestSearchKeepsTheFilters(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	form := between(s.get("/issues?status=all&priority=high,low&page=1").body, `<form class="view-search"`, `</form>`)
	for _, want := range []string{`action="/issues"`, `<input type="hidden" name="priority" value="high,low">`, `<input type="hidden" name="status" value="all">`, `name="q"`} {
		if !strings.Contains(form, want) {
			t.Errorf("the search form lacks %s:\n%s", want, form)
		}
	}
	if strings.Contains(form, `name="page"`) {
		t.Errorf("the search form keeps the page:\n%s", form)
	}
	// What the form sends, a comma escaped as a browser escapes it, reads back.
	if a := s.get("/issues?priority=high%2Clow&q=plan&status=all"); a.status != http.StatusOK || !strings.Contains(a.body, ">Priority is high, low<") {
		t.Errorf("the submitted search answered %d", a.status)
	}
}

func TestFilterDesignExamples(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	if err := s.st.Close(); err != nil {
		t.Fatal(err)
	}
	body := s.get("/design").body
	header := between(body, `<h3 class="design__label">View header</h3>`, `<h3 `)
	for _, want := range []string{`class="filter-menu filter-menu--static"`, `class="filter-sub filter-sub--static"`, ">Project is Launch, Old site (deleted), Project #9<", ">Priority is urgent, high<"} {
		if !strings.Contains(header, want) {
			t.Errorf("the design page's header lacks %s", want)
		}
	}
	if strings.Contains(body, `<a class="filter-sub__value"`) || strings.Contains(body, `<a class="chip__remove"`) || strings.Contains(body, `<a class="view-header__reset"`) {
		t.Error("a made-up filter control is a link")
	}
}
