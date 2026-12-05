## Context

See proposal.md for why. What this builds on:

- `add-pick-actions` (implemented, not yet archived) adds the pick and unpick forms: a form post answered by a 303 back to the page's own path and query. `copy.js` is the only script, loaded by every page that draws issues, and listens on `document`.
- The page policy is `default-src 'none'; style-src 'self'; script-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'`. Experiments' policy has no script.
- Work lists read `page` from the query. A page beyond the last returns 200 with no rows and a link back to page 1 (spec: Filtering and paging).
- htmx 2.0.11 is the current stable release on npm (licence 0BSD); the registry's `next` tag is 4.0.2, which is not chosen.
- Defaults that matter here, to be confirmed against the pinned file: htmx runs `eval` for some attributes, allows script tags in swapped HTML, injects a `<style>` for indicators, keeps a ten-page history cache in `localStorage`, scrolls a boosted swap to the top, and does not swap 4xx or 5xx responses.

## Goals / Non-Goals

**Goals:**
- A pick or unpick updates the list in place: the row leaves, rows behind it move up, the total follows, the scroll stays.
- The server stays the source of truth for every list and renders it one way; the browser only swaps what it is given.
- htmx runs inside the page policy with no inline code, no eval and no copy of issue text in browser storage.
- Everything works without script.

**Non-Goals:**
- Fragments for anything beyond the three lists and the error section, and separate fragment routes.
- Boosting links, filter forms or paging; only the two pick forms opt in.
- Managing focus after a swap, drag to reorder, React islands.

## Decisions

### Boost the two forms, answer with the panel

A boosted form posts with `fetch`, follows the redirect and swaps what it lands on into the panel the row is in: `hx-target="closest section"` with `hx-swap="outerHTML"`. The panel is the section that holds the bar (title and total), the filters, the rows and the paging, so everything a pick changes is inside it, and the menu, the title, the address and the scroll are not touched. `closest section` needs no ids, which matters because the design page draws several panels.

The server decides what to send from the request, not the route. A request with `HX-Request: true` to `/today`, `/backlog` or `/someday` is answered with the panel component alone, the same `todayPanel` or `workListPanel` the full page embeds, so there is one rendering path and the two answers cannot drift. The redirect after the post is followed by the browser with the same headers, so the list is requested as an htmx request and arrives as a panel. The handlers read exactly what they read now; only the outer layout and shell are skipped.

Every page answer carries `Vary: HX-Request`, so a cache, including the browser's, never serves the fragment to a plain navigation to the same URL, or the page to a boosted one.

Alternative: swap the whole page body, which needs no server change. Rejected: it sends and replaces the menu and layout for nothing, a refusal swaps a whole document into the page, and a panel is the better contract for the next boosted action. Narrowing the swap with `hx-select` on the client was also rejected, since the error page has nothing for it to select.

Alternative: separate fragment routes such as `/backlog/panel`. Rejected: a second URL for the same list, and the header already says what the client can take.

Opt-in is per form (`hx-boost` on the form), not on `body`, so navigation links, the shell menu and the GET filter forms stay ordinary navigations.

### Errors are fragments too

When a boosted pick is refused, the error answer would otherwise be a whole document swapped into a panel. An error answered to an `HX-Request` (the refusal, an unknown issue, a failure) is the `problem` section alone, with the same status. One helper answers an error as a page or as that section, and the handlers that answer errors use it, so the rule has one place. The section replaces the panel and the message reads where the list was, with its link home; a reload shows the list. The config swaps 4xx and 5xx responses for this reason: by default htmx leaves the page untouched on an error, and a refusal would say nothing.

### The address, history and scroll stay put

The redirect leads back to the page the form came from, so the address would not change; `hx-push-url="false"` also stops an entry being added per click, which would fill the back button with identical pages. The config turns off `scrollIntoViewOnBoost`, so htmx does not jump to the top. The next page's panel carries each row's `next`, taken from the address the list was requested at, so rows stay right after a clamp or a refill.

### Configuration lives in a meta tag, as data

`<meta name="htmx-config" content='{...}'>` in the head, not a script, so the "no inline script" rule holds and a test can parse it. Settings:

- `allowEval: false`, `allowScriptTags: false`: the policy forbids both anyway; htmx must not try.
- `includeIndicatorStyles: false`: htmx would add an inline `<style>`, which `style-src 'self'` blocks.
- `historyCacheSize: 0`: htmx otherwise copies page snapshots, issue titles and notes included, into `localStorage`.
- `historyRestoreAsHxRequest: false`: by default htmx fetches a page it restores from history with `HX-Request` set, which would now return a bare panel as the whole page; the release's own note says to turn it off when the server answers that header with a partial.
- `scrollIntoViewOnBoost: false`, `selfRequestsOnly: true`.
- `responseHandling`: swap `2xx` and `3xx`, and also `4xx` and `5xx`, with `error: true`, so an error section shows in place of the panel; see Errors are fragments too.

