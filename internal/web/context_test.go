package web

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"todos/internal/query"
	"todos/internal/store"
)

// inOrder fails unless every part is in body, each after the one before.
func inOrder(t *testing.T, body string, parts ...string) {
	t.Helper()
	at := 0
	for _, p := range parts {
		i := strings.Index(body[at:], p)
		if i < 0 {
			t.Errorf("%q is missing or out of order in:\n%s", p, body)
			return
		}
		at += i + len(p)
	}
}

func TestIssueContext(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("A full issue", func(t *testing.T) {
		s := newSite(t)
		sam, err := s.st.CreatePerson(ctx, store.NewPerson{Name: "Sam"})
		if err != nil {
			t.Fatal(err)
		}
		project, err := s.st.CreateProject(ctx, store.NewProject{Name: "Launch"})
		if err != nil {
			t.Fatal(err)
		}
		parent := addWork(t, s, store.NewIssue{Title: "ship it"})
		blocker := addWork(t, s, store.NewIssue{Title: "sign off"})
		is := addWork(t, s, store.NewIssue{
			Title: "review the draft", Notes: "check the pricing table", Priority: store.PriorityHigh,
			ProjectID: &project.ID, ParentID: parent.ID, DueOn: "2026-11-01", Source: "~/Projects/ideas",
			WaitingOn: []int64{sam.ID}, Labels: []string{"review"},
			Links: []string{"https://github.com/acme/app/pull/12"},
		})
		sub := addWork(t, s, store.NewIssue{Title: "send notes", ParentID: is.ID})
		if err := s.st.AddRelation(ctx, blocker.ID, store.RelationBlocks, is.ID); err != nil {
			t.Fatal(err)
		}
		s.raw(`UPDATE links SET title = 'Add pricing', state = 'open' WHERE issue_id = ?`, is.ID)
		first, err := s.st.AddComment(ctx, is.ID, "first thought")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.st.AddComment(ctx, is.ID, "second thought"); err != nil {
			t.Fatal(err)
		}
		cur, err := s.st.GetIssue(ctx, is.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.st.EditComment(ctx, first.ID, store.CommentPatch{Body: "first thought, revised", IfRevision: &cur.Revision}); err != nil {
			t.Fatal(err)
		}
		cur, _ = s.st.GetIssue(ctx, is.ID)

		a := s.get("/issues/" + strconv.FormatInt(is.ID, 10) + "/context")
		if a.status != http.StatusOK || a.header.Get("Content-Type") != "text/plain; charset=utf-8" ||
			a.header.Get("X-Content-Type-Options") != "nosniff" || a.header.Get("Content-Security-Policy") != "default-src 'none'" {
			t.Fatalf("answered %d, headers %v", a.status, a.header)
		}
		inOrder(t, a.body,
			"# review the draft (#"+strconv.FormatInt(is.ID, 10)+")",
			"status: waiting", "priority: high", "project: Launch", "labels: review", "due: 2026-11-01",
			"source: ~/Projects/ideas", "waiting on: Sam",
			"## Notes", "check the pricing table",
			"## Parent", "ship it (open)",
			"## Sub-issues", "send notes (open)",
			"## Links", "github_pr", `"Add pricing" (open)`,
			"## Relations", "blocked_by #"+strconv.FormatInt(blocker.ID, 10)+" sign off (open)",
			"## Comments", "first thought, revised", "second thought",
			"revision "+strconv.FormatInt(cur.Revision, 10)+". Read it with get_todo and change it with update_todo.\n")
		if !regexp.MustCompile(`### \d{4}-\d{2}-\d{2}, edited \d{4}-\d{2}-\d{2}\n\nfirst thought, revised\n\n### \d{4}-\d{2}-\d{2}\n\nsecond thought\n`).MatchString(a.body) {
			t.Errorf("the comments are not oldest first with the edit marked:\n%s", a.body)
		}
		if !strings.HasSuffix(a.body, "\n") || strings.Contains(a.body, sub.Title+" (done)") {
			t.Errorf("unexpected text:\n%s", a.body)
		}
	})

	t.Run("A bare issue", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "just this"})
		a := s.get("/issues/" + strconv.FormatInt(is.ID, 10) + "/context")
		want := "# just this (#" + strconv.FormatInt(is.ID, 10) + ")\n\nstatus: open\n\n---\ntodos issue " +
			strconv.FormatInt(is.ID, 10) + ", revision " + strconv.FormatInt(is.Revision, 10) + ". Read it with get_todo and change it with update_todo.\n"
		if a.status != http.StatusOK || a.body != want {
			t.Errorf("answered %d:\n%q\nwant\n%q", a.status, a.body, want)
		}
	})

	t.Run("Stored text is not altered", func(t *testing.T) {
		s := newSite(t)
		notes := "## not a heading <b>bold</b> & more\n\n" + strings.Repeat("long line ", 500) + "\n- [ ] item"
		is := addWork(t, s, store.NewIssue{Title: "<i>title</i>", Notes: notes})
		a := s.get("/issues/" + strconv.FormatInt(is.ID, 10) + "/context")
		if !strings.Contains(a.body, "# <i>title</i> (#") || !strings.Contains(a.body, "\n## Notes\n\n"+notes+"\n") {
			t.Errorf("the stored text was altered:\n%s", a.body)
		}
	})

	t.Run("Deleted comment", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "talked about"})
		if _, err := s.st.AddComment(ctx, is.ID, "keep this"); err != nil {
			t.Fatal(err)
		}
		gone, err := s.st.AddComment(ctx, is.ID, "drop this")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.st.DeleteComment(ctx, gone.ID); err != nil {
			t.Fatal(err)
		}
		body := s.get("/issues/" + strconv.FormatInt(is.ID, 10) + "/context").body
		if !strings.Contains(body, "keep this") || strings.Contains(body, "drop this") {
			t.Errorf("answered:\n%s", body)
		}
	})

	t.Run("Unknown issue", func(t *testing.T) {
		if a := newSite(t).get("/issues/9999/context"); !notFoundPage(a, "/issues/9999/context") {
			t.Errorf("answered %d %q: %s", a.status, a.header.Get("Content-Type"), a.body)
		}
	})

	t.Run("Deleted issue", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "gone"})
		if err := s.st.DeleteIssue(ctx, is.ID); err != nil {
			t.Fatal(err)
		}
		path := "/issues/" + strconv.FormatInt(is.ID, 10) + "/context"
		if a := s.get(path); !notFoundPage(a, path) {
			t.Errorf("answered %d %q: %s", a.status, a.header.Get("Content-Type"), a.body)
		}
	})

	t.Run("Malformed id", func(t *testing.T) {
		s := newSite(t)
		for _, id := range []string{"abc", "0", "-3", "1.5"} {
			a := s.get("/issues/" + id + "/context")
			if a.status != http.StatusBadRequest || !isHTML(a) || !strings.Contains(a.body, "id: must be a positive whole number") {
				t.Errorf("%s answered %d %q: %s", id, a.status, a.header.Get("Content-Type"), a.body)
			}
		}
	})

	t.Run("Reading changes nothing", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "read only"})
		before, err := s.st.History(ctx, query.View{PerPage: query.EveryMatch})
		if err != nil {
			t.Fatal(err)
		}
		s.get("/issues/" + strconv.FormatInt(is.ID, 10) + "/context")
		after, err := s.st.History(ctx, query.View{PerPage: query.EveryMatch})
		if err != nil {
			t.Fatal(err)
		}
		cur, err := s.st.GetIssue(ctx, is.ID)
		if err != nil {
			t.Fatal(err)
		}
		if cur.Revision != is.Revision || len(after.Items) != len(before.Items) {
			t.Errorf("revision %d to %d, history %d to %d entries", is.Revision, cur.Revision, len(before.Items), len(after.Items))
		}
	})

	t.Run("Other methods", func(t *testing.T) {
		s := newSite(t)
		is := addWork(t, s, store.NewIssue{Title: "post it"})
		a := s.do("POST", "/issues/"+strconv.FormatInt(is.ID, 10)+"/context")
		if a.status != http.StatusMethodNotAllowed || a.header.Get("Allow") != "GET, HEAD" {
			t.Errorf("answered %d, Allow %q", a.status, a.header.Get("Allow"))
		}
	})
}

