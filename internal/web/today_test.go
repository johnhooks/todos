package web

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"todos/internal/query"
	"todos/internal/store"
)

func TestServingThePages(t *testing.T) {
	t.Parallel()
	s := newSite(t)

	t.Run("Root goes to Today", func(t *testing.T) {
		if a := s.get("/"); a.status != http.StatusFound || a.header.Get("Location") != "/today" {
			t.Errorf("answered %d, Location %q", a.status, a.header.Get("Location"))
		}
	})

	t.Run("Nothing from elsewhere", func(t *testing.T) {
		a := s.get("/today")
		const want = "default-src 'none'; style-src 'self'; script-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
		if a.status != http.StatusOK || !isHTML(a) || a.header.Get("Content-Security-Policy") != want {
			t.Errorf("answered %d %q, policy %q", a.status, a.header.Get("Content-Type"), a.header.Get("Content-Security-Policy"))
		}
	})
}

func TestToday(t *testing.T) {
	t.Parallel()

	t.Run("What today holds", func(t *testing.T) {
		s := newSite(t)
		picked := s.pick(store.NewIssue{Title: "picked"})
		if _, err := s.st.AddIssue(context.Background(), store.NewIssue{Title: "plain"}); err != nil {
			t.Fatal(err)
		}
		a := s.get("/today")
		if got := rows(a.body); len(got) != 1 || got[picked] == "" || !strings.Contains(a.body, `<p class="display">1 picked</p>`) {
			t.Errorf("answered %d:\n%s", a.status, a.body)
		}
	})

	t.Run("Every pick on one page", func(t *testing.T) {
		s := newSite(t)
		for range 35 {
			s.pick(store.NewIssue{Title: "x"})
		}
		if got := rows(s.get("/today").body); len(got) != 35 {
			t.Errorf("listed %d picks, want 35", len(got))
		}
	})

	t.Run("Carried over", func(t *testing.T) {
		s := newSite(t)
		carried, fresh := s.pick(store.NewIssue{Title: "carried"}), s.pick(store.NewIssue{Title: "fresh"})
		s.raw(`UPDATE issues SET today_since = ? WHERE id = ?`, "2026-10-23", carried)
		s.raw(`UPDATE issues SET today_since = ? WHERE id = ?`, day.Format("2006-01-02"), fresh)
		if panel := issuePanelOf(s.get(fmt.Sprintf("/today?issue=%d", carried)).body); !strings.Contains(panel, `<span class="issue-panel__since">Picked 2026-10-23</span>`) {
			t.Errorf("carried panel:\n%s", panel)
		}
		if panel := issuePanelOf(s.get(fmt.Sprintf("/today?issue=%d", fresh)).body); panel == "" || strings.Contains(panel, "Picked") {
			t.Errorf("fresh panel:\n%s", panel)
		}
	})

	t.Run("Waiting on someone", func(t *testing.T) {
		s := newSite(t)
		sam, err := s.st.CreatePerson(context.Background(), store.NewPerson{Name: "Sam Lee"})
		if err != nil {
			t.Fatal(err)
		}
		id := s.pick(store.NewIssue{Title: "reply", WaitingOn: []int64{sam.ID}})
		if row := rows(s.get("/today").body)[id]; !strings.Contains(row, `<li class="issue__detail issue__detail--waiting">waiting on Sam Lee</li>`) {
			t.Errorf("row:\n%s", row)
		}
	})

	t.Run("Blocked", func(t *testing.T) {
		s := newSite(t)
		blocked, blocker := s.pick(store.NewIssue{Title: "ship"}), s.pick(store.NewIssue{Title: "review"})
		if err := s.st.AddRelation(context.Background(), blocked, store.RelationBlockedBy, blocker); err != nil {
			t.Fatal(err)
		}
		panel := issuePanelOf(s.get(fmt.Sprintf("/today?issue=%d", blocked)).body)
		if !strings.Contains(panel, `issue-panel__issue--alert`) || !strings.Contains(panel, `<span class="issue-panel__relation">Blocked by</span>`) ||
			!strings.Contains(panel, `<span class="issue-panel__issue-id">`+strconv.FormatInt(blocker, 10)+`</span>`) {
			t.Errorf("blocked panel:\n%s", panel)
		}
		if panel := issuePanelOf(s.get(fmt.Sprintf("/today?issue=%d", blocker)).body); panel == "" || strings.Contains(panel, "Blocked by") {
			t.Errorf("blocking panel:\n%s", panel)
		}
	})

	t.Run("Overdue", func(t *testing.T) {
		s := newSite(t)
		late, due := s.pick(store.NewIssue{Title: "late", DueOn: "2026-10-25"}), s.pick(store.NewIssue{Title: "due", DueOn: "2026-10-26"})
		got := rows(s.get("/today").body)
		if row := got[late]; !strings.Contains(row, `<li class="issue__detail issue__detail--alert">due 2026-10-25</li>`) {
			t.Errorf("overdue row:\n%s", row)
		}
		if row := got[due]; !strings.Contains(row, `<li class="issue__detail">due 2026-10-26</li>`) {
			t.Errorf("row due today:\n%s", row)
		}
	})

	t.Run("Project colour", func(t *testing.T) {
		s := newSite(t)
		p, err := s.st.CreateProject(context.Background(), store.NewProject{Name: "Launch"})
		if err != nil || p.Color != store.ColorRose {
			t.Fatalf("project %q, %v; want rose", p.Color, err)
		}
		id := s.pick(store.NewIssue{Title: "ship", ProjectID: &p.ID})
		if row := rows(s.get("/today").body)[id]; !strings.Contains(row, `<li class="issue__detail"><span class="project-color project-color--rose" aria-hidden="true"></span>project Launch</li>`) {
			t.Errorf("row:\n%s", row)
		}
	})

	t.Run("Links on a row", func(t *testing.T) {
		s := newSite(t)
		id := s.pick(store.NewIssue{Title: "review", Links: []string{"https://github.com/acme/repo/pull/12"}})
		if panel := issuePanelOf(s.get(fmt.Sprintf("/today?issue=%d", id)).body); !strings.Contains(panel, `<a class="issue__link" href="https://github.com/acme/repo/pull/12" target="_blank" rel="noopener">acme/repo#12</a>`) {
			t.Errorf("panel:\n%s", panel)
		}
	})

	t.Run("File link", func(t *testing.T) {
		s := newSite(t)
		id := s.pick(store.NewIssue{Title: "plan", Links: []string{"/srv/notes/plan.md"}})
		panel := issuePanelOf(s.get(fmt.Sprintf("/today?issue=%d", id)).body)
		_, links, _ := strings.Cut(panel, `<h3 class="issue-panel__box-heading">Links</h3>`)
		links, _, _ = strings.Cut(links, "</ul>")
		if !strings.Contains(links, `<span class="issue__link issue__link--file">/srv/notes/plan.md</span>`) || strings.Contains(links, "href") {
			t.Errorf("panel:\n%s", panel)
		}
	})

	t.Run("Notes on a row", func(t *testing.T) {
		s := newSite(t)
		noted := s.pick(store.NewIssue{Title: "noted", Notes: "Approved, has conflicts.\nAfter the rebase it goes to QA."})
		bare := s.pick(store.NewIssue{Title: "bare"})
		if panel := issuePanelOf(s.get(fmt.Sprintf("/today?issue=%d", noted)).body); !strings.Contains(panel, `<p class="issue-panel__notes">Approved, has conflicts.`+"\n"+`After the rebase it goes to QA.</p>`) {
			t.Errorf("panel with notes:\n%s", panel)
		}
		if panel := issuePanelOf(s.get(fmt.Sprintf("/today?issue=%d", bare)).body); !strings.Contains(panel, `<p class="issue-panel__none">No notes</p>`) {
			t.Errorf("panel without notes:\n%s", panel)
		}
	})

	t.Run("Priority as an icon", func(t *testing.T) {
		s := newSite(t)
		icons := map[store.Priority]string{
			store.PriorityUrgent: "square-exclamation-point",
			store.PriorityHigh:   "chart-no-axes-column-increasing",
			store.PriorityMedium: "chart-no-axes-column-increasing",
			store.PriorityLow:    "chart-no-axes-column-increasing",
		}
		ids := map[store.Priority]int64{}
		for p := range icons {
			ids[p] = s.pick(store.NewIssue{Title: string(p), Priority: p})
		}
		none := s.pick(store.NewIssue{Title: "none"})
		got := rows(s.get("/today").body)
		for p, icon := range icons {
			// The badge is what comes before the menu; the menu draws every icon.
			row, _, _ := strings.Cut(got[ids[p]], `<div class="priority-menu"`)
			if strings.Count(row, "<svg") != 1 || !strings.Contains(row, `<svg class="icon icon--`+icon+`" `) || !strings.Contains(row, `aria-hidden="true"`) ||
				!strings.Contains(row, `<span class="priority__name">Priority: `+string(p)+`, change</span>`) ||
				!strings.Contains(row, `class="priority priority--`+string(p)+` priority--button"`) || !strings.Contains(row, `title="Priority: `+string(p)+`, change"`) {
				t.Errorf("%s row:\n%s", p, row)
			}
		}
		if row := got[none]; row == "" || !strings.Contains(row, `icon--minus`) || !strings.Contains(row, `title="Priority: No priority, change"`) || !strings.Contains(row, `<span class="priority__name">Priority: No priority, change</span>`) {
			t.Errorf("row with no priority:\n%s", row)
		}
	})

	t.Run("Markup in a title", func(t *testing.T) {
		s := newSite(t)
		id := s.pick(store.NewIssue{Title: "<img src=x onerror=alert(1)>", Notes: "<script>alert(1)</script>"})
		// The page's own scripts are the only <script> it may hold; the panel
		// draws the notes.
		body := s.get(fmt.Sprintf("/today?issue=%d", id)).body
		for _, own := range []string{"htmx.min.js", "copy.js", "htmx-todos.js"} {
			body = strings.Replace(body, `<script src="/assets/`+own+`" defer></script>`, "", 1)
		}
		if strings.Contains(body, "<img") || strings.Contains(body, "<script") ||
			!strings.Contains(body, "&lt;img src=x onerror=alert(1)&gt;") || !strings.Contains(body, "&lt;script&gt;alert(1)&lt;/script&gt;") {
			t.Errorf("page:\n%s", body)
		}
	})

	t.Run("Doing first", func(t *testing.T) {
		s := newSite(t)
		next, doing := s.pick(store.NewIssue{Title: "next"}), s.pick(store.NewIssue{Title: "doing"})
		s.start(doing, time.Date(2026, 10, 26, 9, 12, 0, 0, time.Local))
		_, groups, _ := strings.Cut(s.get("/today").body, `<h2 class="today__heading">Doing</h2>`)
		doingGroup, nextGroup, found := strings.Cut(groups, `<h2 class="today__heading">Next</h2>`)
		if !found {
			t.Fatalf("no Doing group followed by a Next group:\n%s", groups)
		}
		if got := rows(doingGroup); len(got) != 1 || !strings.Contains(got[doing], `<li class="issue__detail">doing since 09:12</li>`) {
			t.Errorf("Doing group:\n%s", doingGroup)
		}
		if got := rows(nextGroup); len(got) != 1 || got[next] == "" || strings.Contains(got[next], "doing since") {
			t.Errorf("Next group:\n%s", nextGroup)
		}
	})

	t.Run("Doing since an earlier day", func(t *testing.T) {
		s := newSite(t)
		id := s.pick(store.NewIssue{Title: "doing"})
		s.start(id, time.Date(2026, 10, 25, 16, 10, 0, 0, time.Local))
		if row := rows(s.get("/today").body)[id]; !strings.Contains(row, `<li class="issue__detail">doing since 2026-10-25 16:10</li>`) {
			t.Errorf("row:\n%s", row)
		}
	})

	t.Run("Nothing doing", func(t *testing.T) {
		s := newSite(t)
		s.pick(store.NewIssue{Title: "a"})
		s.pick(store.NewIssue{Title: "b"})
		if body := s.get("/today").body; len(rows(body)) != 2 || strings.Contains(body, "today__heading") {
			t.Errorf("page:\n%s", body)
		}
	})

	t.Run("Nothing picked", func(t *testing.T) {
		a := newSite(t).get("/today")
		if a.status != http.StatusOK || !strings.Contains(a.body, `<p class="today__empty">Nothing is picked for today.</p>`) || strings.Contains(a.body, "today__list") {
			t.Errorf("answered %d:\n%s", a.status, a.body)
		}
	})

	t.Run("pick gone before it is read", func(t *testing.T) {
		for _, purge := range []bool{false, true} {
			s := newSite(t)
			gone, kept := s.pick(store.NewIssue{Title: "gone"}), s.pick(store.NewIssue{Title: "kept"})
			s.serve(goneAfterList{Service: s.st, id: gone, purge: purge, done: new(bool)})
			a := s.get("/today")
			if got := rows(a.body); a.status != http.StatusOK || len(got) != 1 || got[kept] == "" {
				t.Errorf("purge %v: answered %d:\n%s", purge, a.status, a.body)
			}
		}
	})

	t.Run("pick changed before it is read", func(t *testing.T) {
		done, dropped, snooze, unpick := store.StatusDone, store.StatusDropped, "2099-01-01", false
		for name, patch := range map[string]store.IssuePatch{
			"completed": {Status: &done}, "dropped": {Status: &dropped},
			"snoozed": {SnoozedUntil: &snooze}, "unpicked": {Today: &unpick},
		} {
			t.Run(name, func(t *testing.T) {
				s := newSite(t)
				changed, kept := s.pick(store.NewIssue{Title: "changed"}), s.pick(store.NewIssue{Title: "kept"})
				s.serve(changedAfterList{Service: s.st, id: changed, patch: patch})
				a := s.get("/today")
				if got := rows(a.body); a.status != http.StatusOK || len(got) != 1 || got[kept] == "" || !strings.Contains(a.body, ">1 picked</p>") {
					t.Errorf("answered %d:\n%s", a.status, a.body)
				}
			})
		}
	})
}

