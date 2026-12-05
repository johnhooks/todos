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

// shownGroup is one group as a page draws it: its heading, its count and the
// ids of its rows in order.
type shownGroup struct {
	Name  string
	Count string
	IDs   []int64
}

var groupHeading = regexp.MustCompile(`<h2 class="issue-group__heading"><span class="issue-group__name">([^<]*)</span><span class="issue-group__count">([^<]*)</span></h2>`)

func groupsOf(body string) []shownGroup {
	var out []shownGroup
	idx := groupHeading.FindAllStringSubmatchIndex(body, -1)
	for i, m := range idx {
		end := len(body)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		g := shownGroup{Name: html.UnescapeString(body[m[2]:m[3]]), Count: body[m[4]:m[5]]}
		for _, row := range rowStart.Split(body[m[1]:end], -1)[1:] {
			_, rest, _ := strings.Cut(row, `<span class="issue__id">`)
			id, _, _ := strings.Cut(rest, "<")
			var n int64
			_, _ = fmt.Sscan(id, &n)
			g.IDs = append(g.IDs, n)
		}
		out = append(out, g)
	}
	return out
}

func headings(gs []shownGroup) []string {
	var out []string
	for _, g := range gs {
		out = append(out, g.Name+" "+g.Count)
	}
	return out
}

// groupingOf is the Grouping row's choices and their links.
func groupingOf(body string) (field string, links map[string]string) {
	row := between(body, `<span class="display-menu__label">Grouping</span>`, `<span class="display-menu__label">Ordering</span>`)
	if m := regexp.MustCompile(`popovertarget="display-group">\s*([^<]*?)\s*<`).FindStringSubmatch(row); m != nil {
		field = m[1]
	}
	links = map[string]string{}
	for _, m := range regexp.MustCompile(`<a class="filter-sub__value" href="([^"]*)"( aria-current)?[^>]*>.*?<span class="filter-sub__name">([^<]*)</span>`).FindAllStringSubmatch(row, -1) {
		name := m[3]
		if m[2] != "" {
			name += " (current)"
		}
		links[name] = html.UnescapeString(m[1])
	}
	return field, links
}

func TestGroupingParameters(t *testing.T) {
	t.Parallel()
	s := newSite(t)

	t.Run("Grouping choices", func(t *testing.T) {
		for range 31 {
			addWork(t, s, store.NewIssue{Title: "high", Priority: store.PriorityHigh})
		}
		field, links := groupingOf(s.get("/backlog?priority=high&page=2").body)
		if field != "No grouping" || links["Project"] != "/backlog?group=project&priority=high" || links["No grouping (current)"] != "/backlog?priority=high" {
			t.Errorf("Grouping names %q with %v", field, links)
		}
		if len(links) != 6 {
			t.Errorf("Grouping offers %d choices: %v", len(links), links)
		}
		// Boosted as the ordering's choices are, so the popover stays open.
		row := between(s.get("/backlog").body, `id="display-group"`, `</div>`)
		link := regexp.MustCompile(`<a class="filter-sub__value"[^>]*>`).FindString(row)
		for _, w := range []string{`hx-boost="true"`, `hx-target="#list"`, `hx-push-url="true"`, `hx-headers="{&#34;Todos-View-Choice&#34;: &#34;true&#34;}"`} {
			if !strings.Contains(link, w) {
				t.Errorf("a grouping choice lacks %s: %s", w, link)
			}
		}
	})

	t.Run("Not on Issues or Today", func(t *testing.T) {
		for _, path := range []string{"/issues?group=priority", "/today?group=project", "/backlog?group=size", "/backlog?group=label&group=due"} {
			if a := s.get(path); a.status != http.StatusBadRequest || !isHTML(a) || !strings.Contains(a.body, "group:") {
				t.Errorf("%s answered %d: %s", path, a.status, a.body)
			}
		}
		for _, path := range []string{"/issues", "/today"} {
			if strings.Contains(s.get(path).body, `display-menu__label">Grouping`) {
				t.Errorf("%s offers grouping", path)
			}
		}
	})

	t.Run("No paging when grouped", func(t *testing.T) {
		if a := s.get("/backlog?group=priority&page=2"); a.status != http.StatusBadRequest || !strings.Contains(a.body, "page:") {
			t.Errorf("answered %d: %s", a.status, a.body)
		}
	})

	t.Run("Kept by links, covered by the mark and the Reset", func(t *testing.T) {
		body := s.get("/backlog?group=label&order=due").body
		for _, class := range []string{"filter-sub__value", "display-menu__reverse", "switch", "display-chip"} {
			_, rest, _ := strings.Cut(body, `<a class="`+class)
			href, _, _ := strings.Cut(rest, ">")
			if !strings.Contains(href, "group=label") {
				t.Errorf("%s does not keep group: %s", class, href)
			}
		}
		if !strings.Contains(body, `<input type="hidden" name="group" value="label">`) {
			t.Error("the search does not keep group")
		}
		if !strings.Contains(body, `title="Display, grouped by Label, ordered by Due date, soonest first"`) {
			t.Error("the Display button does not name the grouping")
		}
		if reset := between(body, `<a class="display-menu__reset" href="`, `"`); reset != "/backlog" {
			t.Errorf("the display's Reset links %q", reset)
		}
	})
}

