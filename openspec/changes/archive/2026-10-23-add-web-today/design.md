## Context

See proposal.md for why. The relevant code today:

- **Server:** `httpapi.Server` is the whole HTTP front door. `ServeHTTP` limits the body, runs the host and cross-origin checks, and answers any path no pattern matches through `miss`, which probes each method to build a 405's `Allow` and otherwise answers 404, both in the JSON error shape. `Mount` adds a handler behind the same checks and log; MCP is mounted at `/mcp`.
- **Request log:** the route is the pattern `s.mux.Handler(r)` finds before the checks, so a refused request is still logged with the route it asked for (`TestMountedHandler` counts three `/mcp` entries, two of them refusals). A miss is logged as `unmatched`.
- **Today:** `todos today` lists `query.View{Filters: []query.Filter{query.Is("today", true)}, PerPage: query.EveryMatch}` through `ListIssues`. `store.Issue.TodaySince` holds the pick's local date, and the store's `today()` is `s.now()` in the local zone. `todos today` prints `picked <day>` on every pick; `fix-today-pick-day` brings it to the page's rule.
- **Links and notes:** `ListIssues` returns `Notes` but no links. `GetIssue` returns an `IssueDetail` with `Links`, and also returns a deleted issue; only a purged one answers `issue_not_found`. Store reads log at debug. Every link kind but `file` holds an `http` or `https` URL, since `links.Parse` accepts no other scheme.
- **Serving:** `serveCmd` builds `httpapi.NewServer`, mounts MCP and prints `Serving the API on http://<addr> and MCP on ...`. `TestServeStopsOnASignal` reads the address up to the first space after that prefix.
- **Dev loop:** `.air.toml` rebuilds on `.go` files only.

## Goals / Non-Goals

**Goals:**
- A page package that later lists and actions grow from: its own routes, templates, stylesheet and errors, reading the store as MCP does.
- The API's JSON answers unchanged for every path the command line and MCP use, with the pages mounted beside them.

**Non-Goals:**
- Any script, htmx included, and any write. `add-web-actions` brings both.
- An issue page. Titles are plain text until a page exists to link to.
- A dark palette, a considered visual design, or keeping long titles from crowding the details; all under "Later" on the roadmap.
- Sign-in for pages. Until `add-auth`, the pages are behind the same loopback-only protection as the API.

## Decisions

### Pages call `store.Service` directly

`web.New(svc store.Service, now func() time.Time) http.Handler`, mounted by `serveCmd` at `/` with `api.Mount("/", web.New(st, a.now))`. This is how MCP reaches the store, and the store's rules and messages apply unchanged.

- *Alternative: a SPA over the JSON API.* It would bring Node and a bundler into a one-binary Go project, and repeat on the client what the store already decides.
- *Alternative: pages that read through `httpapi.Client`.* A loopback round trip to the same process, for nothing.

`now` is the app's clock, so a test fixes the day a page calls today. It decides only whether a pick's day is before today.

### Each pick read whole

Today lists the picks with `ListIssues` for which issues and in what order, then reads each with `GetIssue` for its links. A row renders from the `IssueDetail`, so its fields and its links come from one read. Today is small by design, the reads are local SQLite in one request, and they log at debug, so a page load adds no log lines at the default level.

The list and the reads are not one snapshot. A pick deleted or purged between them is left out (`DeletedAt` set, or `issue_not_found`); any other failure of a read is the page's 500.

- *Alternative: links in `ListIssues`.* A store and API change that every list would pay for, to save reads on a page that never pages.

### The API keeps its misses through catch-all patterns

`routes()` registers `/api/` and `/healthz`, with no method, both answered by `miss`. `ServeMux` prefers the more specific pattern, so `GET /api/issues` still beats `/api/`, `GET /healthz` beats `/healthz`, and `/api/` beats the pages at `/`. A path under the API therefore never reaches the pages, whatever is mounted.

`miss` skips a catch-all when it probes the other methods; otherwise every method would match and `Allow` would name them all.

