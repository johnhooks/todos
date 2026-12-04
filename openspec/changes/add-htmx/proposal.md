## Why

A pick or unpick posts a form and reloads the whole page: scroll jumps to the top, anything open closes, and the row's move between lists is a page flash. The roadmap has planned htmx for the pages from the start, but nothing uses it yet. Boosting the two forms turns each action into an in-place update, and answering an htmx request with only the list panel, not the whole page, keeps the swap small while the server still renders the list, its total and its paging. It is also the first use of htmx, so the pages learn how to carry it safely: pinned, served from the server itself, and configured to run no inline code.

A picked or unpicked issue leaves the list it was in, and Backlog pages at 30 rows, so after a pick the rows behind it move up and the total drops. Picking the only row on the last page leaves the requested page past the end, which today answers an empty page. That needs fixing for the in-place update to read right, and for the plain form post too.

## What Changes

- htmx 2.0.11, vendored and pinned (version, SHA-256 and licence recorded) as `/assets/htmx.min.js`, loaded by every page that draws issue rows beside `copy.js`.
- A `htmx-config` meta tag turns off everything the page policy forbids or the owner does not want: no `eval`, no script tags in swapped content, no inline indicator styles, no history cache, no scroll on a boosted swap; and it lets an error section replace the panel so a refused pick shows its message.
- A request that carries `HX-Request` to Today, Backlog or Someday is answered with just the list panel (the section holding the bar, filters, rows and paging); an error answered to such a request is just the error section. The URLs are the same; the header chooses, and every page answer says `Vary: HX-Request`.
- The pick and unpick forms become boosted forms that swap the panel they are in and do not push history. With script a click updates the list in place; without script they are the plain form posts they are now.
- A work-list page beyond the last page redirects to the last valid page with the filters kept, instead of answering an empty page.
- **BREAKING (policy):** the web spec's rule that pages run only the copy script now allows exactly two scripts from the server, and the filtering requirement's "page beyond the last answers an empty page" becomes a redirect.

Not included: separate fragment routes, fragments for anything but the three lists and error sections, boosting links or filter forms, any other htmx attribute, managed focus after a swap, React islands, drag to reorder, and endpoint changes for the API or MCP.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `web`: the pages' scripts and htmx configuration, and a page past the last redirecting to the last page.
- `pick-actions`: the actions' forms are boosted and update the page in place.

## Impact

- `internal/web`: `assets/htmx.min.js`, a small `htmx.go` recording the pinned release, the document head in `layout.templ`, the pick forms in `molecule_issue.templ`, a header check in the Today and work-list handlers and one helper that answers an error as a page or as a section, the `Vary` header in `write`, and the work-list handler's page check.
- `docs/design-system.md` (script rule, Actions), `README.md` and `docs/roadmap.md`.
- No store, HTTP API, MCP, CSP or schema change; the policy already allows `script-src 'self'` and `connect-src 'self'`.
- Depends on `add-pick-actions`, which this change's deltas are written over; archive it first.
