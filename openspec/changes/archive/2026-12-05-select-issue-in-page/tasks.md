## 1. The panel's route and the selection

- [x] 1.1 Add `GET /issues/{id}/panel`, answering the panel alone and the status text, its actions' `next` the page's address from `HX-Current-URL` through `returnPath`; missing and deleted issues answer a panel saying so, a malformed id 400. Move the existing panel tests (Everything about an issue, What does not apply, Actions in the panel) onto the route, and add tests for The panel's route and An issue that is not there; verify they pass.
- [x] 1.2 Read `Todos-Issue` in the views (`viewPanel`): the header's issue, else the view's remembered selection while it exists and is not deleted, else the first row; mark the row of the issue shown. Add tests for Kept across a list request, Back as it was left and A remembered issue that is gone; verify they pass, and that The first issue by default and An empty list still do.
- [x] 1.3 Save the selection as `selected:` and the view's path from the panel route, only for htmx's request with `Todos-View-Choice` whose `HX-Current-URL` names a view. Add tests for Remembered for the view and Not remembered from elsewhere; verify they pass.

## 2. Out of the address

- [x] 2.1 Remove `issue` from the parser and its links (`Issue`, `opened`, `closed`, `saved()`'s exclusion), the panel answers that resend the list and header, and `hideToggle`'s push; `issue` is refused as unsupported. Replace the address tests in `TestOpeningAnIssue` with A row's title and The old parameter, update Close and An issue chosen while hidden in `TestPanelToggle`, and delete the panel-answer test; verify the web package passes.
- [x] 2.2 Point each row's title and the panel's issue links at `/issues/{id}` with `hx-get` to the panel route, `hx-target="#issue-panel"`, no push, `Todos-View-Choice` and a `data-select` id; add the panel's Open link. Extend the htmx allow-list and attribute tests for the new attributes, and check no link names `issue`; verify they pass.

## 3. In the browser

- [x] 3.1 In the `todos` extension, read the selected id from the live panel and send `Todos-Issue` on every request; move `issue--opened` and `aria-current` on `beforeRequest` from a `data-select` element and restore them when the request does not succeed; mark the panel waiting after 150 ms without an answer, which the stylesheet dims without motion. Checked by hand in 5.3 (Marked at once, A choice that fails, Named on a list request).

## 4. The issue page

- [x] 4.1 Add `GET /issues/{id}`: the shell with `section#issue` drawn from the panel's parts, no view current, the title as heading and page title; 404 for missing and deleted, 400 for a malformed id; an htmx request answers the section alone, focused and announced. Add tests for Everything on its page, Unknown or deleted issue and Malformed id; verify they pass.
- [x] 4.2 Give the page's actions their own menu ids and `#issue` as their target, `next` the page's address; let `returnPath` accept `/issues` and `/issues/{digits}` only, and the confirm route take `#issue` as its target when `next` is an issue page. Add tests for Picked from its page, Done from its page and Back to an issue page, beside the existing return tests in `TestPickActions`; verify they pass.
- [x] 4.3 Check the page at 360 CSS pixels in light and dark, and Without script by following a title's `href` with scripts off.

## 5. Pages, documentation and verification

- [x] 5.1 Update `docs/design-system.md` (selection as page state, the header, the panel route, the optimistic mark and fade, the issue page and its action placement, returns) and `docs/roadmap.md`. Hold no real task data.
- [x] 5.2 For each added or changed test, break the behaviour it guards on a temporary copy (draw the address's issue again, ignore the header, forget the remembered selection, save it without `Todos-View-Choice`, accept `/issues/4/context` as a return, target `#list` from the issue page, link a title to the view) and confirm a test fails; restore.
- [x] 5.3 Run `make check` with Go's test cache on, `openspec validate select-issue-in-page --strict` and main-spec validation. Hand-check against a scratch database (`TODOS_DB` set on every call), in light and dark: the mark moving at once and returning on a failure, the panel's fade on a slowed answer, a pick and a filter keeping the selection, reload returning to it, the issue page and its actions, Back no longer stepping through issues, and a phone. Measure click to paint and the answer's size against the 85 ms and 409 KB baselines.
