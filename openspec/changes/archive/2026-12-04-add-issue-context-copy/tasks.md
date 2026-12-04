## 1. Context text and route

- [x] 1.1 Add `internal/web/context.go` with a pure renderer from `store.IssueDetail` to the markdown text, in the order and with the omissions the `issue-context` spec gives, and the `GET /issues/{id}/context` handler in `web.go`: path id parsing (400 on malformed, the pages' 404 on unknown or deleted), `text/plain; charset=utf-8`, `nosniff`, `default-src 'none'`, and no write. Add tests through the pages handler over a real store for A full issue, A bare issue, Stored text is not altered, Deleted comment, Unknown issue, Deleted issue, Malformed id and Reading changes nothing.

## 2. Script policy

- [x] 2.1 Change the page policy to allow `script-src 'self'` and keep the experiment policy script-free. Update the existing Nothing from elsewhere test, and add a test for No inline script that scans every page the design test enumerates for inline code, handler attributes and non-`/assets/` script sources. Verify the Experiments listed and served test still passes unchanged.

## 3. Actions area and copy icon

- [x] 3.1 Add an experiment page (`experiment_<name>.templ`) trying the actions area at the end of a dense row, in light and dark and at 360px wide, and settle its placement, glyph size, touch area and contrast there before building the part.
- [x] 3.2 Copy Lucide's `copy` and `check` icons into `atom_icons.templ` as the design system describes (components, a line each in `icons`, drawn on `/design`), then add the `issue__actions` area and `issue__action` icon link to the issue molecule (visually hidden "Copy context" text, title, `data-copy`, a visually hidden "Copied" text), the stylesheet rules for both palettes, and `assets/copy.js`; load the script from the page layout. Add a test for Actions on every issue over Today, Backlog and Someday that checks the link's address and accessible name and the script reference.
- [x] 3.3 Add the actions area to the issue example on `/design`, and update `docs/design-system.md` for the actions area, the icon-only rule (accessible name, always visible) and the script rule (one file from the server, no inline code, experiments excluded).

## 4. Verification

- [x] 4.1 For each added or changed test, break the behaviour it guards on a temporary copy (drop the deleted-comment filter, serve the route as `text/html`, put the policy back to no scripts, add an inline `<script>` to the layout) and confirm it fails; fix or delete any test that still passes. Record the evidence under `tmp/`.
- [x] 4.2 Run `make check` with Go's test cache on, `openspec validate add-issue-context-copy --strict` and main-spec validation.
- [x] 4.3 Build the binary and, with `TODOS_DB` set to a scratch database on every call, serve it, add an issue with notes, links, a sub-issue and comments, and check by hand on `/today`, `/backlog` and `/design` in light and dark and at 360px wide: the click copies exactly what `curl` of the route returns, the icon shows a check and reverts, a screen reader announces "Copied", the icon works from the keyboard and is visible without hover, and with scripts blocked the link shows the text. Do not run it against the default database.
