## 1. Opening an issue

- [ ] 1.1 Read `issue` with the other parameters (positive id, at most once, refused through `errs.Field` and `refuse`) and keep it in every link `params()` builds. Add tests for Bad issue and Close's link; verify they pass.
- [ ] 1.2 Make each row's title a link to the view with `issue` set, every other parameter kept. Add a test for A row opens its issue; verify it passes.

## 2. The panel

- [ ] 2.1 Try the panel beside a real list as `experiment_issue_panel.templ`, from the workspace experiment's detail aside, in light and dark at desktop width and at 360 CSS pixels, and check it in a browser before the stylesheet is final. Delete it once promoted.
- [ ] 2.2 Read the opened issue whole once and draw the panel (`aside#issue-panel`) with its head, actions, properties in their order with muted "No ..." values, links, notes, parent and sub-issues, relations and comments; draw "not found" for a missing or deleted issue; give the shell its third column and the narrow reflow. Add tests for Everything about an issue, What does not apply, Actions in the panel and An issue that is not there; verify they pass.
- [ ] 2.3 Answer a request targeting the panel with the panel alone, focused and announced, and carry the panel out of band in every list fragment while an issue is opened; boost the title links, the panel's issue links and Close with `hx-target="#issue-panel"` and `hx-push-url="true"`, and the panel's action forms with `hx-target="#list"`. Add tests for the panel fragment, the out-of-band panel and A change refreshes the panel, and extend the htmx allow-list and push tests; verify they pass.

## 3. Slimmer rows

- [ ] 3.1 Change the property table's defaults to ID, Status, Priority, Due date, Waiting on and Project, with Doing since on Today. Add tests for Slimmer defaults and Defaults draw rows as before; move existing row tests that check a detail now off by default to `props` naming it or to the panel, as the `web` scenarios now say; verify the web package passes.

## 4. Pages and documentation

- [ ] 4.1 Draw a full and an empty issue panel on the design page from made-up data, without links or forms. Add the Inert panel check; verify it passes.
- [ ] 4.2 Update `docs/design-system.md` (the panel, its column and narrow reflow, its fragments and out-of-band refresh, the title link, the slimmer defaults) and `docs/roadmap.md`. Hold no real task data.

## 5. Verification

- [ ] 5.1 For each added or changed test, break the behaviour it guards on a temporary copy (drop `issue` from a link, answer the whole list for a panel request, leave the panel out of a list fragment, show a deleted issue's properties, keep a detail on by default, link from the design panel) and confirm the test fails; restore.
- [ ] 5.2 Run `make check` with Go's test cache on, `openspec validate add-issue-panel --strict` and main-spec validation.
- [ ] 5.3 Hand-check in a browser against a scratch database (`TODOS_DB` set on every call), in light and dark and at 360 CSS pixels: opening an issue from each view, following a sub-issue and a blocker in the panel, Back closing it, picking and changing status from the panel, a filter with the panel open, and Close on a phone.
