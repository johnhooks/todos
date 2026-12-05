## Context

`swap.js` (44 lines) does two things, both from `document` listeners. After a boosted swap whose request came from an `.issue__form` it focuses the new `section[tabindex='-1']` and writes the panel's name and count (found with `.bar__name` and `.bar .display`) into `#swap-status`; and on `htmx:sendError` and `htmx:timeout` it opens the notice from `#notice-template`, returns focus on close and resubmits on Retry. The htmx in the tree is 2.0.11, vendored and unchanged, with `allowEval` off and a policy that forbids inline script, so `hx-on` attributes cannot be used and behaviour must live in a file we serve.

Read in the vendored source: htmx runs `[autofocus]` in newly swapped content through `n.focus()` when the node is settled; it handles `hx-swap-oob` elements in a response; `htmx.defineExtension` exists with `onEvent`, `isInlineSwap` and `handleSwap`. In a scratch page `focus()` on a tall element partly in view did not scroll. A full page and a fragment currently render the same `todayPanel(data, true)` and `workListPanel(d, true)`; the `bool` is the wide layout, not whether it is a fragment.

## Goals / Non-Goals

**Goals:**
- Focus and announcement need no script of ours and no selector on a styling class.
- The failure notice keeps its behaviour, in one extension that later behaviour (the status modal) can join.
- A page load is unchanged.

**Non-Goals:**
- The status menu, its modal or a custom swap style for it.
- Moving `copy.js` into the extension; it is not an htmx behaviour.
- Any change to what a pick, unpick or priority choice does.

## Decisions

### An extension, switched on at the body

`htmx.defineExtension("todos", { onEvent })` in `/assets/htmx-todos.js`, activated by `hx-ext="todos"` on the body, replaces `swap.js`. Extensions are htmx's packaging for app behaviour, are scoped by `hx-ext`, and receive every htmx event, so the notice code moves in as it is. One more `hx-` attribute outside the forms is the cost, and the web spec and its test say so. It is on the body so the one place covers every form and later elements outside the panel, such as the status modal's dock. The script is deferred and runs after htmx and before `DOMContentLoaded`, which is when htmx processes the page; htmx looks an extension up when an event fires, so load order is safe either way, and a browser check confirms the notice still opens. `onEvent` returns nothing, because returning `false` cancels the event.

The file name says what it is, `htmx-todos.js`; the extension's name is `todos`. The extension is thin today (the notice only) on purpose: the status change adds a swap style for the modal to this same extension instead of a new listener.

### Focus is `autofocus`, only in a fragment

A panel answered to `HX-Request: true` carries `autofocus`, and htmx focuses it when it settles. A full page must not: the browser would focus the panel at load, skipping the menu for a keyboard user. So the panel components take a `fragment` flag set by the three fragment handlers (`today.go`, `work_lists.go` and `problemComponent`) and render `autofocus` only then. This makes the fragment no longer verbatim the page's panel, which the web spec and its test used to say; they now say "but for `autofocus` and what follows". The panel keeps `tabindex="-1"` so it can take focus. htmx's own restore-focus-by-id is not used: the control that had focus is disabled for the request and gone after the swap. Rejected: `data-` hooks read by script (works, but is still script finding elements), and a script that sets focus (what exists).

### The announcement is an out-of-band swap

The fragment is followed by `<p id="swap-status" hx-swap-oob="innerHTML">Backlog, 31 found</p>`. htmx swaps the text into the layout's status region and leaves the region itself in place, so it stays a live region that changes text, which is what announces. The text is the bar's name and count, built in Go from the same data as the bar (`Name + ", " + Count`: "Today, 5 picked", "Backlog, 31 found"); for the error section it is its title. This moves the sentence from script reading markup to the server that wrote it, where a test can see it. Limits: the old script cleared the region first so identical text was read again; here a pick that leaves the count unchanged (a priority change) replaces the node with the same words. Screen readers differ on whether that is announced, and nothing here can check one; accepted, and the browser check confirms the text and the node change. The element sits after the panel, so a fragment still begins with the panel. A fragment is rendered by a `fragment` component per list that writes the panel and then the update; the design page and experiments call the panels with the flag off and carry neither.

### The notice moves, unchanged

`onEvent("htmx:sendError" | "htmx:timeout", evt)` does what `failed` did, with the form taken from `evt.detail.elt`: at most one open, text set as text, Close and Escape focus the form's first button (the disabled-button trap the notice spec already records), Retry resubmits the form. Nothing finds anything by a class: the template and the dialog by id and by the notice's own parts, which are the notice component's markup contract.

## Risks / Trade-offs

- A major htmx upgrade may change the extension API; the extension is one file and htmx is pinned, as the listeners were.
- Identical status text may not be re-announced; see above.
- `autofocus` is run by htmx on settle for the new node. If a later htmx stops doing that, focus would silently stop moving; the browser check and the markup test both stand guard.
- A fragment that differs from the page's panel is one more thing for a future fragment to remember; the spec and the shared `fragment` flag are where it is written.

## Migration Plan

None: no store, API or data change. The script file, the layout and the fragments ship together; `swap.js` is deleted in the same change.

## Tests

Per docs/testing.md:

- Through the handler: a fragment of each list and the error section carry `autofocus` and `tabindex="-1"` and are followed by the status update with the name and count or the title; a full page carries no `autofocus` and no `hx-swap-oob`; the panel in a fragment equals the page's once `autofocus` and the update are removed (the existing Panel only test, adjusted); the page lists the three scripts and the body carries `hx-ext="todos"`; the extension is served and `swap.js` is not; only the forms and the body carry `hx-`. Pages without rows and experiments carry no `hx-ext`.
- Not tested by a program, checked in a browser with a scratch database in light and dark: focus on the new panel without scrolling after pick, unpick and a priority choice, the status region's new text, no listener left that moves focus, the notice opens on a failure and on a timeout with Retry and Close and focus as before, a refusal shows the error section with focus and no notice, no policy violation. The existing browser checks (`tmp/browser-check-htmx.js`, `browser-check-swap.js`, `browser-check-priority.js`) are re-run for the unchanged behaviours.
