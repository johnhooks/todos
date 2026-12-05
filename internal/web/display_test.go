package web

import (
	"fmt"
	"html"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"todos/internal/store"
)

// inRows is the ids of the rows a page draws, in its order.
func inRows(body string) []int64 {
	var out []int64
	for _, row := range rowStart.Split(body, -1)[1:] {
		_, rest, _ := strings.Cut(row, `<span class="issue__id">`)
		id, _, _ := strings.Cut(rest, "<")
		n, _ := strconv.ParseInt(id, 10, 64)
		out = append(out, n)
	}
	return out
}

func TestOrderingParameters(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	later := addWork(t, s, store.NewIssue{Title: "later", Priority: store.PriorityUrgent, DueOn: "2026-12-10"})
	sooner := addWork(t, s, store.NewIssue{Title: "sooner", Priority: store.PriorityLow, DueOn: "2026-12-05"})
	undated := addWork(t, s, store.NewIssue{Title: "undated", Priority: store.PriorityUrgent})
	stamp := func(id int64, column, at string) {
		s.raw("UPDATE issues SET "+column+" = ? WHERE id = ?", at, id)
	}
	stamp(later.ID, "updated_at", "2026-10-20T10:00:00Z")
	stamp(sooner.ID, "updated_at", "2026-10-22T10:00:00Z")
	stamp(undated.ID, "updated_at", "2026-10-24T10:00:00Z")
	recent := addWork(t, s, store.NewIssue{Title: "closed lately", Status: store.StatusDone})
	old := addWork(t, s, store.NewIssue{Title: "closed long ago", Status: store.StatusDone})
	stamp(recent.ID, "closed_at", "2026-10-25T10:00:00Z")
	stamp(old.ID, "closed_at", "2026-09-01T10:00:00Z")

	for _, tt := range []struct {
		name, path string
		want       []int64
	}{
		{"Soonest first", "/backlog?order=due", []int64{sooner.ID, later.ID, undated.ID}},
		{"Reversed", "/issues?order=updated&dir=asc", []int64{later.ID, sooner.ID, undated.ID}},
		{"Closed only on Issues", "/issues?status=all&order=closed", []int64{recent.ID, old.ID}},
		{"Low first", "/backlog?dir=desc", []int64{sooner.ID}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			a := s.get(tt.path)
			if got := inRows(a.body); a.status != http.StatusOK || len(got) < len(tt.want) || !slices.Equal(got[:len(tt.want)], tt.want) {
				t.Errorf("%s answered %d listing %v, want it to start %v", tt.path, a.status, got, tt.want)
			}
		})
	}

	t.Run("Open issues last when ordered by closing", func(t *testing.T) {
		got := inRows(s.get("/issues?status=all&order=closed").body)
		if len(got) != 5 || slices.Index(got, old.ID) != 1 {
			t.Errorf("listed %v, want both closed issues before the open ones", got)
		}
	})

	t.Run("Bad ordering", func(t *testing.T) {
		for _, tt := range []struct{ path, param string }{
			{"/backlog?order=closed", "order"}, {"/today?order=closed", "order"}, {"/backlog?order=size", "order"},
			{"/backlog?dir=up", "dir"}, {"/backlog?order=due&order=title", "order"}, {"/backlog?dir=asc&dir=asc", "dir"},
		} {
			if a := s.get(tt.path); a.status != http.StatusBadRequest || !isHTML(a) || !strings.Contains(a.body, tt.param+":") {
				t.Errorf("%s answered %d: %s", tt.path, a.status, a.body)
			}
		}
	})
}

