## Context

See proposal.md for why. The repo holds the Go application (`cmd/`, `internal/`) and its OpenSpec specs; the Worker is new and shares nothing with the Go build. A larger Workers project we studied (nine Workers, four environments, a separate Worker for its Durable Object) settled several platform questions this design reuses, and showed what a single-user app can leave out.

## Goals / Non-Goals

**Goals:**
- A Worker that type-checks, lints, tests and runs locally with one command each, and is checked by `make check`.
- The Durable Object and migration pattern every later change builds on, tested against real Durable Object storage.

**Non-Goals:**
- Deploying, environments, secrets, custom domains.
- Any list table, MCP, OAuth, assets or cron. The Wrangler config gains those bindings in the changes that need them.

## Decisions

### Layout: `worker/` as its own project
`worker/` holds `package.json`, the lockfile, `wrangler.jsonc`, `tsconfig.json`, the generated `worker-configuration.d.ts`, `src/` and `test/`. Nothing outside it is a JavaScript project. The Go module ignores it with an `ignore ./worker` directive in `go.mod`, so `go test ./...` and golangci-lint never walk `node_modules`. Alternative: `src/` at the root, which mixes `package.json` and `node_modules` in with `go.mod` and makes removing the Go code later an untangling job.

### pnpm, Node 22
pnpm with a committed `pnpm-lock.yaml`, pinned through the `packageManager` field, and Node 22 pinned in `.nvmrc` and `engines`. It matches the owner's other Worker project. npm and Bun would also work; the tests run on the Workers runtime either way.

### One Worker, one Durable Object class, RPC
The entry file exports the fetch handler and the `Workspace` class, which extends `DurableObject` from `cloudflare:workers`. The Worker reaches it with `env.WORKSPACE.getByName("default")` (or `idFromName` then `get`), the one fixed name that makes every request share a database. The Worker calls typed RPC methods on it, starting with `health()`, rather than forwarding HTTP requests to a `fetch` on the object, so routing lives in one place and the object's surface is plain methods. Alternative: a separate Worker for the object bound by `script_name`, which the studied project uses for its multi-Worker setup; one Worker needs none of it.

### SQLite from the first migration
The Wrangler migration declaring the class uses `new_sqlite_classes` at tag `v1`. A class created with the older key-value storage cannot be switched to SQLite later, so this cannot be deferred.

### Schema migrations inside the object
Migrations are an ordered list of `{ version, sql }` in `src/migrations.ts`. The constructor runs them inside `ctx.blockConcurrencyWhile`, so no request is served until they finish:
- Read the version from a `schema_version` table, treating a missing table as 0. Migration 1 creates that table.
- For each migration above the current version, run its SQL and record its version in one `ctx.storage.transactionSync`, so a failure rolls both back.
- If the recorded version is above the latest known, keep the error instead of throwing, and have every RPC method throw it. Throwing from the constructor would reset the object and retry on every request with nothing logged usefully.

The migration runner takes the storage and the migration list as arguments, so tests can run it with a failing or future list. The studied project ran `CREATE TABLE IF NOT EXISTS` on every wake with no version; that cannot add a column or change a table later, which the store's port will need.

### Hono for routing
Hono routes `GET /healthz` and turns everything else into the error shape through `notFound` and `onError`. It is small, runs on Workers natively, and is what the agents SDK and OAuth provider examples sit beside. Alternative: a hand-written `switch` on the path, fine for one route, but the next changes add `/mcp`, OAuth routes and `/api/*`.

### Errors and logging
One `AppError` carries a code (`not_found`, `invalid`, `conflict`, `internal`) and a status. `onError` answers `{"error":{"code","message"}}`; anything that is not an `AppError` becomes `internal` with a fixed message and is logged with `console.error` as one object holding the message, the path and the error. Logs are plain objects so Workers Logs indexes their fields. Request ids wait for the MCP change, where there are requests worth correlating.

### Generated types only
`wrangler types` writes `worker-configuration.d.ts` with both the runtime types and `Env`; it is committed, and `@cloudflare/workers-types` is not installed. `pnpm check` regenerates it and fails if it changed, so a binding added to `wrangler.jsonc` without regenerating is caught. The studied project listed both the generated file and the package, which is redundant.

### Tests on the Workers runtime
Vitest with `@cloudflare/vitest-pool-workers`, configured from `wrangler.jsonc`, so tests run in the same runtime as production with real Durable Object SQLite storage, isolated per test. Request tests go through `SELF.fetch`; migration tests use `runInDurableObject` to reach the object's storage and call the runner with test migration lists. The Durable Object is never mocked; the studied project mocked it and so never tested it.

### Lint and format
ESLint with `typescript-eslint`'s type-aware recommended rules, which catch floating promises, the easiest way to lose work in a Worker, and Prettier for formatting. `pnpm check` runs `tsc --noEmit`, the types check, ESLint, `prettier --check` and the tests. Biome was considered as one tool for both; it lacks the type-aware promise rules.

### Make targets
`make worker-install` runs `pnpm install --frozen-lockfile` in `worker/`, `make worker-dev` runs `wrangler dev`, and `make check` runs `pnpm check` in `worker/` after the Go checks. `make check` fails with a pointer to `make worker-install` when `worker/node_modules` is missing.

### Versions
Exact versions pinned in `package.json`: the newest releases at least two weeks old on 2026-10-17, held back where a peer range requires it. `compatibility_date` is set to the date the change is applied and only moved deliberately.

| Package | Version | Note |
|---|---|---|
| pnpm | 12.9.0 | `packageManager` |
| wrangler | 4.147.0 | needs Node 22 or later |
| typescript | 6.0.3 | 7.x is newer, but typescript-eslint supports below 6.1 |
| vitest | 4.1.11 | 5.x is newer, but the Workers pool supports 4.1 only |
| @cloudflare/vitest-pool-workers | 0.22.0 | |
| hono | 4.13.12 | |
| eslint | 10.12.0 | |
| @eslint/js | 10.0.1 | |
| typescript-eslint | 8.71.0 | |
| prettier | 3.9.9 | |
| globals | 17.13.0 | |

If the pinned versions no longer install together when the change is applied, take the newest compatible ones and update this table.

## Risks / Trade-offs

- [Local and deployed behaviour differ, as the studied project found with alarms] → Tests run on the Workers runtime; deploying is a separate change that adds its own smoke check.
- [`make check` now needs Node and installed dependencies] → It says how to install them; Go-only work can still run `make test`.
- [Pinned versions age] → Accepted; they are updated deliberately, with the lockfile.
- [A schema error stored instead of thrown keeps a broken object running] → Every request fails with `internal` and the error is logged on each one, so it is visible, and nothing writes to a database the Worker does not understand.

## Migration Plan

Nothing deployed and no data. Rolling back is deleting `worker/` and reverting `Makefile`, `go.mod` and `.gitignore`.
