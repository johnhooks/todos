## Why

`docs/plans/mcp-server.md` moves the app to Cloudflare: one Worker in TypeScript, with everything in a single Durable Object's SQLite database, serving MCP, the web page and scheduled link refresh. Before any of those can be built, the Worker has to exist with the data model and the core of the store, built in the hexagonal layers the rest of the port will follow, so each later change adds behaviour to a working base.

## What Changes

- A TypeScript Worker project in `worker/`, self-contained with its own package manifest, config and tests, beside the Go code, which stays as the reference.
- One Durable Object class, `Workspace`, reached by the fixed name `default`, holding everything in its SQLite database. It applies schema migrations, in order and once each, before it serves anything. The first migration creates the whole data model ported from the Go store: projects, issues, labels and their assignments, links, comments, relations, and the history tables.
- The core of the store, in hexagonal layers per feature: adding and updating issues, adding comments, adding and removing labels, adding projects, and recording every write's history in the same transaction. Deleting, restoring, purging, links, relations and views come later.
- A local HTTP API over it, with JSON errors in the command line's shape, and a health endpoint that answers only when the database does.
- Local development and tests that run on the Workers runtime, not Node, so Durable Object storage behaves as deployed. A coverage report is one command.
- Lint rules that enforce the layers, one class per file, and each package's shared types in its `types.ts`.
- `make check` runs the Worker's checks and tests after the Go ones.

Not in this change: views and the full list query (`port-list-query`), deleting and restoring, links, relations, MCP, OAuth, the web page, cron triggers and deploying. Each is its own change.

## Capabilities

### New Capabilities
- `worker`: the Cloudflare Worker's contract: the one Durable Object and its migrations, the writes it has ported from the Go store and where it differs from them, the HTTP API, the health endpoint and the error shape.

### Modified Capabilities

None. The Go application's specs describe the reference version and do not change; the Worker's writes follow them.

## Impact

- New `worker/` directory: package manifest and lockfile, pnpm workspace file allowing dependency builds, Wrangler, TypeScript, Vitest, ESLint and Prettier config, the generated runtime types, source and tests. Its own `.gitignore` keeps `node_modules`, `.wrangler`, `coverage` and `.dev.vars` out.
- `Makefile`: `check` also checks the Worker; new `worker-install` and `worker-dev` targets; `fmt` and the format check cover `cmd` and `internal` only.
- `go.mod`: `ignore ./worker`, so `./...` never walks `node_modules`.
- `README.md`: the Worker's commands.
- `docs/plans/mcp-server.md`: the plan this change starts on.
- `docs/roadmap.md`: a row for this change.
- Dependencies: `hono` at runtime; Wrangler, TypeScript, Vitest with the Workers pool and Istanbul coverage, ESLint with typescript-eslint, and Prettier for development.