func TestTodayOrdering(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	// The urgent one of each pair is due later, so priority and due date
	// order each group differently.
	pick := func(title string, status store.Status, p store.Priority, due string) int64 {
		return addWork(t, s, store.NewIssue{Title: title, Status: status, Priority: p, DueOn: due, Today: true}).ID
	}
	doingLater := pick("doing later", store.StatusDoing, store.PriorityUrgent, "2026-12-10")
	doingSooner := pick("doing sooner", store.StatusDoing, store.PriorityLow, "2026-12-05")
	nextLater := pick("next later", store.StatusOpen, store.PriorityUrgent, "2026-12-10")
	nextSooner := pick("next sooner", store.StatusOpen, store.PriorityLow, "2026-12-05")

	body := s.get("/today?order=due").body
	doing := between(body, `<h2 class="issue-group__heading">Doing</h2>`, `</ol>`)
	next := between(body, `<h2 class="issue-group__heading">Next</h2>`, `</ol>`)
	if got := inRows(doing); !slices.Equal(got, []int64{doingSooner, doingLater}) {
		t.Errorf("Doing lists %v", got)
	}
	if got := inRows(next); !slices.Equal(got, []int64{nextSooner, nextLater}) {
		t.Errorf("Next lists %v", got)
	}
}

func TestOrderingKeptByLinks(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	for i := range 31 {
		addWork(t, s, store.NewIssue{Title: fmt.Sprintf("plan %d", i), Priority: store.PriorityUrgent})
	}
	body := s.get("/backlog?order=due&page=2&priority=urgent").body
	// The Display popover's links choose an ordering, so they are checked
	// apart; everything else is cut out of the page around them.
	body = body[:strings.Index(body, `<div class="display-menu"`)] + body[strings.Index(body, `<section id="list"`):]
	href := regexp.MustCompile(`<a class="([^"]+)" href="([^"]*)"`)
	seen := map[string]bool{}
	for _, m := range href.FindAllStringSubmatch(body, -1) {
		class, link := m[1], html.UnescapeString(m[2])
		switch class {
		case "filter-sub__value", "chip__remove", "view-header__reset":
			if !strings.Contains(link, "order=due") || strings.Contains(link, "page=") {
				t.Errorf("%s links %s", class, link)
			}
		case "work-paging__link":
			if !strings.Contains(link, "order=due") {
				t.Errorf("%s links %s", class, link)
			}
		default:
			continue
		}
		seen[class] = true
	}
	if len(seen) != 4 {
		t.Errorf("checked %v, want filter, chip, Reset and paging links", seen)
	}
	if !strings.Contains(body, `<input type="hidden" name="order" value="due">`) {
		t.Errorf("the search form does not carry the ordering")
	}
}

// ordering is the Display popover's Ordering row: the field button's text, the
// fields its list offers with their links and which is current, and the
// direction link's name and address.
type orderingRow struct {
	Field, Current       string
	Fields               []string
	Links                map[string]string
	Reverse, ReverseHref string
}

var (
	fieldButton  = regexp.MustCompile(`(?s)class="display-menu__field"[^>]*>([^<]*)<`)
	fieldChoice  = regexp.MustCompile(`(?s)<(?:a|span) class="filter-sub__value"(?: href="([^"]*)")?( aria-current)?.*?<span class="filter-sub__name">([^<]*)</span>`)
	reverseMatch = regexp.MustCompile(`(?s)<(?:a|span) class="display-menu__reverse"(?: href="([^"]*)")? title="([^"]*)"`)
)

func orderingOf(t *testing.T, body string) orderingRow {
	t.Helper()
	// From the Ordering row, so a Grouping row above it is not read as one.
	menu := between(body, `<span class="display-menu__label">Ordering</span>`, `<section`)
	r := orderingRow{Links: map[string]string{}}
	if m := fieldButton.FindStringSubmatch(menu); m != nil {
		r.Field = strings.TrimSpace(html.UnescapeString(m[1]))
	}
	if m := reverseMatch.FindStringSubmatch(menu); m != nil {
		r.ReverseHref, r.Reverse = html.UnescapeString(m[1]), html.UnescapeString(m[2])
	}
	for _, m := range fieldChoice.FindAllStringSubmatch(menu, -1) {
		name := html.UnescapeString(m[3])
		r.Fields = append(r.Fields, name)
		if m[1] != "" {
			r.Links[name] = html.UnescapeString(m[1])
		}
		if m[2] != "" {
			r.Current = name
		}
	}
	return r
}

