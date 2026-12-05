## Context

`add-htmx` boosts the pick and unpick forms and swaps the panel (`hx-target="closest section"`, `outerHTML`). A review of it found three gaps, all in the boosted path: the swap drops focus because the focused button is replaced; two requests can race, and the same button can be activated twice while one is in flight; and a request that gets no response (server down, network failure) does nothing visible. Observed in the pinned htmx 2.0.11 source and the browser check: a failed request fires `htmx:sendError` (or `htmx:timeout`) on the form and swaps nothing; an error status is a response and is swapped (the pages configure that); `hx-disabled-elt` disables the named elements while a request from the element is in flight and restores them when it ends in any way; `hx-sync` with `replace` aborts the in-flight request the new one supersedes; the default request timeout is 0, which never ends a hung request.

The policy stays `script-src 'self'`; an experiment's page allows no script and inline styles; the design page loads the page scripts. Existing parts: the `problem` section answers a refused request in place of the panel; icons are Lucide; state on a coloured item is a thin dashed edge in its own deeper shade, never alert red.

## Goals / Non-Goals

**Goals:**
- Keep a keyboard or screen-reader user's place after a swap.
- No double post, no stale overwrite, and a visible, recoverable outcome when no answer comes.
- One notice part that the server and script both make from one markup, so they cannot drift.

**Non-Goals:**
- Changing how an error status is shown (still the section in place of the panel).
- Notices for anything but a failed boosted request, offline queueing, or retrying by itself.
- New htmx extensions or any other htmx attribute beyond the three on the forms.

## Decisions

### Disabled while in flight, by htmx

The forms carry `hx-disabled-elt="find button"`. htmx disables the button when the request starts and enables it when the request ends: answered, refused, failed or timed out, which is the release on failure that is wanted, with no script of ours. The timeout is the htmx config's `timeout`, 15000, so a hung request ends as a failure and releases the button. A disabled button draws as the design system's disabled action (a dashed outline), which also reads as "working"; no new state is drawn. Rejected: a script that disables on click and re-enables on a timer, which is a second, worse copy of what the library does by its own events.

### Synchronise per panel

The forms carry `hx-sync="closest section:replace"`: a new request from any form in the panel aborts the one in flight and its answer is dropped, so the panel shown is always the answer to the latest request. Aborting does not cancel the server write, which is wanted: both picks happen; only the stale panel is dropped. With the button disabled the same row cannot repeat; sync covers two different rows.

### Focus and announce, in a small script

`/assets/swap.js` listens on the document for htmx's `htmx:afterSwap` for a request that came from a pick form (`.issue__form`), finds the page's panel (the `main` section the swap put in place), and:
- calls `focus({preventScroll: true})` on it. Panels (`today`, `work-list`, `problem`) carry `tabindex="-1"` in their templates so they can take focus without joining the tab order, and the stylesheet draws the existing focus ring on them when focused by keyboard;
- sets the text of a polite status region the application layout holds outside the panel, to the panel's heading and count (for example "Backlog, 30 found", or the error heading), so it is announced. The region is cleared first so a repeated identical text still announces.

Why a script, not htmx: htmx keeps focus only for elements with an id, and the focused element is gone; and a swapped region cannot announce itself. Why the status region is outside the panel: the panel is replaced, and a live region that is replaced is not reliably announced. Rejected: an id on the panel (the design page draws many panels, so ids repeat) and `aria-live` on the panel.

### The notice: one component, two ways to make it

A templ component `notice(n noticeData)` renders:

```
<dialog class="notice" aria-labelledby=… aria-describedby=…>
  <h2 class="notice__title">…</h2>
  <p class="notice__message">…</p>
  <form method="dialog" class="notice__actions">
    <button class="notice__button" value="retry">Retry</button>
    <button class="notice__button" value="close" autofocus>Close</button>
  </form>
</dialog>
```

- Server: the design page draws it with `open` (non-modal, so the page stays usable), and the application layout renders it once inside a `<template id="notice-template">` for script. Anything the server later wants to show the same way renders the component. A server-rendered `dialog[open]` without script is non-modal and has no focus trap; that is what the platform gives without script and is acceptable because the only use now is the design page.
- Script: `swap.js` clones the template content, sets the title and message as text (`textContent`, never markup), appends it to `body` and calls `showModal()`. That is the native modal: the page behind is inert, focus is trapped, Escape closes, and focus returns to the element that was focused before. On `close` the script removes the dialog and, if `returnValue` is `retry`, calls `requestSubmit()` on the failed form, which goes through htmx's boost again.
- When the template is absent (a page without rows) the script is not loaded, so there is nothing to guard.

Failure is detected on `htmx:sendError` and `htmx:timeout` (not on `htmx:responseError`, which is a response with a status). One open notice at a time: the handler returns if `.notice` is already open. The `hx-disabled-elt` release has already happened by the time the events fire, so Retry can resubmit.

### Look

The notice is flat in the design system's terms: the view background, a thin line outline in `--color-line`, the panel radius, no shadow, no transition; the title in the text colour and the message muted, as `problem` does; buttons are the `issue__action` family at a row's touch size (a thin outline, no fill, a stronger outline on hover and focus) with a text label, since a notice's choices must be named, not icon-only. A failure carries a dashed outline in the line colour, matching the dashed state edge used elsewhere, never red. The backdrop is the frame colour mixed with transparent (`color-mix`), a role and not a colour value, so it follows both palettes. It is tried first as an experiment, which can draw only the server form (an experiment allows no script), and the modal behaviour is checked in a browser.

### The timeout

`timeout: 15000` in the htmx config. A pick is a local write that takes milliseconds, so 15 seconds only ever means the server is not answering, and it bounds how long a button stays disabled.

## Risks / Trade-offs

- `hx-disabled-elt` shows the existing disabled look during the request, which is a flash on a fast local answer. The button is replaced by the swap in the same moment, so it is rarely seen; accepted.
- Retry after a timeout can post twice if the first request reached the server and only the answer was lost. Pick and unpick are idempotent (picking a picked issue changes nothing), so this is harmless here; a non-idempotent action added later must not reuse this path blindly, and the design page's guidance says so.
- `swap.js` depends on htmx event names. They are pinned by the vendored release, and the browser check covers each.
- A third script is one more thing loaded on every page with rows; it is small and served from the server.

## Migration Plan

None: no store or API change. The scripts and markup ship together.

## Tests

Per docs/testing.md:

- Pages, through the handler over a real store: Scripts on a page with rows (three tags in order, the parsed config including `timeout`), Boosted forms (the five attributes and no others on the work page), the panels carry `tabindex="-1"`, the status region exists outside the panel, One markup contract (the template's dialog and the design page's notice have the same structure and classes, built from one component, with text escaped), the design page lists the notice, The swap script is served. The notice's escaping is tested once, on the component's output.
- A stylesheet test, with the existing theme tests' approach: no shadow or transition in the notice rules, roles only, a dashed outline for failure.
- Not tested by a program, checked in the browser with the server stopped and slowed: Focus and announcement, Disabled while in flight, Released on failure, A newer answer wins, The server is down, Retry, Close returns focus, A refusal is not a failure, in light and dark, and with scripts blocked the forms still post.
