## 0. Before starting

- [ ] 0.1 Archive `add-issue-context-copy`, which this change's `web` delta is written over. Verify `openspec list` no longer shows it and `openspec validate add-pick-actions --strict` reports no archive warning.

## 1. Row facts and icons

- [ ] 1.1 Add `Pickable`, `Unpickable`, `Return` and `Inert` to the issue row in `today.go`, computed in `newIssueRow` (open or waiting and not picked; picked and not doing), with `Return` set by the Today, Backlog and Someday handlers from the request's path and query, and `Inert` set where the design data builds its rows. Verify with the Backlog rows pick, Today rows unpick unless doing and Someday rows offer neither tests from 3.2.
- [ ] 1.2 Copy Lucide's `calendar-plus` and `calendar-minus` into `atom_icons.templ` as the design system describes (components, a line each in `icons`, drawn on `/design`), reading the paths from a Lucide copy on disk and noting its version.

## 2. Routes

- [ ] 2.1 Add `POST /issues/{id}/pick` and `/unpick` in `internal/web`: id parsing and the 400 and 404 answers as the context route gives, `UpdateIssue` with `Today` and `store.WithVia(ctx, "web")`, the `next` allowlist, 303, `invalid` as a 400 page naming the field, anything else through `fail`, and 405 with `Allow: POST` for other methods on these paths. Add web tests for Pick from the backlog, Unpick from Today, Already in the wanted state, Nowhere else to go, Refused by the store (one doing-unpick case), Unknown or deleted issue, Malformed id and Wrong method, checking the redirect, the issue's state and the changeset's entry point, not the store's rules again.
- [ ] 2.2 Add Cross-origin post to the server's own tests, where the pages are mounted: a POST to a pick route with `Sec-Fetch-Site: cross-site` is refused as `forbidden` and the issue is unchanged. Find where `Mount` is exercised before writing it, and add nothing if an existing test already proves a page POST is behind the protection.

## 3. Actions on rows

- [ ] 3.1 Draw the actions in `molecule_issue.templ`: a form with a hidden `next` and one button for pick or unpick (visually hidden name, title, icon), placed before copy context, or a disabled button outside any form when the row is inert. Add the form-button reset and the disabled look to the `issue__action` rules in `site.css` for both palettes, and keep the actions area's alignment and touch area.
- [ ] 3.2 Add web tests for Backlog rows pick, Today rows unpick unless doing, Someday rows offer neither and Design page is inert (the design page and every experiment hold no form and every pick or unpick button is disabled). Update any existing test the new markup breaks by scoping it to the part it was about.

## 4. Documentation

- [ ] 4.1 Update `docs/design-system.md` (Actions: the form button, the disabled look, which rows carry which action, the inert rule on the design page), the README's web section and `docs/roadmap.md`, stating the rules once and holding no real task data. Verify the wording matches the deltas.

## 5. Verification

- [ ] 5.1 For each added or changed test, break the behaviour it guards on a temporary copy (always redirect to `next` unchecked, drop the `web` entry point, offer pick on doing rows, render a form on the design page, take the 405 off the route) and confirm it fails; fix or delete any test that still passes. Record the evidence under `tmp/`.
- [ ] 5.2 Run `make check` with Go's test cache on, `openspec validate add-pick-actions --strict` and main-spec validation.
- [ ] 5.3 Build the binary and, with `TODOS_DB` set to a scratch database on every call, serve it, add open issues and a doing one, and check by hand in light and dark: Backlog pick moves a row to Today and keeps the filter; Today unpick moves it back; the doing row offers no unpick; with scripts blocked both still work; keyboard and touch size; `/design` buttons are disabled; `curl -X POST` without a cross-site header works from loopback and with `Sec-Fetch-Site: cross-site` is refused. Do not run it against the default database.
