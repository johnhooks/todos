## Why

`docs/plans/mcp-server.md` moves the app to Cloudflare: one Worker in TypeScript, with the list in a single Durable Object's SQLite database, serving MCP, the web page and scheduled link refresh. Before any of that can be ported, the Worker itself has to exist, build, test and run locally, so each later change adds behaviour instead of setting up tooling.

## What Changes

- A new TypeScript Worker project in `worker/`, self-contained with its own package manifest, config and tests, beside the Go code, which stays as the reference.
- One Durable Object class that holds the list. It owns a SQLite database and applies schema migrations, in order and once each, before it serves anything. The first migration creates only the table that records the schema version; the list's tables come with the port.
- A health endpoint that answers only when the Durable Object and its database respond, and a JSON error for any other path.
- Local development and tests that run on the Workers runtime, not Node, so Durable Object storage behaves as deployed.
- `make check` runs the Worker's type check, lint and tests after the Go checks.

Not in this change: deploying, MCP, OAuth, the web page, cron triggers, porting the store. Each is its own change.

## Capabilities

### New Capabilities
- `worker`: the Cloudflare Worker's runtime contract: the single Durable Object that holds the list, schema migrations inside it, the health endpoint and the error shape for unknown paths.

### Modified Capabilities

None. The Go application's specs describe the reference version and do not change.

## Impact

- New `worker/` directory: package manifest and lockfile, Wrangler config, TypeScript config, source and tests.
- `Makefile`: `check` also checks the Worker; new targets to install its dependencies and run it locally.
- `.gitignore`: the Worker's dependencies, build output and local secrets file.
- `docs/roadmap.md`: a row for this change. Rewriting the roadmap's decisions for Cloudflare is left to its own docs change.
- New dependencies, all development-time except the runtime itself: Wrangler, TypeScript, the Workers Vitest integration and a linter.
