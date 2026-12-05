## 1. Route and confirm

- [x] 1.1 Add `status.go` with the status route and the confirm route, registered in `web.go`, and add the `id` `list` to the Today and work-list panels. Add handler tests over real SQLite for the Status route, Confirm route and The list panel can be targeted scenarios, and verify they pass.
- [x] 1.2 Give the confirm part the pick forms' `hx-sync`, derived from its target, and update the One markup contract test in `confirm_test.go` to expect it. Verify that test passes.

## 2. The glyph and the menu

- [x] 2.1 Try the circle glyphs, the doing colour and the popover menu as `experiment_status.templ` (registered in `experiments`), on real rows in light and dark, and check the look in a browser before the stylesheet is final.
- [x] 2.2 Add `Status` to `issueRow`, `molecule_status.templ` with the live button and menu and the static menu, the styles and the `--color-doing` role in `site.css`, and the row's extra column. Add the circle glyphs to `atom_icons.templ`. Add tests for Status glyph and menu on rows (a button on every row, the choices, someday on every row, the current choice is marked, boosted like pick), update the `hx-` allowance in `htmx_test.go`, and add the stylesheet and `theme_test.go` checks for Flat and Colours in both palettes. Verify they pass.
- [x] 2.3 Draw the glyph without the button on made-up rows and add a someday row and the static menu to the design page and its data. Update the Every state on one page and inert checks, and verify the Made-up rows show the glyph and write nothing scenario passes.

## 3. In place

- [x] 3.1 Add a test that a row moves between lists after a status post and the fragment requests, as the Priority one does, for A status change updates the list in place. Verify it passes.

## 4. Documentation

- [x] 4.1 Update `docs/design-system.md` (the status glyph and menu, the confirm's use, the doing role, the panel id) and `docs/roadmap.md`. Hold no real task data.

## 5. Verification

- [x] 5.1 For each added or changed test, break the behaviour it guards on a temporary copy (drop `waiting` from the refusal, let a blank comment through, drop the `next` rule from the confirm, drop the panel id, drop the someday choice, drop `aria-current`, drop `popovertargetaction`, add a shadow to the menu, drop the doing role from the dark palette) and confirm it fails; fix or delete any test that still passes. Record the evidence under `tmp/`.
- [x] 5.2 Run `make check` with Go's test cache on, `openspec validate add-status-menu --strict` and main-spec validation.
- [x] 5.3 Hand-check in a browser against a scratch database (`TODOS_DB` set on every call), in light and dark, for the scenarios under A status change updates the list in place: the menu beside the button; open, doing and someday in place; done opening the modal with focus in the comment, the menu closed, Cancel and Escape returning focus to the status button, confirming removing the row with the comment recorded; the notice over the dialog with the server stopped, Retry and Close; the console showing no policy violation. Save the script under `tmp/`.
