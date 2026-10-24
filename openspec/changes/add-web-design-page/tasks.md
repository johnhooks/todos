## 1. Shared blocks

- [ ] 1.1 Move the Today panel into `internal/web/templates/blocks/today.html` as the `today` template, and the error panel into `templates/blocks/problem.html` as `problem`, each rooted at a `<section>` with its block's class. Have `layout.html` wrap `content` in `<main>`, and parse `templates/blocks/*.html` with the layout and icons in `web.go`. `today.html` and `error.html` draw their block inside `content`. Verify that the Today tests in `today_test.go` and Page errors in `web_test.go` pass unchanged, since they prove each page shows what it did, and that Both schemes declared in `theme_test.go` still passes

## 2. The design page

- [ ] 2.1 Add `internal/web/design.go` with the made-up issues as `store.IssueDetail` values, links from `links.Parse`, each passed through `newIssueRow` with the server's today, the carried-over pick picked the day before; an empty Today for the same day; and a `problem` for a made-up path. Add `templates/design.html` with the title "Design system", the intro panel and the three panels, and register `GET /design` in `New`. Verify Every state on one page in a new `design_test.go`, and that it fails when a made-up issue is dropped or the empty panel is left out
- [ ] 2.2 Verify Nothing from the database in `design_test.go`: the page served over a `store.Service` with nothing behind it answers 200 with the same body as over a real store at the same clock. Check that it fails when the handler calls the service
- [ ] 2.3 Add the `design` block to `site.css`: the stack of panels a gap apart, and the intro panel on the surface in the text colour, naming roles and sizes only. Verify Light otherwise and Dark preferred still pass in `theme_test.go`, so no new rule writes a colour value or names a primitive

## 3. Docs

- [ ] 3.1 Update the docs and verify they read correctly:
  - `docs/design-system.md`: under "Adding to it", say to add a new block, or a new state of one, to the design page, and to check a change there in both modes; under Elements, say a page's panels are blocks in `templates/blocks/`.
  - `AGENTS.md`: in "Pages", say to check a change on `/design`.
  - `README.md`: in the paragraph on the pages, mention `/design`.
  - `docs/roadmap.md`: add `add-web-design-page` to the web phase.

## 4. Wrap up

- [ ] 4.1 Run `make check` and verify it passes. Then serve a scratch database, with `TODOS_DB` set inline, and drive headless Chrome over `/design`, `/today` and `/nowhere` in light and then dark. Confirm that `/design` shows each state the spec names, that each mode shows only its own colours, that nothing renders unstyled, and that Today and the error page look as they did before the move to blocks
