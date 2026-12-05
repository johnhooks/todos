## Context

`pick-actions` and `add-swap-resilience` gave the pages one kind of write: a boosted form in a row that posts, is answered by a 303 to the page it came from, and swaps the list panel the server renders for that URL, with focus, announcement, a disabled button, synchronisation and a failure notice all in place. `store.UpdateIssue` takes `IssuePatch{Priority}`; `priorityNumber` maps the five names and also `""` to none, and a deleted or missing issue is refused (`IssueDeleted`, `IssueNotFound`); no other state refuses a priority change, and the work pages list only live issues, so every row can change priority.

Observed: the default sort of Backlog, Someday and Today starts with priority (`views.go`), so a changed issue moves within its list today; a future filter or sort could move it off the page. A row's priority is `priority(p)`, a `span.priority` with a hidden name; the design page and experiments draw rows from made-up data with `Inert` set. The page policy stays `style-src 'self'`, so no inline `style` attribute can position anything, and the experiment pages allow no script.

## Goals / Non-Goals

**Goals:**
- Change a priority from the row, with the list left as the server says it should be.
- No new script, no new policy, and nothing that works only with script.
- A flat menu in the design system's own terms, with a place on the design page.

**Non-Goals:**
- Other fields, arrow-key navigation, shortcuts, bulk changes, sorting or filtering controls.
- Editing a row in the browser.

## Decisions

### Swap the panel, never the row

Choosing a priority is the pick pattern: post, 303 to `next`, swap the whole panel. The server already decides order, paging, totals and what is listed, and will decide more once filtering and sorting grow; a row edited in the browser would have to repeat those rules and would be wrong the first time they change. The cost, re-rendering up to thirty rows for a one-field change, is what pick already pays and is small beside a local request.

### The platform's popover, no script

The badge becomes `<button popovertarget="priority-menu-{id}">` and the menu is `<div popover id="priority-menu-{id}">`. The platform supplies open, light dismiss, Escape and focus return, which is the behaviour the request asks for with nothing of ours to maintain or to fail when script is blocked. The ids are per issue; each page has a row once, so they are unique. The design page and experiments draw inert rows with no button, so their repeated made-up ids never collide.

Position: a popover is in the top layer, centred by default, and the policy forbids an inline `style`. The stylesheet places it with CSS anchor positioning, which uses the invoking button as an implicit anchor: `inset: auto; margin: 0; position-anchor: auto; top: anchor(bottom); left: anchor(left)`, with `position-try-fallbacks: flip-block` so a row near the bottom opens upward, inside `@supports (top: anchor(bottom))`. Where it is unsupported the menu stays centred in the window, which still works. `position-anchor: auto` is needed: in the experiment, without it the implicit anchor did not resolve and the menu opened in the window's corner. The risk is browser support for implicit anchors; the browser check confirms it in the browser in use, and the experiment is where it is tried first. Rejected: positioning from script, which would make the menu depend on script for its place, and a per-row anchor name, which needs an inline style.

### One form per choice

Each choice is its own boosted form with one button, with the same `hx-` attributes and the `issue__form` class as pick. `hx-disabled-elt="find button"` then disables the choice that was used, `hx-sync` replaces an older request, and `swap.js` already focuses the new panel after any `.issue__form` swap, so no script changes. The button carries the priority as `name="priority" value="…"`, so the submitter sets the field; there is no hidden `priority` input to disagree with it. Five forms per row is more markup than one form with five buttons, but one form could disable only its first button. Rejected: one form with five buttons.

### The handler requires the field

`priority` is the one write field and `""` means none in the store, so a missing field must not fall through to none. The handler reads `r.PostForm["priority"]`, answers 400 naming `priority` unless there is exactly one value, and passes it to the store, which rejects any name it does not know with its own message. It follows `setPick`: `WithVia("web")`, not-found for a missing or deleted issue, 400 through `problemPage`, a redirect to `returnPath(next)`. The duplication with `setPick` is kept; a shared write helper is not worth two callers.

### The button and the choices

The button reuses `.priority` (same size, icon and colours) as a reset button, so a row's alignment does not change, with a hidden name "Priority: high, change", a title, and the 24 pixel touch area the action buttons use (an invisible extension, not a larger box). A choice is a row of icon and visible name, at least 24 pixels tall, so the icon is never the only meaning. The current choice has a thin dashed outline in the line colour and `aria-current="true"`, the state edge used elsewhere, never red. The menu is the view's background, a thin line, the panel radius, no shadow, no transition.

### Design page and experiment

Rows on the design page and in experiments keep drawing the priority as they do, not a button. The menu is drawn once on the design page as an organism-level part in the flow: the same markup with the `popover` attribute left off and the choices disabled `type="button"` buttons outside any form, styled by a `--static` modifier that puts it in the flow. The experiment `priority` draws real popovers (a button and a `popover`) with disabled choices at the top and bottom of a tall page, in light and dark, since an experiment runs no script and the popover needs none; it is where the anchor placement and the flat look are tried before the stylesheet is final.

## Risks / Trade-offs

- Implicit anchor positioning may be missing in an older browser; the menu is then centred, which is usable. Accepted and documented.
- A popover inside a row whose panel swaps closes with the swap, because the panel is replaced. That is the wanted result; focus goes to the new panel.
- Five forms per row add markup to every work page. Thirty rows is at most 150 small forms; accepted over disabling the wrong button.
- Two quick changes on different rows go through `hx-sync`, so the later answer wins, as for pick.

## Migration Plan

None: no store or API change; the markup and the route ship together.

## Tests

Per docs/testing.md:

- The route, through the handler over a real store, in `priority_test.go` following `pick_test.go`: Set a priority (the 303, the stored priority, entry point `web`), Back to none, The same priority (no revision or history change), A missing or unknown priority (absent, repeated and unknown values, each 400 naming `priority`, issue unchanged), No such issue, Nowhere else to go is `returnPath`'s and is not repeated. The store's rules are not tested again.
- The pages, through the handler: A button on every row (the `popovertarget`, the name, the five ordered choices with their forms), The current choice is marked, Boosted like pick (the attribute set), Design page and experiments are inert, and the existing Only opt-in forms and Boosted forms tests updated to include the choice forms. The existing pick row tests are scoped away from the new forms as `unboosted` already does for attributes.
- The stylesheet: The menu is flat (the existing Flat test already covers shadow and transition for the whole sheet; add the dashed current choice and the choice height).
- The design page test gains the priority menu.
- Not tested by a program, checked in a browser with a scratch database, in light and dark and with scripts blocked: opens under the button, opens upward near the bottom, Escape and an outside click close it with focus on the button, a choice updates the panel in place with the row moved and focus and announcement as for pick, the menu closes with the swap, a failed request shows the notice, and with scripts blocked the choices still post and navigate.