- *Alternative: split the front door from the API into separate types and muxes.* Clearer on paper, but it moves the checks, the body limit and the log for no change in behaviour.
- *Alternative: choose JSON or HTML by `Accept`.* Less predictable than the path, and `curl` sends `*/*`.

### The request log reads the route after serving

`ServeMux` sets `r.Pattern` on the request it hands down, and the pages' own mux sets it again on the same request. So after serving, `r.Pattern` holds the most specific pattern that answered, such as `GET /today`. The log uses it when it is set, and otherwise the route found before the checks, which keeps a refused request logged as now.

A catch-all (`/`, `/api/`, `/healthz`) says only that nothing matched, so it is logged as `unmatched`. The pages register their own miss as their mux's `/`, so a page miss ends with `r.Pattern` at `/` too.

This holds only while nothing between the server and the pages' mux copies the request (`r.WithContext`, `r.Clone`): the inner pattern would be set on the copy. A comment says so where the pages' handler serves its mux, and the Logged page test fails if it breaks.

### Routes in the pages

- `GET /{$}` redirects to `/today` with 302, so each list keeps one address as more arrive.
- `GET /today` renders Today.
- `GET /assets/{name}` serves a file from the embedded `assets/` directory with `http.ServeFileFS`, which sets `text/css; charset=utf-8` from the extension. A name it does not hold, or a directory, gets the pages' 404, so there is never a file listing.
- `/` is the pages' miss: 405 with `Allow` when another method of the path has a route (probing as `miss` does, and skipping `/`), else 404.

The pages' miss duplicates the probing in `httpapi.miss` rather than sharing it: one answers JSON and one HTML, and `web` does not import `httpapi`.

### Templates and stylesheet embedded, parsed once

`internal/web/templates/` holds `layout.html` (the document, the stylesheet link and a `content` block), `today.html` and `error.html`; `internal/web/assets/site.css` the stylesheet. Each page's template set is parsed at package start with `template.Must`, so a broken template fails every test rather than a request. A page renders into a buffer and is written only once it rendered, so a template failure answers a clean 500 instead of half a page.

`html/template` escapes every value for its context, which is what keeps stored text text. Nothing is passed as `template.HTML`.

Every page answer sets:

```text
Content-Type: text/html; charset=utf-8
Content-Security-Policy: default-src 'none'; style-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'
```

`base-uri`, `form-action` and `frame-ancestors` do not fall back to `default-src`, so they are named. `add-web-actions` adds `script-src 'self'` and `form-action 'self'` when htmx arrives.

- *Alternative: read templates from disk in development.* Two code paths; air rebuilding on `.html` and `.css` is enough.

### The page in BEM, styled through custom properties

Two blocks. `today` is the page; `issue` is a row, so Upcoming and the Logbook can reuse it.

```html
<main class="today">
  <header class="today__header">
    <h1 class="today__heading">Today</h1>
    <p class="today__count">3 picked</p>
  </header>
  <ol class="today__list">
    <li class="issue issue--carried">
      <span class="issue__id">41</span>
      <span class="issue__priority issue__priority--urgent">urgent</span>
      <span class="issue__title">Reply to review on acme/repo#12</span>
      <ul class="issue__details">
        <li class="issue__detail">picked 2026-10-19</li>
      </ul>
      <ul class="issue__links">
        <li><a class="issue__link" href="https://github.com/acme/repo/pull/12" target="_blank" rel="noopener">acme/repo#12</a></li>
        <li><span class="issue__link issue__link--file">/srv/notes/plan.md</span></li>
      </ul>
      <details class="issue__notes">
        <summary class="issue__notes-summary">Notes</summary>
        <p class="issue__notes-body">Approved, has conflicts.
After the rebase it goes to QA.</p>
      </details>
    </li>
  </ol>
</main>
```

With nothing picked, `today__empty` replaces the list. Details use the command line's words (`waiting`, `waiting on Sam Lee`, `owed to ...`, `due 2026-10-30`, `picked 2026-10-19`, `project Launch`, `labels a b`) in its order. Blocked-by and sub-issue counts are left out to keep the row short; adding them is a template change.