// changedAfterList performs a real write between the list and its detail reads.
type changedAfterList struct {
	store.Service
	id    int64
	patch store.IssuePatch
}

func (g changedAfterList) ListIssues(ctx context.Context, v query.View) (query.Page[store.Issue], error) {
	page, err := g.Service.ListIssues(ctx, v)
	if err != nil {
		return page, err
	}
	_, err = g.UpdateIssue(ctx, g.id, g.patch)
	return page, err
}

// goneAfterList deletes one pick once the first list holds it, and purges it
// when purge is set, as another client could between the list and its reads.
// Today lists twice, its picks and what closed today; only the first acts.
type goneAfterList struct {
	store.Service
	id    int64
	purge bool
	done  *bool
}

func (g goneAfterList) ListIssues(ctx context.Context, v query.View) (query.Page[store.Issue], error) {
	page, err := g.Service.ListIssues(ctx, v)
	if err != nil || *g.done {
		return page, err
	}
	*g.done = true
	if err := g.DeleteIssue(ctx, g.id); err != nil {
		return page, err
	}
	if g.purge {
		err = g.PurgeIssue(ctx, g.id)
	}
	return page, err
}

// start sets issue id doing, then moves the change back to at, which the
// store's clock cannot write.
func (s *site) start(id int64, at time.Time) {
	s.t.Helper()
	doing := store.StatusDoing
	if _, err := s.st.UpdateIssue(context.Background(), id, store.IssuePatch{Status: &doing}); err != nil {
		s.t.Fatal(err)
	}
	s.raw(`UPDATE changesets SET at = ? WHERE id = (SELECT MAX(changeset_id) FROM changes WHERE issue_id = ?)`, at.UTC().Format(time.RFC3339), id)
}