func TestIssueActions(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newSite(t)
	picked := s.pick(store.NewIssue{Title: "picked"})
	backlog := addWork(t, s, store.NewIssue{Title: "backlog"})
	someday := addWork(t, s, store.NewIssue{Title: "someday", Status: store.StatusSomeday})
	_ = ctx

	t.Run("Actions on every issue", func(t *testing.T) {
		for _, tt := range []struct {
			path string
			id   int64
		}{{"/today", picked}, {"/backlog", backlog.ID}, {"/someday", someday.ID}} {
			a := s.get(tt.path)
			row, ok := rows(a.body)[tt.id]
			href := `href="/issues/` + strconv.FormatInt(tt.id, 10) + `/context"`
			if !ok || !strings.Contains(row, `<span class="issue__actions">`) || !strings.Contains(row, `<a class="issue__action" `+href) ||
				!strings.Contains(row, `<span class="issue__action-name">Copy context</span>`) || !strings.Contains(row, `title="Copy context"`) {
				t.Errorf("%s: the row holds no copy-context action: %s", tt.path, row)
			}
			if !strings.Contains(a.body, `<script src="/assets/copy.js" defer></script>`) {
				t.Errorf("%s loads no copy script", tt.path)
			}
		}
	})

	t.Run("No inline script", func(t *testing.T) {
		inline := regexp.MustCompile(`(?s)<script(?:[^>]*)>[^<]`)
		handler := regexp.MustCompile(`(?i)\son[a-z]+=`)
		src := regexp.MustCompile(`<script[^>]*\ssrc="([^"]*)"`)
		for _, path := range []string{"/today", "/backlog", "/someday", "/design", "/nowhere", "/design/experiments/shell"} {
			body := s.get(path).body
			if inline.MatchString(body) || handler.MatchString(body) {
				t.Errorf("%s holds inline script:\n%s", path, body)
			}
			for _, m := range src.FindAllStringSubmatch(body, -1) {
				if !strings.HasPrefix(m[1], "/assets/") {
					t.Errorf("%s loads a script from %s", path, m[1])
				}
			}
		}
	})

	t.Run("The script is served", func(t *testing.T) {
		if a := s.get("/assets/copy.js"); a.status != http.StatusOK || !strings.Contains(a.header.Get("Content-Type"), "javascript") {
			t.Errorf("answered %d %q", a.status, a.header.Get("Content-Type"))
		}
	})
}
