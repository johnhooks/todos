package web

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"
)

func renderConfirm(t *testing.T, c confirmData) string {
	t.Helper()
	var b bytes.Buffer
	if err := confirm(c).Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestConfirm(t *testing.T) {
	t.Parallel()
	live := confirmData{
		ID: "c", Title: "Mark done", Message: "It leaves every list.", CommentLabel: "Comment, optional",
		Action: "/issues/7/status", Fields: []confirmField{{"status", "done"}, {"next", "/today"}},
		Target: "#panel", ConfirmLabel: "Mark done",
	}

	t.Run("One markup contract", func(t *testing.T) {
		got := renderConfirm(t, live)
		for _, want := range []string{
			`<dialog class="confirm" aria-labelledby="c-title" aria-describedby="c-message" closedby="any">`,
			`<h2 class="confirm__title" id="c-title">Mark done</h2>`,
			`<p class="confirm__message" id="c-message">It leaves every list.</p>`,
			`<form class="confirm__form" method="post" action="/issues/7/status" hx-boost="true" hx-target="#panel" hx-swap="outerHTML" hx-push-url="false" hx-disabled-elt="find button[value=cancel], find button[value=confirm]" hx-sync="#panel:replace">`,
			`<input type="hidden" name="status" value="done"> <input type="hidden" name="next" value="/today">`,
			`<label class="confirm__label" for="c-comment">Comment, optional</label>`,
			`<textarea class="confirm__comment" id="c-comment" name="comment" rows="3"></textarea>`,
			// htmx swallows every submit of the boosted form, so Cancel must
			// belong to a form of its own that closes the dialog.
			`<form id="c-cancel" method="dialog"></form>`,
			`<button class="confirm__button" type="submit" form="c-cancel" value="cancel">Cancel</button>`,
			`<button class="confirm__button" type="submit" value="confirm">Mark done</button>`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("lacks %s:\n%s", want, got)
			}
		}
		if strings.Count(got, "hx-boost") != 1 {
			t.Errorf("not one boosted form:\n%s", got)
		}
	})

	t.Run("No comment field", func(t *testing.T) {
		c := live
		c.CommentLabel = ""
		if got := renderConfirm(t, c); strings.Contains(got, "<textarea") || strings.Contains(got, "<label") {
			t.Errorf("a field with no label asked for:\n%s", got)
		}
	})

	t.Run("Inert", func(t *testing.T) {
		c := live
		c.Inert, c.Open = true, true
		got := renderConfirm(t, c)
		if !strings.Contains(got, `<form class="confirm__form" method="dialog">`) || strings.Contains(got, "action=") || strings.Contains(got, "hx-") ||
			!strings.Contains(got, `value="confirm" disabled>`) || !strings.Contains(got, " open>") {
			t.Errorf("an inert confirm that can post:\n%s", got)
		}
	})

	t.Run("Text is text", func(t *testing.T) {
		c := live
		c.Title, c.Message, c.CommentLabel = "<b>t</b>", "<i>m</i>", "<u>l</u>"
		got := renderConfirm(t, c)
		for _, want := range []string{"&lt;b&gt;t&lt;/b&gt;", "&lt;i&gt;m&lt;/i&gt;", "&lt;u&gt;l&lt;/u&gt;"} {
			if !strings.Contains(got, want) {
				t.Errorf("lacks %s:\n%s", want, got)
			}
		}
		if strings.Contains(got, "<b>") || strings.Contains(got, "<i>") || strings.Contains(got, "<u>") {
			t.Errorf("markup got through:\n%s", got)
		}
	})
}

func TestConfirmStyle(t *testing.T) {
	t.Parallel()
	css := cssComment.ReplaceAllString(newSite(t).get("/assets/site.css").body, "")

	// Shadow and motion are refused for the whole sheet by TestNoticeStyle.
	t.Run("Never the alert colour", func(t *testing.T) {
		rules := regexp.MustCompile(`\.confirm[^{]*\{[^}]*\}`).FindAllString(css, -1)
		if len(rules) == 0 {
			t.Fatal("no confirm rules")
		}
		for _, r := range rules {
			if strings.Contains(r, "--color-alert") || strings.Contains(r, "--color-accent") {
				t.Errorf("a confirm rule uses a signal colour: %s", r)
			}
		}
	})
}
