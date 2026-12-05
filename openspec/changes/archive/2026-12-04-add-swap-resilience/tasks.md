## 0. Before starting

- [x] 0.1 Archive `add-htmx`, which this change's `web` and `pick-actions` deltas are written over. Verify `openspec list` no longer shows it and `openspec validate add-swap-resilience --strict` reports no archive warning.

## 1. The notice part

- [x] 1.1 Add the `notice` templ component (an organism file, `organism_notice.templ`) with the contract in the design, and its styles in `site.css` (flat, thin line, roles only, dashed for failure, `::backdrop` from the frame role, buttons from the action family). Try it first as `experiment_notice.templ` registered in `experiments`, in light and dark, before the stylesheet is final. Add the Stylesheet and One markup contract tests (structure, escaped text, no shadow or transition, dashed failure).
- [x] 1.2 Draw an open notice on the design page (`design.go`, `page_design.templ`) and add it to the Every state on one page scenario's test; keep the page reading nothing from the database.

## 2. Pages

- [x] 2.1 In `layout.templ` render the `notice` template and the polite status region (visually hidden, outside the panel) for pages with rows, load `/assets/swap.js` after `copy.js`, and add `timeout` 15000 to `htmxConfig`. Put `tabindex="-1"` on `todayPanel`, `workListPanel` and `problem`, with the focus ring on them. Update the Scripts on a page with rows test, and keep Pages without rows and No inline script passing.
- [x] 2.2 Add `hx-disabled-elt="find button"` and `hx-sync="closest section:replace"` to the pick forms in `molecule_issue.templ`, and update the Boosted forms tests (the attribute set, no others).

## 3. The script

- [x] 3.1 Write `internal/web/assets/swap.js`: after a swap from a pick form focus the panel without scrolling and set the status region's text (the panel's heading and count, cleared first); on `htmx:sendError` and `htmx:timeout` open one notice from the template as text, with Retry resubmitting the form through `requestSubmit()` and Close, Escape and focus return left to the native dialog; one notice at a time. Add the "swap script is served" test.

## 4. Documentation

- [x] 4.1 Update `docs/design-system.md` (the scripts rule now names three; Actions: disabled in flight, sync, focus and announce; a Notices section: the markup contract, the two ways to make it, the look, when to use it, and that a retry path must be idempotent) and `docs/roadmap.md` (a row for this change). Hold no real task data.

## 5. Verification

- [x] 5.1 For each added or changed test, break the behaviour it guards on a temporary copy (drop `hx-sync`, drop `hx-disabled-elt`, drop `timeout`, drop `tabindex`, add a shadow to the notice, render the template differently from the component, load `swap.js` on an experiment) and confirm it fails; fix or delete any test that still passes. Record the evidence under `tmp/`.
- [x] 5.2 Run `make check` with Go's test cache on, `openspec validate add-swap-resilience --strict` and main-spec validation.
- [x] 5.3 Hand-check in a browser against a scratch database (`TODOS_DB` set on every call), in light and dark: Tab to a pick and press Enter, then focus is on the panel, the status region reads its name and count and the next Tab reaches its first control; the button is disabled while a slowed server holds the request, and a second click posts nothing; with the server stopped a pick shows the notice with focus in it and the page behind inert, the button is enabled again, Close and Escape return focus to the button, and Retry with the server back updates the list; a refused unpick still shows the error section and no notice; two quick picks end on the second answer; the console shows no policy violation; with scripts blocked the forms still post. Save the script under `tmp/`.
