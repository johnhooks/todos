package links

import (
	"errors"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	t.Setenv("HOME", "/home/test")

	tests := []struct {
		name     string
		input    string
		wantKind Kind
		wantRef  string
		wantErr  error
	}{
		{name: "pull request", input: "https://github.com/acme/repo/pull/12", wantKind: GitHubPR, wantRef: "acme/repo#12"},
		{name: "pull request tab and upper-case owner", input: "https://github.com/Acme/Repo/pull/12/files", wantKind: GitHubPR, wantRef: "acme/repo#12"},
		{name: "github issue", input: "https://github.com/acme/repo/issues/7", wantKind: GitHubIssue, wantRef: "acme/repo#7"},
		{name: "github issue with comment anchor", input: "https://github.com/acme/repo/issues/7#issuecomment-1", wantKind: GitHubIssue, wantRef: "acme/repo#7"},
		{name: "github repo page is a plain url", input: "https://github.com/acme/repo", wantKind: URL, wantRef: "https://github.com/acme/repo"},
		{name: "linear issue", input: "https://linear.app/acme/issue/ABC-123", wantKind: LinearIssue, wantRef: "ABC-123"},
		{name: "linear issue with slug", input: "https://linear.app/acme/issue/ABC-123/fix-the-thing", wantKind: LinearIssue, wantRef: "ABC-123"},
		{name: "linear key upper-cased", input: "https://linear.app/acme/issue/abc-9", wantKind: LinearIssue, wantRef: "ABC-9"},
		{name: "slack message", input: "https://acme.slack.com/archives/C0123/p1700000000123456", wantKind: SlackThread, wantRef: "C0123/1700000000.123456"},
		{name: "slack reply uses thread root", input: "https://acme.slack.com/archives/C0123/p1700000000123456?thread_ts=1699999999.000100&cid=C0123", wantKind: SlackThread, wantRef: "C0123/1699999999.000100"},
		{name: "absolute path", input: "/home/test/notes/plan.md", wantKind: File, wantRef: "/home/test/notes/plan.md"},
		{name: "home path", input: "~/notes/plan.md", wantKind: File, wantRef: "/home/test/notes/plan.md"},
		{name: "file url", input: "file:///home/test/notes/plan.md", wantKind: File, wantRef: "/home/test/notes/plan.md"},
		{name: "path is cleaned", input: "/home/test/notes/../plan.md", wantKind: File, wantRef: "/home/test/plan.md"},
		{name: "other url drops fragment", input: "https://example.com/doc?x=1#section", wantKind: URL, wantRef: "https://example.com/doc?x=1"},
		{name: "surrounding space ignored", input: "  https://example.com/a  ", wantKind: URL, wantRef: "https://example.com/a"},
		{name: "leading zeros dropped", input: "https://github.com/acme/repo/pull/012", wantKind: GitHubPR, wantRef: "acme/repo#12"},
		{name: "github url without a repo", input: "https://github.com/acme//pull/1", wantKind: URL, wantRef: "https://github.com/acme//pull/1"},
		{name: "github number zero", input: "https://github.com/acme/repo/pull/00", wantKind: URL, wantRef: "https://github.com/acme/repo/pull/00"},
		{name: "slack url without a channel", input: "https://acme.slack.com/archives//p1700000000123456", wantKind: URL, wantRef: "https://acme.slack.com/archives//p1700000000123456"},
		{name: "thread timestamp that is not one", input: "https://acme.slack.com/archives/C0123/p1700000000123456?thread_ts=soon", wantKind: SlackThread, wantRef: "C0123/1700000000.123456"},
		{name: "error on line break", input: "/home/test/a\nb.md", wantErr: ErrNotALink},
		{name: "error on other control character", input: "https://example.com/a\x00b", wantErr: ErrNotALink},
		{name: "error on escaped line break", input: "file:///home/test/a%0Ab.md", wantErr: ErrNotALink},
		{name: "error on path ending in a space", input: "/ /", wantErr: ErrNotALink},
		{name: "error on url ref ending in a space", input: "http://00? #", wantErr: ErrNotALink},
		{name: "error on plain text", input: "see the thing", wantErr: ErrNotALink},
		{name: "error on empty input", input: "   ", wantErr: ErrNotALink},
		{name: "error on relative path", input: "notes/plan.md", wantErr: ErrNotALink},
		{name: "error on other scheme", input: "ftp://example.com/x", wantErr: ErrNotALink},
		{name: "error on url without host", input: "https:///x", wantErr: ErrNotALink},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Parse() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.Kind != tt.wantKind || got.Ref != tt.wantRef {
				t.Errorf("Parse() = %s %q, want %s %q", got.Kind, got.Ref, tt.wantKind, tt.wantRef)
			}
			if got.URL != strings.TrimSpace(tt.input) {
				t.Errorf("Parse() URL = %q, want the input", got.URL)
			}
		})
	}
}

func TestRef(t *testing.T) {
	t.Setenv("HOME", "/home/test")

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "pull request url", input: "https://github.com/Acme/Repo/pull/12/files", want: "acme/repo#12"},
		{name: "linear url", input: "https://linear.app/acme/issue/abc-123/slug", want: "ABC-123"},
		{name: "home path", input: "~/notes/plan.md", want: "/home/test/notes/plan.md"},
		{name: "typed github ref", input: "acme/repo#12", want: "acme/repo#12"},
		{name: "typed github ref in another case", input: "ACME/Repo#12", want: "acme/repo#12"},
		{name: "typed github ref with leading zeros", input: "acme/repo#012", want: "acme/repo#12"},
		{name: "typed github ref of zero stays as given", input: "acme/repo#0", want: "acme/repo#0"},
		{name: "typed linear key", input: "ABC-123", want: "ABC-123"},
		{name: "typed linear key in lower case", input: " abc-123 ", want: "ABC-123"},
		{name: "slack ref", input: "C0123/1700000000.123456", want: "C0123/1700000000.123456"},
		{name: "plain string", input: "  see the thing ", want: "see the thing"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Ref(tt.input); got != tt.want {
				t.Errorf("Ref(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
