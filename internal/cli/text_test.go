package cli

import (
	"database/sql"
	"os"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

// storeRaw writes rows the way a database from before the text rules may
// hold them, bypassing the store's checks.
func storeRaw(t *testing.T, stmts ...string) {
	t.Helper()
	db, err := sql.Open("sqlite", os.Getenv("TODOS_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range stmts {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
}

const (
	esc = "\x1b[2K"
	rlo = "\u202e"
)

func TestTextOutputEscapes(t *testing.T) {
	newDB(t)
	mustRun(t, "project", "add", "Billing")
	mustRun(t, "add", "parent", "--project", "Billing")
	mustRun(t, "add", "child", "--parent", "1")
	mustRun(t, "add", "blocker")
	mustRun(t, "relate", "1", "--blocked-by", "3")
	mustRun(t, "label", "1", "review")
	mustRun(t, "comment", "1", "ok")
	mustRun(t, "link", "1", "https://example.com/a")
	addPeople(t, "QA")
	mustRun(t, "wait", "1", "--on", "QA")
	mustRun(t, "edit", "1", "--owed-to", "QA")
	hostile := "'x' || char(27) || '[2K' || char(9) || 'y' || char(8238) || 'z'"
	storeRaw(t,
		`UPDATE issues SET title = `+hostile+`, source = `+hostile+`,
			notes = 'line one' || char(10) || `+hostile+` WHERE id IN (1, 3)`,
		`UPDATE people SET name = `+hostile+``,
		`UPDATE projects SET name = `+hostile+`, description = `+hostile+``,
		`UPDATE labels SET name = `+hostile+``,
		`UPDATE comments SET body = `+hostile+``,
		`UPDATE links SET ref = `+hostile+`, url = `+hostile+`, state = `+hostile+``,
	)

	for _, argv := range [][]string{
		{"list"}, {"list", "--all"}, {"show", "1"}, {"show", "2"}, {"show", "3"},
		{"labels"}, {"project", "list"}, {"project", "show", "1"},
	} {
		t.Run(strings.Join(argv, " "), func(t *testing.T) {
			out := mustRun(t, argv...).stdout
			if strings.ContainsAny(out, "\x1b\u202e") {
				t.Errorf("output holds a raw control:\n%q", out)
			}
			if !strings.Contains(out, `x\x1b[2K\x09y\u202ez`) {
				t.Errorf("output lacks the escaped value:\n%s", out)
			}
		})
	}

	t.Run("escape stored before the rules", func(t *testing.T) {
		out := mustRun(t, "list", "--all").stdout
		var row string
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(l, "1 ") {
				row = l
			}
		}
		if !strings.Contains(row, "waiting") || !strings.Contains(row, `x\x1b[2K`) || !strings.Contains(row, "project ") {
			t.Errorf("row = %q, want status, escaped title and details intact", row)
		}
	})

	t.Run("JSON unchanged", func(t *testing.T) {
		got := decode[issueDetailOut](t, mustRun(t, "show", "1", "--json").stdout)
		if want := "x" + esc + "\ty" + rlo + "z"; got.Title != want || got.Comments[0].Body != want {
			t.Errorf("title %q, comment %q; want %q", got.Title, got.Comments[0].Body, want)
		}
	})

	t.Run("error message", func(t *testing.T) {
		r := run(t, "unlink", "1", "a"+esc+"b")
		if r.code != 1 || strings.Contains(r.stderr, "\x1b") || !strings.Contains(r.stderr, `a\x1b[2Kb`) {
			t.Errorf("exit %d, stderr %q; want 1 with the ref escaped", r.code, r.stderr)
		}
	})
}

func TestClean(t *testing.T) {
	tests := []struct {
		name, in, want, wantText string
	}{
		{name: "plain", in: "Reply on ABC-123", want: "Reply on ABC-123", wantText: "Reply on ABC-123"},
		{name: "emoji and accents", in: "Équipe 👩\u200d💻", want: "Équipe 👩\u200d💻", wantText: "Équipe 👩\u200d💻"},
		{name: "escape sequence", in: "a\x1b]0;x\x07", want: `a\x1b]0;x\x07`, wantText: `a\x1b]0;x\x07`},
		{name: "tab and line break", in: "a\tb\nc", want: `a\x09b\x0ac`, wantText: "a\tb\nc"},
		{name: "C1 and DEL", in: "a\u0085\x7f", want: `a\x85\x7f`, wantText: `a\x85\x7f`},
		{name: "direction controls", in: "a\u202eb\u2067c\u2028", want: `a\u202eb\u2067c\u2028`, wantText: `a\u202eb\u2067c\u2028`},
		{name: "invalid UTF-8", in: "a\xff\xfe", want: `a\xff\xfe`, wantText: `a\xff\xfe`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := clean(tt.in); got != tt.want {
				t.Errorf("clean(%q) = %q, want %q", tt.in, got, tt.want)
			}
			if got := cleanText(tt.in); got != tt.wantText {
				t.Errorf("cleanText(%q) = %q, want %q", tt.in, got, tt.wantText)
			}
		})
	}
}