func TestGroupedLists(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("By priority", func(t *testing.T) {
		s := newSite(t)
		u1 := addWork(t, s, store.NewIssue{Title: "u1", Priority: store.PriorityUrgent})
		u2 := addWork(t, s, store.NewIssue{Title: "u2", Priority: store.PriorityUrgent})
		low := addWork(t, s, store.NewIssue{Title: "low", Priority: store.PriorityLow})
		none := addWork(t, s, store.NewIssue{Title: "none"})
		body := s.get("/backlog?group=priority").body
		got := groupsOf(body)
		if want := []string{"Urgent 2", "Low 1", "No priority 1"}; !slices.Equal(headings(got), want) {
			t.Fatalf("groups %v, want %v", headings(got), want)
		}
		if !slices.Equal(got[0].IDs, []int64{u1.ID, u2.ID}) || got[1].IDs[0] != low.ID || got[2].IDs[0] != none.ID {
			t.Errorf("rows %v", got)
		}
		if !strings.Contains(body, "4 found") || strings.Contains(body, `class="work-paging"`) {
			t.Error("not a total of 4 without paging")
		}
	})

	t.Run("Every match on one page", func(t *testing.T) {
		s := newSite(t)
		for i := range 45 {
			addWork(t, s, store.NewIssue{Title: fmt.Sprintf("x%d", i)})
		}
		body := s.get("/backlog?group=project").body
		if len(rows(body)) != 45 || strings.Contains(body, `class="work-paging"`) {
			t.Errorf("listed %d with paging %v", len(rows(body)), strings.Contains(body, "work-paging"))
		}
		if got := headings(groupsOf(body)); !slices.Equal(got, []string{"No project 45"}) {
			t.Errorf("groups %v", got)
		}
	})

	t.Run("Several labels", func(t *testing.T) {
		s := newSite(t)
		both := addWork(t, s, store.NewIssue{Title: "both", Status: store.StatusSomeday, Labels: []string{"review", "release"}})
		addWork(t, s, store.NewIssue{Title: "bare", Status: store.StatusSomeday})
		body := s.get("/someday?group=label").body
		got := groupsOf(body)
		if want := []string{"release 1", "review 1", "No label 1"}; !slices.Equal(headings(got), want) {
			t.Fatalf("groups %v, want %v", headings(got), want)
		}
		if got[0].IDs[0] != both.ID || got[1].IDs[0] != both.ID || !strings.Contains(body, "2 found") {
			t.Errorf("the two-label issue is not under both, or counted twice: %v", got)
		}
		// Each copy's menus have ids of their own.
		for _, id := range []string{fmt.Sprintf(`id="priority-menu-%d"`, both.ID), fmt.Sprintf(`id="priority-menu-%d-2"`, both.ID)} {
			if strings.Count(body, id) != 1 {
				t.Errorf("%s appears %d times", id, strings.Count(body, id))
			}
		}
	})

	t.Run("Owed to", func(t *testing.T) {
		s := newSite(t)
		sam := must(s.st.CreatePerson(ctx, store.NewPerson{Name: "Sam"}))
		kim := must(s.st.CreatePerson(ctx, store.NewPerson{Name: "Kim"}))
		both := addWork(t, s, store.NewIssue{Title: "owed to both", OwedTo: []int64{sam.ID, kim.ID}})
		addWork(t, s, store.NewIssue{Title: "owed to no one"})
		got := groupsOf(s.get("/backlog?group=owed").body)
		if want := []string{"Kim 1", "Sam 1", "No one 1"}; !slices.Equal(headings(got), want) || got[0].IDs[0] != both.ID || got[1].IDs[0] != both.ID {
			t.Errorf("owed groups %v", got)
		}
		if a := s.get("/backlog?group=waiting"); a.status != http.StatusBadRequest || !strings.Contains(a.body, "group:") {
			t.Error("Backlog accepts a Waiting on grouping")
		}
	})

	t.Run("Due buckets", func(t *testing.T) {
		s := newSite(t)
		var ids []int64
		for _, due := range []string{"", "2026-11-15", "2026-10-30", "2026-10-26", "2026-10-20"} {
			ids = append(ids, addWork(t, s, store.NewIssue{Title: "due " + due, DueOn: due}).ID)
		}
		got := groupsOf(s.get("/backlog?group=due").body)
		if want := []string{"Overdue 1", "Today 1", "This week 1", "Later 1", "No due date 1"}; !slices.Equal(headings(got), want) {
			t.Fatalf("groups %v, want %v", headings(got), want)
		}
		for i, g := range got {
			if g.IDs[0] != ids[len(ids)-1-i] {
				t.Errorf("%s holds %v", g.Name, g.IDs)
			}
		}
	})

	t.Run("Groups in their order, rows in the ordering", func(t *testing.T) {
		s := newSite(t)
		zeta := must(s.st.CreateProject(ctx, store.NewProject{Name: "Zeta"}))
		alpha := must(s.st.CreateProject(ctx, store.NewProject{Name: "Alpha"}))
		// By priority the list reads Zeta's, the projectless one, then Alpha's.
		z := addWork(t, s, store.NewIssue{Title: "z", Priority: store.PriorityUrgent, ProjectID: &zeta.ID})
		n := addWork(t, s, store.NewIssue{Title: "n", Priority: store.PriorityHigh})
		a2 := addWork(t, s, store.NewIssue{Title: "a2", Priority: store.PriorityMedium, ProjectID: &alpha.ID})
		a1 := addWork(t, s, store.NewIssue{Title: "a1", Priority: store.PriorityLow, ProjectID: &alpha.ID})
		got := groupsOf(s.get("/backlog?group=project").body)
		if want := []string{"Alpha 2", "Zeta 1", "No project 1"}; !slices.Equal(headings(got), want) {
			t.Fatalf("groups %v, want %v", headings(got), want)
		}
		if !slices.Equal(got[0].IDs, []int64{a2.ID, a1.ID}) || got[1].IDs[0] != z.ID || got[2].IDs[0] != n.ID {
			t.Errorf("rows %v", got)
		}
		if got := groupsOf(s.get("/backlog?group=project&order=priority&dir=desc").body); !slices.Equal(got[0].IDs, []int64{a1.ID, a2.ID}) {
			t.Errorf("the ordering does not hold within a group: %v", got)
		}
	})

	t.Run("Ungrouped pages as before", func(t *testing.T) {
		s := newSite(t)
		for range 31 {
			addWork(t, s, store.NewIssue{Title: "x"})
		}
		body := s.get("/backlog").body
		if len(rows(body)) != 30 || !strings.Contains(body, `class="work-paging"`) || len(groupsOf(body)) != 0 {
			t.Error("an ungrouped Backlog does not page 30 at a time")
		}
	})
}

func TestGroupingDesignExamples(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	if err := s.st.Close(); err != nil {
		t.Fatal(err)
	}
	body := s.get("/design").body
	row := between(body, `<h3 class="design__label">Display popover, grouped</h3>`, `<h3 class="design__label">`)
	if !strings.Contains(row, `<span class="display-menu__label">Grouping</span>`) || strings.Contains(row, "<a ") || strings.Contains(row, "popovertarget") {
		t.Errorf("the grouped Display example:\n%s", row)
	}
	var panel string
	for _, part := range strings.Split(level(body, "Organisms"), `<section class="work-list`)[1:] {
		if part, _, _ = strings.Cut(part, "</section>"); strings.Contains(part, "issue-group__count") {
			panel = part
		}
	}
	if len(groupsOf(panel)) < 2 || strings.Contains(panel, "data-select") || strings.Contains(panel, "<form") || strings.Contains(panel, "work-paging") {
		t.Errorf("the grouped panel:\n%s", panel)
	}
}
