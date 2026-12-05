## 1. The server's side of focus and announcement

- [x] 1.1 Give the two list panels and the problem section a `fragment` flag that renders `autofocus` (keeping `tabindex="-1"`), add a `swapStatus` component for the out-of-band `p#swap-status` and the announcement text built in Go from the bar's name and count (the error section's title for a problem), and render panel plus update from `today.go`, `work_lists.go` and `problemComponent` for a request with `HX-Request`. The page, the design page and every experiment draw the panels with the flag off.
- [x] 1.2 Update the tests that match panel markup (`htmx_test.go`, `design_test.go`) and add the handler tests: a fragment of each list and an error carry `autofocus`, `tabindex` and the status update with the right words, a full page carries no `autofocus` and no `hx-swap-oob`, and the Panel only test compares the panel after removing `autofocus` and the update.

## 2. The extension

- [x] 2.1 Add `internal/web/assets/htmx-todos.js` defining the `todos` extension with the failure notice (one open at a time, text set as text, Close and Escape focus the form's first button, Retry resubmits), no selector on a styling class; delete `assets/swap.js`.
- [x] 2.2 In `layout.templ` load `htmx.min.js`, `copy.js` and `htmx-todos.js` in that order and put `hx-ext="todos"` on the `body`, both only where a page draws issues. Update the tests: Scripts on a page with rows, Pages without rows and experiments, the extension is served and `swap.js` is not, and Only opt-in forms allows the body's `hx-ext`.

## 3. Documentation

- [x] 3.1 Update `docs/design-system.md` (The scripts: the three scripts and the extension; Fragments: `autofocus`, the status update and the flag; Notices: the extension makes the notice) and `docs/roadmap.md`. Hold no real task data.

## 4. Verification

- [x] 4.1 For each added or changed test, break the behaviour it guards on a temporary copy (drop `autofocus` from a fragment, add it to a full page, drop the status update, change its words, drop `hx-ext` from the body, serve `swap.js`, load the extension before htmx or drop it from the list) and confirm it fails; fix or delete any test that still passes. Record the evidence under `tmp/`.
- [x] 4.2 Run `make check` with Go's test cache on, `openspec validate add-htmx-extension --strict` and main-spec validation.
- [x] 4.3 Hand-check in a browser against a scratch database (`TODOS_DB` set on every call), in light and dark: after a pick, an unpick and a priority choice focus is on the new panel without the page scrolling, the status region reads the name and count, the next Tab reaches the first control in the panel; the notice opens on a failed request and on a timeout with Retry and Close and focus as before; a refusal shows the error section with focus and no notice; the console shows no policy violation. Re-run the existing browser checks for the unchanged behaviours and update them for the new markup. Save the script under `tmp/`.
