## 1. The part

- [x] 1.1 Try the menu as `experiment_priority.templ` (registered in `experiments`): real `popover` menus under a button near the top and the bottom of a tall page, with disabled choices outside any form, in light and dark, and check the anchor placement, the flip near the bottom and the flat look in a browser before the stylesheet is final.
- [x] 1.2 Add the `priorityMenu` and `priorityButton` components (`molecule_priority.templ`), the handler's `priorityChoices` order (none, urgent, high, medium, low) and the styles in `site.css` (the reset button on `.priority`, the 24 pixel touch area, the anchored popover with `@supports`, the choice rows, the dashed current choice, the `--static` modifier). Add the stylesheet tests (dashed current choice, choice height) beside the existing Flat test.

## 2. The route

- [x] 2.1 Add `internal/web/priority.go` with `POST /issues/{id}/priority` registered in `web.go`: the field required exactly once, `WithVia("web")`, `IssuePatch{Priority}`, not-found and invalid answered as `setPick` does, 303 to `returnPath(next)`. Add `priority_test.go` for Set a priority, Back to none, The same priority, A missing or unknown priority and No such issue, over a real store.

## 3. The rows

- [x] 3.1 In `molecule_issue.templ` draw the priority as `priorityButton` for a row that is not `Inert` and as the existing badge for one that is, with the menu beside it, the choices boosted like the pick forms (`issue__form` class, the same `hx-` attributes). Add the page tests for A button on every row, The current choice is marked, Boosted like pick and Design page and experiments are inert; update the Only opt-in forms and Boosted forms tests to include the choice forms, and scope the pick row tests away from them.
- [x] 3.2 Draw the menu once on the design page (static, disabled choices outside any form) and add it to `design.go`, `page_design.templ` and the Every state on one page test. Confirm the existing Today, design and swap tests still pass unchanged apart from what the new markup requires.

## 4. Documentation

- [x] 4.1 Update `docs/design-system.md` (a Priority menu section: the popover and its no-script behaviour, the choice forms, the flat look and the dashed current choice, implicit anchor placement and its centred fallback, that the badge is a button only where a row is live; the `hx-` attribute list now includes the choice forms), the README's web paragraph and `docs/roadmap.md`. Hold no real task data.

## 5. Verification

- [x] 5.1 For each added or changed test, break the behaviour it guards on a temporary copy (read an absent `priority` as none, drop the `priority` check on repeated values, drop `aria-current`, drop a choice, reorder the choices, drop `hx-sync` from a choice form, make the design page's row a button, add a shadow to the menu) and confirm it fails; fix or delete any test that still passes. Record the evidence under `tmp/`.
- [x] 5.2 Run `make check` with Go's test cache on, `openspec validate add-priority-popover --strict` and main-spec validation.
- [x] 5.3 Hand-check in a browser against a scratch database (`TODOS_DB` set on every call), in light and dark: the menu opens under the badge and upward near the bottom of the window; Escape and a click outside close it with focus on the button; each choice changes the priority and the panel swaps in place with the row moved, focus on the panel and its name announced; the current choice is marked; a failed request shows the notice and re-enables the choice; with scripts blocked the menu still opens and a choice posts and navigates; the console shows no policy violation. Save the script under `tmp/`.
