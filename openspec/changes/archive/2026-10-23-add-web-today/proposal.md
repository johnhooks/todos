## Why

`add-today` made the list say what today holds, but only a terminal or an agent can show it. A page that `todos serve` already has the address for is the first step to the web pages on the roadmap, and Today is the smallest of them: one filter, never paged, read whole.

The server cannot hold a page yet. Every path it does not know answers in JSON, so a page mounted beside the API would either take the API's misses or have its own answered in JSON.

## What Changes

- **A Today page.** `GET /today` lists every issue picked for today, as `todos today` does: in the store's order, never paged. Each row shows the issue's id, priority and title; when they apply, who it waits on or is owed to, its due date, its project, its labels, and the day it was picked when that is before today, so carry-over is plain; its links, so the pull request, ticket or thread is one click away; and its notes, closed until opened, so the page explains each item without an agent. Nothing picked says so. `GET /` sends the browser to `/today`.
- **Read only.** The page changes nothing and runs no script. htmx arrives with the first action, in `add-web-actions`.
- **Plain HTML and one stylesheet,** both built into the binary. Stored text is always shown as text. The stylesheet sets its colours, type, spacing and row height as custom properties on `:root`, and names its classes in BEM. One light palette for now; theming stays under "Later".
- **Pages answer their own errors in HTML:** a path with no page, a method a page does not take, and an internal failure, whose cause is logged and never shown.
- **The API keeps its misses.** A path under `/api/`, and `/healthz`, still answers 404 and 405 in the JSON error shape. Every other path belongs to the pages. `GET /nowhere` now gets the pages' 404 instead of JSON. **BREAKING** only for a client that relied on that, and none does: the command line and MCP use only `/api/`, `/healthz` and `/mcp`.
- **The request log names the page's route,** such as `GET /today`, not the pattern the pages are mounted at.
- `todos serve` says where the Today page is when it starts.

## Capabilities

### New Capabilities

- `web`: the pages `todos serve` serves: Today, the stylesheet, and how a page answers a path, a method or a failure it cannot serve.

### Modified Capabilities

- `http-api`: a 404 or 405 in the JSON error shape is for paths under `/api/` and `/healthz`, and the request log names the route of the handler that answered.
- `cli`: `serve` also serves the pages that `web` describes.

## Impact

- `internal/web`, new: the handler, its templates and stylesheet embedded with `go:embed`, and its tests.
- `internal/httpapi/server.go`: the misses under `/api/` and `/healthz`, and the route the request log records.
- `internal/cli/serve.go`: mounting the pages at `/`, and the line it prints on start.
- `.air.toml`: rebuilding on a change to a template or the stylesheet, not only Go.
- `README.md` and `docs/roadmap.md`: the page, and the web phase brought up to date with `add-today`.
- No new dependency: `html/template` and `embed` are the standard library.
