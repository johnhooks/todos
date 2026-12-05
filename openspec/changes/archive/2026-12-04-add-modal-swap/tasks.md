## 1. The part

- [x] 1.1 Try the dialog as `experiment_confirm.templ` (registered in `experiments`): `dialog.confirm` drawn open with a comment field, without one, and with a long title and message, in light and dark, flat like the notice, and check the look in a browser before the stylesheet is final.
- [x] 1.2 Add `confirmData` and the `confirm` component (`organism_confirm.templ`) with the inert variant, its styles in `site.css`, and `renderConfirm`-style tests for One markup contract, No comment field, Inert, Text is text, and the stylesheet test (no shadow or transition, roles only, never the alert role).

## 2. The dock and the design route

- [x] 2.1 Add the empty `div#modal` to the layout where pages draw issues and on the design page, and the trailing out-of-band `div#modal` to the panel fragments and the error fragment from `add-htmx-extension`. Add tests: one empty dock outside any section on each page, the out-of-band element at the end of each fragment, none on a full page.
- [x] 2.2 Add `GET /design/confirm` answering the made-up inert confirm alone, a design page that draws it open and inert beside the notice and a button that opens it with `hx-get`, `hx-target="#modal"` and `hx-swap="modal"`, and update the Every state on one page test and `design.go` data. Add the route test, including over a store that cannot be read.

## 3. The extension

- [x] 3.1 Add the `modal` swap style to `assets/htmx-todos.js`: `handleSwap` returning `false` for another style, replacing the dock's children, calling `showModal()` on the dialog, removing it on `close`, and returning the inserted nodes; an answer with no dialog changes nothing.
- [x] 3.2 Make the failure notice read the request's verb: for anything but a post, title it that the server did not answer, say nothing was changed, make Retry activate the control that made the request and return focus to it on close; keep the form-post wording and behaviour.

## 4. Documentation

- [x] 4.1 Update `docs/design-system.md` (Confirm dialogs: the part, the dock, the swap style, the inert variant; the scripts paragraph says script is expected for dialogs and what falls back is kept where it costs nothing, not required) and `docs/roadmap.md`. Hold no real task data.

## 5. Verification

- [x] 5.1 For each added or changed test, break the behaviour it guards on a temporary copy (drop the dock, drop the out-of-band clear from a fragment, make the design confirm post, drop the comment field's label, add a shadow to `.confirm`, name the alert role in it, drop the swap style's `showModal`, make `handleSwap` swallow other styles) and confirm it fails; fix or delete any test that still passes. Record the evidence under `tmp/`.
- [x] 5.2 Run `make check` with Go's test cache on, `openspec validate add-modal-swap --strict` and main-spec validation.
- [x] 5.3 Hand-check in a browser against a scratch database (`TODOS_DB` set on every call), in light and dark: the design page's button opens the dialog as a modal with the page behind inert and focus inside; Escape and Cancel close it with focus on the button; a second open replaces the first; on a work page a dialog opened with `htmx.ajax` is removed by a real pick's panel swap; with the server stopped the notice says the server did not answer, and Retry opens the dialog once it is back; the console shows no policy violation. Save the script under `tmp/`.
