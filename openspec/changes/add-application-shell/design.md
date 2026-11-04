## Context

See proposal.md for motivation and scope. The current Go/templ web layer already has three read-only routes. `page_today.templ` and `page_work_list.templ` separately compose `workNav` and a panel inside `layout`; the layout owns the document's single main landmark. CSS gives Today, work lists and navigation their own 720px limits and auto margins. The shell must replace those work-page sizing decisions without changing the standalone error panel or design catalogue.

`experiment_workspace.templ` provides a useful left browser/main-area reference, but also has capture, project/people sections, details, history and hypothetical destinations. Those are mockups, not available features. `work_lists_test.go` already protects the recently implemented list routes. The main web spec has not yet received the `add-backlog-and-someday` delta, and its Priority icons scenario still contradicts the separately approved dash/badge implementation.

## Goals / Non-Goals

**Goals:** establish reusable page composition and stable geometry, retain native URL navigation and server-owned list semantics, and leave a content slot that another view can use later.

**Non-Goals:** a generic frontend router, new list query API, all-issues destination, client-side store, sidebar queries, selectable rows, detail pane or any control whose action has not been implemented. No automatic cascade or calendar scope enters this change.

## Decisions

### 1. Document layout, shell and view content have separate responsibilities

Keep the document metadata, stylesheet and response rendering shared. Extract the body composition needed for a shell page so navigation sits outside the page's one main landmark, while the existing standalone layout continues to serve design, experiments and error pages. Make the visual shell reusable with a content slot; shell specimens in `/design` use ordinary containers under the catalogue's existing main rather than adding another main or duplicate skip-target IDs.

The shell owns the application name, menu and outer sizing. Each view retains one heading, its count/date, filters when applicable and its own list groups. Reuse the current list organisms and issue molecule; use an explicit full-width panel variant if needed instead of giving the shell selectors that reach into another component's elements. Keep standalone catalogue specimens available at their current illustrative width.

Alternative: replace `layout` wholesale and put every page in the application frame. Rejected because errors and the catalogue are useful independently, and shell examples would otherwise nest navigation and landmarks.

### 2. Adopt a small desktop shell with one document scrollbar

Prototype a fixed menu around 208px and a `minmax(0, 1fr)` content area with shared inset tokens. The main list fills that area; it no longer has an independent 720px cap. Use a stable page scrollbar gutter so switching between empty and long lists does not shift the frame. Let the document scroll normally instead of introducing nested scrolling regions or a fixed-height application viewport.

This deliberately chooses a flexible issue-list region over another centered card. Future timelines or a detail pane can use the same content slot in a separate change, without reserving blank space for them now. The exact menu width and reflow breakpoint are visual tuning decisions, not new user settings.

### 3. One labelled menu reflows above content on narrow screens

Start with a breakpoint around 48rem and verify at 360px, intermediate widths and desktop. Reuse one set of Today/Backlog/Someday anchors, with `aria-current="page"` derived from the route, not the complete URL. At narrow widths, collapse the two-column layout to a compact wrapping menu above content. The menu stays visible and labelled; there is no hamburger state to persist, hidden icon rail or duplicate mobile links in the tab order.

Native full-page navigation and GET filters are sufficient. Cross-view menu links use base paths, while filters and pagination retain their existing URL behavior. No htmx, JavaScript or CSP change is needed for this shell. Add a visible-on-focus skip link and a valid main target on application pages.

Alternative: adopt the workspace experiment's icon rail and mobile bottom tabs. Rejected for this first shell because three labelled destinations fit without extra controls or hidden labels.

### 4. Draw the menu as Live's browser

The first menu was a padded card with a bold title and three loose, 32px text links, which read as a generic web menu next to the dense panels beside it. Draw it as the workspace experiment's browser instead, within the design system: a header bar with the name, as high as a view's bar so their lines meet; a section label ("Lists") in small capitals in the text colour, since muted text does not read on the surface; and one row-high link per destination, flush to the panel's edges, with the current one bold on the view colour. No separators, shadows or hover animation, in line with the flat look.

At narrow widths the section label is hidden and the links wrap in a row below the header bar; the nav keeps its accessible name from its own label.

Counts, glyphs and project or person sections from the experiment stay out. They need data and pages that do not exist yet, and the spec forbids counts that require additional queries. The restyle changes no behavior, routes or queries.

### 5. Keep previously approved row presentation

The new minus icon and neutral backgrounds are already implemented in the working tree, with an urgent amber override. Preserve them and update the stale Priority icons contract through this change's delta. Do not redesign issue rows or treat badges as buttons. The existing atom and row examples already exercise mixed priorities.

### 6. Prototype and catalogue the actual shell

Create a focused shell experiment using the existing workspace for visual reference and the made-up Today/work-list data for content. Validate desktop/narrow and light/dark before adoption, following docs/design-system.md. Promote only the frame/menu parts and their token-based rules. Render adopted shell examples in `/design`, including a short list, a long list, filtered/paged Someday, empty content and long names. No experiment feature becomes production scope merely because it exists in the reference.

## Risks / Trade-offs

- Wider lists can become harder to scan on large monitors. Mitigation: review at 1280px and a wide desktop size; retain dense rows and clear detail grouping rather than introducing another centered width cap.
- Sidebar placement may accidentally duplicate headings or main landmarks. Mitigation: separate document and specimen composition, and test the rendered landmarks through the web surface.
- Flex/grid children or long options may overflow. Mitigation: minimum-width rules, wrapping controls, and browser checks at 360px and around the breakpoint.
- Changing shared panel CSS could alter the standalone catalogue or errors. Mitigation: explicit component variants and existing design/error tests.
- The prerequisite change is implemented but unarchived. Mitigation: apply on that implementation; sync/archive its web delta first, then this delta. Do not duplicate or replace its list contracts here.

## Tests

The web layer owns this change. Extend `TestWorkLists` for current menu state with query parameters, base-route navigation, one main landmark and skip-link target. Its existing history comparison protects read-only navigation. Add only the missing shell structure assertions through the real handler; do not test the store's membership rules again.

Reuse `TestToday` for unpaged picks, Doing/Next, row details and Priority as an icon; `TestWorkListInputs`, `TestWorkListPaging`, `TestWorkListOptions` and `TestWorkListChangedAfterList` for existing list behavior; `TestPageErrors` and `TestServingThePages` for methods, errors, redirect and policy. Extend `TestWorkListDesign` or the existing design surface tests for actual shell examples without a database and valid landmark composition. Keep `TestReadableText` for colour pairs; add a pair only if a new foreground/background relationship is introduced.

Validate geometry in a real browser: same viewport across short/empty/long lists, stable main boundaries with scrollbar present/absent, light/dark, 360px and desktop, keyboard skip/focus, labels, filters, paging and long text. Do not add unit tests for CSS values or templ helpers. For each materially changed regression, break the guarded behavior on a temporary copy and record local evidence under tmp/. Run `make check` with its test cache enabled and strict OpenSpec validation.

## Migration Plan

No data migration or client protocol change. Build and restart the demo/server binary to serve the new embedded templates and CSS. Update README, docs/design-system.md and docs/roadmap.md during implementation, placing this shell before browser actions. Rollback is a rebuild of the previous web assets; stored issues are unaffected.
