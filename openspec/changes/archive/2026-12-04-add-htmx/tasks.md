## 0. Before starting

- [x] 0.1 Archive `add-pick-actions`, which this change's `web` and `pick-actions` deltas are written over. Verify `openspec list` no longer shows it and `openspec validate add-htmx --strict` reports no archive warning.

## 1. Vendor htmx

- [x] 1.1 Download htmx 2.0.11 with `npm pack htmx.org@2.0.11` into a new empty directory, check the tarball against the registry's integrity hash, copy `dist/htmx.min.js` to `internal/web/assets/htmx.min.js`, and add `internal/web/htmx.go` recording the version, source, SHA-256 of the file and the 0BSD licence text. Confirm in the source that each key in the planned config (`allowEval`, `allowScriptTags`, `includeIndicatorStyles`, `historyCacheSize`, `historyRestoreAsHxRequest`, `scrollIntoViewOnBoost`, `selfRequestsOnly`, `responseHandling`) is one the pinned release reads. Add a test for The pinned release that hashes the served file against the recorded value.

## 2. Load and configure

- [x] 2.1 In `layout.templ` load `/assets/htmx.min.js` before `/assets/copy.js` and add the `htmx-config` meta tag whenever the page draws issues, and neither otherwise. Add tests for Scripts on a page with rows (parsing the meta's JSON and checking each setting), Pages without rows, and keep the existing No inline script test passing unchanged.

## 3. Fragments

- [x] 3.1 Add one helper that answers an error as the full page or, for `HX-Request`, as the `problem` section with the same status, and use it wherever the pages answer an error (not found, method not allowed, invalid input, a failure, a refused pick, the context route's malformed id). Add tests for Errors are sections over a refused pick, an unknown issue and a malformed id, and keep the existing error-page tests passing unchanged.
- [x] 3.2 Answer `HX-Request` on Today, Backlog and Someday with the panel component alone (`todayPanel`, `workListPanel`), keeping everything the handlers read and every row's `Return` as now, and add `Vary: HX-Request` in `write` so every page answer carries it. Add tests for Panel only, Each list and Cached apart.

## 4. Boost the forms

- [x] 4.1 Add `hx-boost`, `hx-target="closest section"`, `hx-swap="outerHTML"` and `hx-push-url="false"` to the pick and unpick forms in `molecule_issue.templ`, and to nothing else. Add tests for Boosted forms and Only opt-in forms, and update any existing test the new attributes break by scoping it to the part it was about.

## 5. Pages past the end

- [x] 5.1 In the work-list handler redirect, with status 302, a page beyond the last valid page to that page, built by the existing page-URL code so the filters stay. Replace the empty-page assertion in `TestWorkListPaging` with Page beyond the last and add Page past an empty list; keep the unknown-selection empty page test as it is.
- [x] 5.2 Add tests for A row leaves a paged list and The last row of the last page, each with a real pick followed by a request with `HX-Request`, proving the panel the swap would show.

## 6. Documentation

- [x] 6.1 Update `docs/design-system.md` (the script rule now covers two scripts; Actions: the boosted forms and the panel swap; a short Fragments section saying a panel is one component that the page embeds and a header request returns alone; a short Vendoring htmx section with the upgrade steps), the README's web paragraph and `docs/roadmap.md` (a row for this change; the `add-web-list` row's htmx is now carried by the pages, not only planned). Hold no real task data and verify the wording matches the deltas.

## 7. Verification

- [x] 7.1 For each added or changed test, break the behaviour it guards on a temporary copy (change one byte of the vendored file, drop `allowEval` from the config, load a script on an experiment, add `hx-boost` to a link, return the full page to `HX-Request`, drop `Vary`, answer an error as a page to `HX-Request`, drop the clamp, clamp to page 1 always) and confirm it fails; fix or delete any test that still passes. Record the evidence under `tmp/`.
- [x] 7.2 Run `make check` with Go's test cache on, `openspec validate add-htmx --strict` and main-spec validation.
- [x] 7.3 Build the binary and, with `TODOS_DB` set to a scratch database on every call, serve it with more than 30 open issues, and check by hand in light and dark: a pick from Backlog swaps only the panel with no navigation, the menu, scroll and address unchanged and the total down by one; the redirect's list request arrives as a panel (the network tab shows `HX-Request` on it and no document); picking the only row on the last page lands on the previous page; unpick on Today does the same; no history entry is added; a refused pick (a doing issue's unpick) shows its message where the list was; copy context still works after a swap; the console shows no policy violation; with scripts blocked the forms still post and navigate. If the redirect's request does not carry the header, use the fallback in the design and say so. Do not run it against the default database.
