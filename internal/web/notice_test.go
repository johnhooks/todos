package web

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"
)

func renderNotice(t *testing.T, n noticeData) string {
	t.Helper()
	var b bytes.Buffer
	if err := notice(n).Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestNotice(t *testing.T) {
	t.Parallel()

	t.Run("One markup contract", func(t *testing.T) {
		got := renderNotice(t, noticeData{Title: "<b>Down</b>", Message: "a & b", Failure: true, Retry: true})
		for _, want := range []string{
			`<dialog class="notice notice--failure" aria-labelledby="notice-title" aria-describedby="notice-message">`,
			`<h2 class="notice__title" id="notice-title">&lt;b&gt;Down&lt;/b&gt;</h2>`,
			`<p class="notice__message" id="notice-message">a &amp; b</p>`,
			`<form class="notice__actions" method="dialog">`,
			`<button class="notice__button" value="retry">Retry</button>`,
			`<button class="notice__button" value="close" autofocus>Close</button>`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("lacks %s:\n%s", want, got)
			}
		}
		plain := renderNotice(t, noticeData{Title: "t", Message: "m", Open: true})
		if strings.Contains(plain, "Retry") || strings.Contains(plain, "notice--failure") || !strings.Contains(plain, " open") || strings.Contains(plain, "autofocus") {
			t.Errorf("an open notice with no retry or failure:\n%s", plain)
		}
	})
}

func TestNoticeStyle(t *testing.T) {
	t.Parallel()
	css := cssComment.ReplaceAllString(newSite(t).get("/assets/site.css").body, "")

	t.Run("Flat", func(t *testing.T) {
		if m := regexp.MustCompile(`(?:box|text)-shadow|transition|animation`).FindString(css); m != "" {
			t.Errorf("the stylesheet uses %s; the design system draws no shadow and no motion", m)
		}
	})

	t.Run("A failure is dashed", func(t *testing.T) {
		rule := regexp.MustCompile(`\.notice--failure\s*\{[^}]*\}`).FindString(css)
		if !strings.Contains(rule, "border-style: dashed") {
			t.Errorf("the failure rule is %q", rule)
		}
	})
}