func TestDisplayPopover(t *testing.T) {
	t.Parallel()
	s := newSite(t)

	t.Run("Choices per view", func(t *testing.T) {
		for path, want := range map[string][]string{
			"/backlog": {"Priority", "Due date", "Created", "Updated", "Title"},
			"/today":   {"Priority", "Due date", "Created", "Updated", "Title"},
			"/issues":  {"Priority", "Due date", "Created", "Updated", "Title", "Closed"},
		} {
			if got := orderingOf(t, s.get(path).body).Fields; !slices.Equal(got, want) {
				t.Errorf("%s lists %v, want %v", path, got, want)
			}
		}
	})

	t.Run("Links for an ordering", func(t *testing.T) {
		for i := range 61 {
			addWork(t, s, store.NewIssue{Title: fmt.Sprintf("plan %d", i), Priority: store.PriorityHigh})
		}
		r := orderingOf(t, s.get("/backlog?priority=high&page=3").body)
		if r.Field != "Priority" || r.Current != "Priority" || r.Links["Priority"] != "/backlog?priority=high" || r.Links["Due date"] != "/backlog?order=due&priority=high" ||
			r.Links["Created"] != "/backlog?order=created&priority=high" || r.Reverse != "Urgent first; show low first" || r.ReverseHref != "/backlog?dir=desc&priority=high" {
			t.Errorf("%+v", r)
		}
	})

	t.Run("Reversing a field", func(t *testing.T) {
		r := orderingOf(t, s.get("/backlog?order=created").body)
		if r.Field != "Created" || r.Current != "Created" || r.Reverse != "Newest first; show oldest first" || r.ReverseHref != "/backlog?dir=asc&order=created" {
			t.Errorf("%+v", r)
		}
		if back := orderingOf(t, s.get("/backlog?order=created&dir=asc").body); back.Reverse != "Oldest first; show newest first" || back.ReverseHref != "/backlog?order=created" {
			t.Errorf("%+v", back)
		}
	})

	t.Run("The ordering in effect is marked", func(t *testing.T) {
		body := s.get("/issues?order=updated&dir=asc").body
		if r := orderingOf(t, body); r.Current != "Updated" || !strings.Contains(between(body, `class="display-menu__reverse"`, `</a>`), "icon--arrow-up-narrow-wide") {
			t.Errorf("%+v", r)
		}
		button := regexp.MustCompile(`(?s)<button class="tool tool--set"[^>]*popovertarget="display-menu".*?</button>`).FindString(body)
		if !strings.Contains(button, "Display, ordered by Updated, oldest first") {
			t.Errorf("the Display button: %s", button)
		}
		if plain := s.get("/issues").body; strings.Contains(plain, "tool--set") {
			t.Errorf("the default ordering marks the Display button")
		}
	})
}

func TestDisplayDesignExample(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	if err := s.st.Close(); err != nil {
		t.Fatal(err)
	}
	body := s.get("/design").body
	example := between(body, `<h3 class="design__label">Display popover</h3>`, `<h3 `)
	r := orderingOf(t, example+"<section")
	if !strings.Contains(example, `class="display-menu display-menu--static"`) || len(r.Fields) != 6 || r.Current != "Due date" || r.Reverse != "Soonest first; show latest first" {
		t.Errorf("the design page's Display example: %+v\n%s", r, example)
	}
	if _, name := switchLink(example, "Show snoozed"); name == "" || len(chipLinks(example)) != 21 {
		t.Errorf("the design page's Display example lacks the switches or the chips: %s", example)
	}
	if strings.Contains(example, "<a ") || strings.Contains(example, "popovertarget") {
		t.Error("a made-up ordering is a link or opens a popover")
	}
}
