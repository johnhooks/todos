// Package links turns a URL or path into a link kind and a canonical ref, so
// the same pull request, ticket or thread is recognised however it was pasted.
package links

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

type Kind string

const (
	GitHubPR    Kind = "github_pr"
	GitHubIssue Kind = "github_issue"
	LinearIssue Kind = "linear_issue"
	SlackThread Kind = "slack_thread"
	File        Kind = "file"
	URL         Kind = "url"
)

type Link struct {
	Kind Kind
	Ref  string
	URL  string // as given
}

var ErrNotALink = errors.New("not a URL or absolute path")

var (
	linearKey   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*-[0-9]+$`)
	slackPermal = regexp.MustCompile(`^p([0-9]{7,})$`)
	slackTS     = regexp.MustCompile(`^[0-9]+\.[0-9]{6}$`)
	githubRef   = regexp.MustCompile(`^([^/#\s]+/[^/#\s]+)#([0-9]+)$`)
)

// Parse recognises input. It never touches the network or the file system
// beyond resolving the home directory for ~/ paths.
func Parse(input string) (Link, error) {
	in := strings.TrimSpace(input)
	if in == "" || strings.ContainsFunc(in, unicode.IsControl) {
		return Link{}, ErrNotALink
	}
	l, err := parse(in)
	if err != nil {
		return Link{}, err
	}
	// The ref is a matching key, so it must survive being typed back in.
	// Decoded escapes can put a control character or an edge space in it,
	// and trimming would change which path or URL it names.
	if strings.ContainsFunc(l.Ref, unicode.IsControl) || l.Ref != strings.TrimSpace(l.Ref) {
		return Link{}, ErrNotALink
	}
	return l, nil
}

// Ref turns a URL, path or typed ref into the ref it names, so every place
// that finds a link matches the same way. A typed GitHub or Linear ref is
// written as Parse would write it; anything else is matched as given.
func Ref(input string) string {
	if l, err := Parse(input); err == nil {
		return l.Ref
	}
	in := strings.TrimSpace(input)
	if m := githubRef.FindStringSubmatch(in); m != nil {
		if n := strings.TrimLeft(m[2], "0"); n != "" {
			return strings.ToLower(m[1]) + "#" + n
		}
	}
	if linearKey.MatchString(in) {
		return strings.ToUpper(in)
	}
	return in
}

func parse(in string) (Link, error) {

	if strings.HasPrefix(in, "/") || strings.HasPrefix(in, "~/") {
		p, err := expandHome(in)
		if err != nil {
			return Link{}, err
		}
		return Link{Kind: File, Ref: filepath.Clean(p), URL: in}, nil
	}

	u, err := url.Parse(in)
	if err != nil {
		return Link{}, ErrNotALink
	}

	switch u.Scheme {
	case "file":
		if u.Path == "" || !strings.HasPrefix(u.Path, "/") {
			return Link{}, ErrNotALink
		}
		return Link{Kind: File, Ref: filepath.Clean(u.Path), URL: in}, nil
	case "http", "https":
	default:
		return Link{}, ErrNotALink
	}
	if u.Host == "" {
		return Link{}, ErrNotALink
	}

	host := strings.ToLower(u.Hostname())
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")

	switch {
	case host == "github.com" || host == "www.github.com":
		if len(parts) >= 4 && parts[0] != "" && parts[1] != "" && isNumber(parts[3]) && strings.TrimLeft(parts[3], "0") != "" {
			ref := strings.ToLower(parts[0]+"/"+parts[1]) + "#" + strings.TrimLeft(parts[3], "0")
			switch parts[2] {
			case "pull":
				return Link{Kind: GitHubPR, Ref: ref, URL: in}, nil
			case "issues":
				return Link{Kind: GitHubIssue, Ref: ref, URL: in}, nil
			}
		}
	case host == "linear.app":
		if len(parts) >= 3 && parts[1] == "issue" && linearKey.MatchString(parts[2]) {
			return Link{Kind: LinearIssue, Ref: strings.ToUpper(parts[2]), URL: in}, nil
		}
	case strings.HasSuffix(host, ".slack.com"):
		if len(parts) >= 3 && parts[0] == "archives" && parts[1] != "" {
			if m := slackPermal.FindStringSubmatch(parts[2]); m != nil {
				ts := m[1][:len(m[1])-6] + "." + m[1][len(m[1])-6:]
				// A reply's permalink names the reply; the thread is its root.
				if root := u.Query().Get("thread_ts"); slackTS.MatchString(root) {
					ts = root
				}
				return Link{Kind: SlackThread, Ref: parts[1] + "/" + ts, URL: in}, nil
			}
		}
	}

	u.Fragment = ""
	return Link{Kind: URL, Ref: u.String(), URL: in}, nil
}

func expandHome(p string) (string, error) {
	if !strings.HasPrefix(p, "~/") {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, p[2:]), nil
}

func isNumber(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