- **Links:** a link reads as its ref (`acme/repo#12`, `ABC-123`), the form a person types, and opens in a new tab (`target="_blank" rel="noopener"`), so the page stays open as the day's list. A `file` link is text: a page served over `http` cannot open a local path. The cached `Title` is empty until `add-link-refresh` fills it, so it is not used yet. `html/template` also refuses an unsafe scheme in `href`, which covers a row stored before links were checked.
- **Notes:** a `<details>` only when the issue has notes, closed by default, with `white-space: pre-wrap` on the body so line breaks show and nothing is parsed as markup. Ticking checkboxes in notes is `add-web-actions`.

`site.css` defines on `:root` the only literal values: colours (`--color-bg`, `--color-surface`, `--color-text`, `--color-muted`, `--color-line`, `--color-accent`), fonts (`--font-sans`, `--font-mono` for ids and dates), sizes (`--text-sm`, `--text-md`, `--text-lg`), spacing in 4 px steps (`--space-1` to `--space-4`), `--row-height` and `--radius`. Class rules use only those properties, so a dark palette later is one block reassigning the colours. The look is flat and dense: one-pixel lines, no shadows or gradients, the accent only on urgent priority.

### Small edges

- `serve` prints a second line, `Today is on http://<addr>/today`, so the first line and its test are unchanged. Its help says it serves the pages too.
- `.air.toml` adds `html` and `css` to `include_ext`.
- The page header shows the local date beside "Today".

## Risks / Trade-offs

- [A request copied between the server and the pages' mux loses the page's route in the log] → The comment at the hand-off, and the Logged page test.
- [A browser asks for `/favicon.ico` on each load, logged as an unmatched 404] → Harmless; a favicon can come with the visual design.
- [A page on a host that is not loopback gets the JSON 403] → Only reachable by DNS rebinding or a mistyped address until sign-in; not a page anyone should land on.
- [Every template or style edit is a rebuild] → air rebuilds and restarts in about a second.
- [The page shows a pick made elsewhere only on reload] → Fine for a read-only page; htmx brings partial updates with the actions.
- [One read per pick] → Today never pages, and a Today long enough for the reads to show is a plan gone wrong. If it ever matters, links move into `ListIssues` without changing the page.
- [The page and `todos today` disagree on the pick day until `fix-today-pick-day` lands] → Both say the same thing for a carried-over pick; only a pick made today differs, by showing its day in the terminal.

## Migration Plan

No schema change. Deploying is rebuilding and restarting `todos serve`. Rolling back is reverting the commit.

## Tests

Following `docs/testing.md`, each behaviour is tested in the layer that owns it.

**Pages** (`internal/web`, through `ServeHTTP` of `web.New` over a real store on a temporary file, with a fixed clock; HTML checked by substrings on the BEM classes and ids, with no HTML parser added):
- **New tests:** Root goes to Today, Nothing from elsewhere, What today holds, Every pick on one page, Carried over (store clock set to each pick's day), Waiting on someone, Links on a row, File link, Notes on a row, Nothing picked, Markup in a title, Stylesheet served, Asset that does not exist, Path that is not a page, Wrong method on a page, and Failure reading Today, through a service whose `ListIssues` fails as `brokenService` does in `httpapi`.
- **A pick gone before it is read:** a service whose `GetIssue` answers `issue_not_found` for one pick, and another whose `GetIssue` returns one pick deleted; the page lists the other picks in both. It fails when a gone pick fails the page or renders.
- **Not new tests:** which issues are picked, and their order, are store rules the store tests cover.

**HTTP API:** `newAPI` mounts the pages at `/` as `serve` does, so every route test runs against the server as served.
- **Changed:** Unknown path asks `/api/nowhere`. Wrong method, unchanged, now proves the `/healthz` catch-all.
- **New tests:** Path outside the API, Logged page and Logged miss.
- **Kept:** `TestMountedHandler` still proves a mounted handler is behind the checks, and a refusal logged with its route; it covers the pages too, so no page test repeats it.

**Command line:** `TestServeStopsOnASignal` also asks `GET /today` and expects 200, the one check that `serve` mounts the pages (Commands).
