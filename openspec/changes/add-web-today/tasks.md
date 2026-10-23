## 1. Pages

- [ ] 1.1 Add `internal/web` with `New(svc, now)`: its own mux, `/` as the pages' miss (404, or 405 with `Allow` when another method of the path has a route, skipping `/` when probing), `layout.html` and `error.html` parsed at package start, pages rendered into a buffer before writing, and the content type and Content-Security-Policy on every page; verify Path that is not a page and Wrong method on a page in `internal/web/web_test.go`. The 405 test fails when the probe counts `/`, since `Allow` would then name every method
- [ ] 1.2 Add `GET /assets/{name}` serving the embedded `assets/` directory with `http.ServeFileFS`, a missing name or a directory answering the pages' 404, and `assets/site.css` with every literal value as a custom property on `:root` and BEM rules for the `today` and `issue` blocks; verify Stylesheet served and Asset that does not exist, which fails if a directory is passed to `ServeFileFS` and a listing comes back
- [ ] 1.3 Add `GET /today` listing `query.Is("today", true)` with `query.EveryMatch` and reading each pick with `GetIssue`, rows in the `issue` block with the details in the command line's words and order, the pick day shown only when before `now`'s local date, the count, and `today__empty` when nothing is picked; add `GET /{$}` redirecting to `/today`; verify What today holds, Every pick on one page, Carried over, Waiting on someone, Nothing picked, Root goes to Today and Nothing from elsewhere in `internal/web/today_test.go`. Carried over sets the store's clock to each pick's day and the page's clock to 2026-10-26, so it fails when every row shows its day or none does
- [ ] 1.4 Add each pick's links to its row, a web address as `issue__link` reading its ref and a `file` link as text, and its notes in a closed `issue__notes` when it has any; verify Links on a row, File link, Notes on a row and Markup in a title. Notes on a row fails when a pick without notes still renders `issue__notes`
- [ ] 1.5 Answer an unexpected failure with `error.html` at 500, logging the cause through the request's logger and never rendering it; verify Failure reading Today with a service whose `ListIssues` fails, as `brokenService` does in `internal/httpapi/server_test.go`
- [ ] 1.6 Leave out a pick that is deleted or purged between the list and its read; verify with a service whose `GetIssue` answers `issue_not_found` for one pick and one that returns a pick deleted: the page answers 200 and lists only the others

## 2. Server

- [ ] 2.1 Make `newAPI` in `internal/httpapi/server_test.go` mount `web.New` at `/` as `serve` does. Register `/api/` and `/healthz` with no method, answered by `miss`, and make `miss` skip both when probing; verify Unknown path on `/api/nowhere`, Wrong method (`POST /healthz` naming `GET, HEAD`), Missing record and missing path, and the new Path outside the API. Unknown path fails when the `/api/` catch-all is removed, since the pages would answer it
- [ ] 2.2 Log the route from `r.Pattern` after serving when it is set, else the route found before the checks, and log `/`, `/api/` and `/healthz` as `unmatched`; comment at the pages' hand-off to their mux that the request must not be copied there; verify Logged page and Logged miss, with Logged request and `TestMountedHandler`'s three `/mcp` entries unchanged

## 3. Command line

- [ ] 3.1 Mount `web.New(st, a.now)` at `/` in `serveCmd`, print `Today is on http://<addr>/today` as a second line, and say in its help that it serves the pages; verify `TestServeStopsOnASignal` also asks `GET /today` and gets 200 (Commands), and still reads the address from the first line
- [ ] 3.2 Add `html` and `css` to `include_ext` in `.air.toml`; verify `make dev` restarts the server on a change to `site.css`

## 4. Wrap up

- [ ] 4.1 In `README.md`, name the Today page in "Serving the API"; in `docs/roadmap.md`, add `add-web-today` to the web phase and take Today and Someday out of the `add-web-list` row, since `add-today` cut both to the pick; verify they read correctly
- [ ] 4.2 Run `make check`; verify it passes. Run `./todos serve` with `TODOS_DB` set inline to a scratch database, pick two issues, one on an earlier day and one with a link and two lines of notes, and open `/today` in a browser to see both rows, the carried-over day, the link opening its address, the notes opening on two lines, and the stylesheet applied