func TestDoneToday(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	sam := must(s.st.CreatePerson(context.Background(), store.NewPerson{Name: "Sam"}))
	s.pick(store.NewIssue{Title: "still to do"})
	s.pick(store.NewIssue{Title: "also to do"})
	// Picked and then closed, which clears the pick.
	done := store.Issue{ID: s.pick(store.NewIssue{Title: "wrapped up"})}
	closed := store.StatusDone
	if _, err := s.st.UpdateIssue(context.Background(), done.ID, store.IssuePatch{Status: &closed}); err != nil {
		t.Fatal(err)
	}
	dropped := addWork(t, s, store.NewIssue{Title: "let go", Status: store.StatusDropped, OwedTo: []int64{sam.ID}})
	yesterday := addWork(t, s, store.NewIssue{Title: "done before", Status: store.StatusDone})
	// The store stamps closing on its own clock; the site's day is 2026-10-26.
	s.raw("UPDATE issues SET closed_at = ? WHERE id = ?", "2026-10-26T09:00:00Z", done.ID)
	s.raw("UPDATE issues SET closed_at = ? WHERE id = ?", "2026-10-26T11:00:00Z", dropped.ID)
	s.raw("UPDATE issues SET closed_at = ? WHERE id = ?", "2026-10-25T11:00:00Z", yesterday.ID)
	closedRows := regexp.MustCompile(`(?s)<li class="closed-row">(.*?)</li>`)
	fold := func(body string) (string, []string) {
		f := between(body, `<details class="today__closed"`, `</details>`)
		var out []string
		for _, m := range closedRows.FindAllStringSubmatch(f, -1) {
			out = append(out, m[1])
		}
		return f, out
	}

	t.Run("Wrapped up today", func(t *testing.T) {
		body := s.get("/today").body
		f, closed := fold(body)
		if !strings.Contains(body, "2 picked") || len(rows(body)) != 2 {
			t.Errorf("the picks changed: %s", body)
		}
		if !strings.Contains(f, "Done and dropped, 2") || strings.Contains(between(body, `<details class="today__closed"`, `>`), " open") || len(closed) != 2 {
			t.Fatalf("fold: %s", f)
		}
		// Newest first: the drop came after the done.
		if !strings.Contains(closed[0], "let go") || !strings.Contains(closed[1], "wrapped up") {
			t.Errorf("order: %v", closed)
		}
		for _, row := range closed {
			if strings.Contains(row, "issue__action") || strings.Contains(row, "issue__detail") || strings.Contains(row, "popovertarget") || !strings.Contains(row, `class="status status--`) {
				t.Errorf("a closed row is more than its glyph, id and title: %s", row)
			}
		}
	})

	t.Run("One person's wrap-up", func(t *testing.T) {
		if _, closed := fold(s.get(fmt.Sprintf("/today?person=%d", sam.ID)).body); len(closed) != 1 || !strings.Contains(closed[0], "let go") {
			t.Errorf("fold for Sam: %v", closed)
		}
	})

	t.Run("Nothing wrapped up", func(t *testing.T) {
		if body := newSite(t).get("/today").body; strings.Contains(body, "today__closed") {
			t.Errorf("a fold with nothing in it: %s", body)
		}
	})
}

func TestDoneTodayDesignExample(t *testing.T) {
	t.Parallel()
	s := newSite(t)
	if err := s.st.Close(); err != nil {
		t.Fatal(err)
	}
	f := between(s.get("/design").body, `<details class="today__closed" open`, `</details>`)
	if strings.Count(f, `<li class="closed-row">`) != 2 || strings.Contains(f, "<a ") || strings.Contains(f, "<form") {
		t.Errorf("the design page's open fold: %s", f)
	}
}
