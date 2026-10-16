package links

import (
	"slices"
	"strings"
	"testing"
	"unicode"
)

var kinds = []Kind{GitHubPR, GitHubIssue, LinearIssue, SlackThread, File, URL}

// FuzzParse checks the guarantees every caller leans on: a ref is a key for
// matching the same thing however it was pasted, so it must be stable, one
// line and never empty.
func FuzzParse(f *testing.F) {
	for _, s := range []string{
		"https://github.com/acme/repo/pull/12",
		"https://github.com/Acme/Repo/pull/12/files",
		"https://github.com/acme/repo/issues/7#issuecomment-1",
		"https://linear.app/acme/issue/ABC-123/fix-the-thing",
		"https://acme.slack.com/archives/C0123/p1700000000123456?thread_ts=1699999999.000100",
		"/home/test/notes/plan.md",
		"~/notes/plan.md",
		"file:///home/test/notes/plan.md",
		"https://example.com/doc?x=1#section",
		"http://[::1]/x",
		// The rules add-cli-links set: leading zeros, an empty owner, repo
		// or channel, a thread_ts that is not one, an escaped line break and
		// a ref that would end in a space.
		"https://github.com/acme/repo/pull/012",
		"https://github.com/acme//pull/1",
		"https://github.com/acme/repo/pull/0",
		"https://acme.slack.com/archives//p1700000000123456",
		"https://acme.slack.com/archives/C0123/p1700000000123456?thread_ts=soon",
		"file:///home/test/a%0Ab.md",
		"/home/test/notes/plan.md ",
		"https://example.com/a? #b",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, in string) {
		t.Setenv("HOME", "/home/test")
		l, err := Parse(in)
		if err != nil {
			return
		}
		if !slices.Contains(kinds, l.Kind) {
			t.Fatalf("Parse(%q) kind %q is not a known kind", in, l.Kind)
		}
		if strings.TrimSpace(l.Ref) == "" {
			t.Fatalf("Parse(%q) ref %q is empty", in, l.Ref)
		}
		if strings.ContainsFunc(l.Ref, unicode.IsControl) || l.Ref != strings.TrimSpace(l.Ref) {
			t.Fatalf("Parse(%q) ref %q holds a control character or an edge space", in, l.Ref)
		}
		if l.URL != strings.TrimSpace(in) {
			t.Fatalf("Parse(%q) URL %q is not the input", in, l.URL)
		}
		again, err := Parse(l.URL)
		if err != nil || again != l {
			t.Fatalf("Parse(%q) = %+v, but parsing its URL again gives %+v, %v", in, l, again, err)
		}
		switch l.Kind {
		case GitHubPR, GitHubIssue:
			repo, num, ok := strings.Cut(l.Ref, "#")
			owner, name, ok2 := strings.Cut(repo, "/")
			if !ok || !ok2 || owner == "" || name == "" || num == "" || num[0] == '0' {
				t.Fatalf("Parse(%q) ref %q is not owner/repo#n", in, l.Ref)
			}
			if repo != strings.ToLower(repo) {
				t.Fatalf("Parse(%q) ref %q keeps upper case in owner/repo", in, l.Ref)
			}
		case SlackThread:
			channel, _, _ := strings.Cut(l.Ref, "/")
			if channel == "" {
				t.Fatalf("Parse(%q) ref %q has no channel", in, l.Ref)
			}
		case URL, File:
			// A ref that is itself a URL or path must name the same thing,
			// so a list filter given the ref finds the link.
			byRef, err := Parse(l.Ref)
			if err != nil || byRef.Kind != l.Kind || byRef.Ref != l.Ref {
				t.Fatalf("Parse(%q) ref %q parses again as %+v, %v", in, l.Ref, byRef, err)
			}
		}
	})
}
