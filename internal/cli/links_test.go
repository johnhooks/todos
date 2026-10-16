package cli

import (
	"slices"
	"strings"
	"testing"
)

const (
	prURL     = "https://github.com/acme/repo/pull/12"
	ticketURL = "https://linear.app/acme/issue/ABC-123"
)

func linkRefs(ls []linkOut) []string {
	var out []string
	for _, l := range ls {
		out = append(out, l.Ref)
	}
	return out
}

func showLinks(t *testing.T, id int64) []string {
	t.Helper()
	return linkRefs(decode[issueDetailOut](t, mustRun(t, "show", itoa(id), "--json").stdout).Links)
}

func TestLinkCommands(t *testing.T) {
	tests := []struct {
		name       string
		setup      []string // links on the issue before argv runs
		argv       func(id string) []string
		wantCode   int
		wantRefs   []string
		wantStdout []string
		wantStderr []string
	}{
		{
			name:       "link from the command line",
			argv:       func(id string) []string { return []string{"link", id, prURL, ticketURL} },
			wantRefs:   []string{"acme/repo#12", "ABC-123"},
			wantStdout: []string{"github_pr", "acme/repo#12", "linear_issue", "ABC-123", prURL},
		},
		{
			name:       "one bad link",
			argv:       func(id string) []string { return []string{"link", id, prURL, "see the thing"} },
			wantCode:   1,
			wantRefs:   []string{"acme/repo#12"},
			wantStdout: []string{"acme/repo#12"},
			wantStderr: []string{`todos: Link "see the thing" is not a URL or an absolute path.`},
		},
		{
			name:       "same ref twice",
			setup:      []string{prURL},
			argv:       func(id string) []string { return []string{"link", id, prURL + "/files"} },
			wantCode:   1,
			wantRefs:   []string{"acme/repo#12"},
			wantStderr: []string{"already links to acme/repo#12"},
		},
		{
			name:       "unlink by ref",
			setup:      []string{prURL, ticketURL},
			argv:       func(id string) []string { return []string{"unlink", id, "acme/repo#12"} },
			wantRefs:   []string{"ABC-123"},
			wantStdout: []string{"ABC-123"},
		},
		{
			name:       "unlink by url and lower-case key",
			setup:      []string{prURL, ticketURL},
			argv:       func(id string) []string { return []string{"unlink", id, prURL + "/files", "abc-123"} },
			wantStdout: []string{"No links."},
		},
		{
			name:       "unlink a link the issue lacks",
			setup:      []string{prURL},
			argv:       func(id string) []string { return []string{"unlink", id, "ABC-123"} },
			wantCode:   1,
			wantRefs:   []string{"acme/repo#12"},
			wantStdout: []string{"acme/repo#12"},
			wantStderr: []string{"todos: Issue 1 has no link to ABC-123."},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newDB(t)
			is := addJSON(t, "Review acme/repo#12")
			id := itoa(is.ID)
			if len(tt.setup) > 0 {
				mustRun(t, append([]string{"link", id}, tt.setup...)...)
			}
			r := run(t, tt.argv(id)...)
			if r.code != tt.wantCode {
				t.Fatalf("exit = %d, want %d; stderr %s", r.code, tt.wantCode, r.stderr)
			}
			for _, w := range tt.wantStdout {
				if !strings.Contains(r.stdout, w) {
					t.Errorf("stdout lacks %q:\n%s", w, r.stdout)
				}
			}
			for _, w := range tt.wantStderr {
				if !strings.Contains(r.stderr, w) {
					t.Errorf("stderr lacks %q:\n%s", w, r.stderr)
				}
			}
			if got := showLinks(t, is.ID); !slices.Equal(got, tt.wantRefs) {
				t.Errorf("links = %v, want %v", got, tt.wantRefs)
			}
		})
	}
}

func TestLinkIssueChecks(t *testing.T) {
	tests := []struct {
		name       string
		argv       []string
		wantStderr string
	}{
		{name: "missing issue", argv: []string{"link", "99", prURL, ticketURL}, wantStderr: "todos: Issue 99 does not exist.\n"},
		{name: "missing issue on unlink", argv: []string{"unlink", "99", "acme/repo#12", "ABC-123"}, wantStderr: "todos: Issue 99 does not exist.\n"},
		{name: "deleted issue", argv: []string{"link", "1", prURL, ticketURL}, wantStderr: "todos: Issue 1 is deleted.\n"},
		{name: "deleted issue on unlink", argv: []string{"unlink", "1", "acme/repo#12", "ABC-123"}, wantStderr: "todos: Issue 1 is deleted.\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newDB(t)
			addJSON(t, "x", "--link", prURL)
			mustRun(t, "rm", "1")
			r := run(t, tt.argv...)
			if r.code != 1 || r.stderr != tt.wantStderr || r.stdout != "" {
				t.Errorf("exit %d, stdout %q, stderr %q; want 1, nothing and %q", r.code, r.stdout, r.stderr, tt.wantStderr)
			}
		})
	}
}

func TestLinksAsJSON(t *testing.T) {
	newDB(t)
	is := addJSON(t, "x")
	got := decode[[]linkOut](t, mustRun(t, "link", itoa(is.ID), prURL, "--json").stdout)
	if len(got) != 1 || got[0].Kind != "github_pr" || got[0].Ref != "acme/repo#12" || got[0].URL != prURL || got[0].ID == 0 {
		t.Errorf("links = %+v", got)
	}
	if out := mustRun(t, "unlink", itoa(is.ID), "acme/repo#12", "--json").stdout; strings.TrimSpace(out) != "[]" {
		t.Errorf("links after unlink = %s, want []", out)
	}
}

func TestAddWithLinks(t *testing.T) {
	t.Run("add with links", func(t *testing.T) {
		newDB(t)
		is := addJSON(t, "Review acme/repo#12", "--link", prURL, "--link", ticketURL)
		if got := showLinks(t, is.ID); !slices.Equal(got, []string{"acme/repo#12", "ABC-123"}) {
			t.Errorf("links = %v", got)
		}
	})
	t.Run("add with a bad link", func(t *testing.T) {
		newDB(t)
		r := run(t, "add", "Review acme/repo#12", "--link", prURL, "--link", "see the thing")
		if r.code != 1 || !strings.Contains(r.stderr, `"see the thing"`) || r.stdout != "" {
			t.Errorf("exit %d, stdout %q, stderr %q; want 1 naming the link", r.code, r.stdout, r.stderr)
		}
		if got := listJSON(t, "--all"); len(got) != 0 {
			t.Errorf("issues = %v, want none", titles(got))
		}
	})
}