Each key is checked against the pinned file's source when it is vendored, so a typo does not silently leave a default on.

### Vendored, pinned and checked

The file is `assets/htmx.min.js`, served by the existing `/assets/{name}` route. A small `htmx.go` records the version, the source (the registry tarball and its integrity hash), the SHA-256 of the served file, and the licence text, as `atom_icons.templ` does for Lucide. A test hashes the embedded file against the recorded value, so an edit by hand or a bad upgrade fails the build.

To upgrade: download the tarball into an empty directory, check it against the registry's integrity hash, copy `dist/htmx.min.js`, update the recorded version and hash, and run `make check`. Nothing reaches the file from a network at build or run time.

Alternative: load from a CDN. Rejected: the policy and the spec say a page loads nothing from another address.

### A page beyond the last redirects

The work-list handler already knows the total after listing. When the requested page is past the last valid one (the last, or 1 when nothing matches) it redirects with 302 to the same URL with `page` set to that page, built by the page-URL code that already keeps the filters. A plain form post lands on the right page too, and so does a stale bookmark. 302 and not 301, because the right page changes as the list does.

Alternative: clamp silently and render the last page at the requested URL. Rejected: the address would lie, and a refresh after more picks would keep showing a page the URL does not name.

### Focus and open state are not managed

A swap replaces the panel, so a focused control inside it, a typed but unsubmitted search in its filters and a notes section opened with the keyboard are reset; the menu and everything outside the panel keep their state. A full reload reset all of it, so this is no worse, and this change does not add focus management. If keyboard use of the actions proves painful, a later change can move focus into the list after a swap.

## Risks / Trade-offs

- [A script from outside the project's own code, in the page that reads issues] → Pinned by hash and tested, vendored in the repo, loaded only from the server, run under a policy that forbids eval and inline code, and opted into only by two forms.
- [htmx's defaults put issue text in `localStorage`, or run eval] → Turned off by the config, which a test parses; the file is checked for the keys when vendored.
- [A refused pick replaces the list with its message] → The message reads where the list was, with a link home, and a reload shows the list. Accepted.
- [The redirect after the post may not carry `HX-Request`, so the browser gets a whole page and swaps it into a panel] → Browsers keep a same-origin request's headers across a redirect, and task 6.3 checks it. If a browser or htmx does not, the pick handler answers an `HX-Request` itself with the panel for `next`, which is the fallback and changes no spec.
- [A cache serves the wrong answer to the same URL] → `Vary: HX-Request` on every page answer, tested.
- [Focus lost after a pick] → Same as the reload it replaces; recorded as a follow-up, not hidden.
- [A boosted swap leaves `copy.js` state on removed nodes] → `copy.js` listens on `document` and its timer only touches nodes it still holds, so a swap in the middle of a "Copied" is harmless.
- [Two ways to reach a page beyond the last in specs] → The one scenario for the empty page now covers only an unknown selection.
- [A fragment path to keep in step with the page] → There is one rendering path: the page embeds the same panel component the fragment returns, and a test checks the fragment appears verbatim in the full page.

## Migration Plan

Archive `add-pick-actions` first so these deltas apply. Then vendor, configure, boost, clamp. Rolling back removes the script tags, the meta and the two attributes; the forms are plain posts underneath.

## Tests

Per docs/testing.md:

- Pages, through the handler over a real store: Fragment is the panel (for each of the three lists, the answer to `HX-Request` has no document wrapper and appears verbatim in the full page), Errors as fragments (a refused pick, an unknown issue and a malformed id answer the problem section with the page's status), Vary on every answer, Scripts on a page with rows (the two script tags, the parsed `htmx-config`, no other script), The pinned release (hash of the served file), Pages without rows, Only opt-in forms (every `hx-` attribute on a work page belongs to a pick or unpick form), Boosted forms, Page beyond the last and Page past an empty list (replacing the old empty-page assertion), A row leaves a paged list and The last row of the last page (a real pick, then the redirect followed). The existing No inline script test stays as it is and is not repeated.
- Not tested by a program: In place in a browser, the only part that needs htmx running, checked by hand: no navigation, the menu, scroll and address unchanged, no history entry, the redirect's list request arrives as a panel, a refused pick shows its message, copy still works after a swap, no policy violation in the console, and everything works with scripts blocked.
