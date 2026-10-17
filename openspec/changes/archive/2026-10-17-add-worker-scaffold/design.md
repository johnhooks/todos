## Context

See proposal.md for why. The repo holds the Go application (`cmd/`, `internal/`) and its OpenSpec specs; the Worker is new and shares nothing with the Go build. A larger Workers project we studied (nine Workers, four environments, a separate Worker for its Durable Object) settled several platform questions this design reuses, and showed what a single-user app can leave out. A hexagonal PHP codebase we studied supplied the layering: package by feature, ports in each feature's domain, one use case per class, a transaction port with an after-commit queue.

## Goals / Non-Goals

**Goals:**
- A Worker that type-checks, lints, tests and runs locally with one command each, and is checked by `make check`.
- The data model and the core of the store, in the layers every later change builds on, tested against real Durable Object storage.

**Non-Goals:**
- Deploying, environments, secrets, custom domains, authentication.
- Views, deletes, links, relations, MCP, assets and cron. The Wrangler config gains bindings in the changes that need them.

## Decisions

### Layout: `worker/` as its own project
`worker/` holds `package.json`, the lockfile, `pnpm-workspace.yaml`, `wrangler.jsonc`, `tsconfig.json`, the generated `worker-configuration.d.ts`, `src/` and `test/`. Nothing outside it is a JavaScript project. The Go module ignores it with an `ignore ./worker` directive in `go.mod`, so `go test ./...` and golangci-lint never walk `node_modules`, and `make fmt` and the format check cover `cmd` and `internal` only. Alternative: `src/` at the root, which mixes `package.json` and `node_modules` in with `go.mod` and makes removing the Go code later an untangling job.

### pnpm, Node 22
pnpm with a committed `pnpm-lock.yaml`, pinned through the `packageManager` field, and Node 22 pinned in `.nvmrc` and `engines`. It matches the owner's other Worker project. pnpm runs no dependency build scripts unless allowed, so `pnpm-workspace.yaml` allows `esbuild` and `workerd`, which download their binaries that way.

### Hexagonal layers, by feature
`src/` is grouped by feature, `issue`, `project`, `label`, `comment` and `history`, plus `shared`, each with:
- `domain/`: models, value rules and `domain/contracts/`, the ports adapters implement (`IssueRepository`, `IssueReader`, `History`, `Clock`, `Transaction`).
- `application/`: one class per use case with `execute()`, commands for writes and queries for reads.
- `infrastructure/`: the SQLite adapters.
- `provider.ts`: the feature's bindings in the container.
- `types.ts`: the feature's shared types, and nothing else.

A feature uses another only through its domain contracts and types, such as `AddIssue` checking a project through `ProjectRepository`. ESLint enforces the direction: a domain file or `types.ts` may not import application, infrastructure, Hono or the Workers runtime, and an application file may not import infrastructure or the runtime. `max-classes-per-file` is 1, and a `types.ts` may hold no function, class, enum or value. Alternative: layers at the top (`domain/`, `application/`, `infrastructure/`), which scatters each feature across three trees.

### Writes through the domain, reads straight to views
A write loads a model through its repository, applies the model's rules and saves it: `Issue.draft()` and `issue.update()` port the Go `applyIssueRules`, returning the changed fields that history records, or null when nothing changed. Models are classes with a private constructor and a `declare private` member, so an object literal of the same shape cannot pass as one and skip the rules. A read goes through a reader port whose only adapter is SQLite, returning plain views with the command line's field names, since a read changes nothing a rule could protect. Repositories get an in-memory adapter for use case tests, held to the SQLite one by a shared contract suite; readers do not, since their SQL is the behaviour.

### Synchronous ports and the transaction
Durable Object storage is synchronous, and `transactionSync` cannot hold an `await`, so every port is synchronous and each use case runs in one `Transaction.run()`, with its history recorded inside it. `DurableTransaction` keeps a depth and an after-commit queue, so it is a singleton in the container: a second instance would see depth 0 and run after-commit work early, the bug a studied codebase fixed by making its transaction a singleton. Two platform facts shape it:
- A callback that returns a promise is turned into a rollback, rather than committing whatever ran before its first `await`.
- Durable Objects have no savepoints: a nested `transactionSync` joins the outer one, and `SAVEPOINT` SQL is refused. So when a nested run throws, the outer transaction rolls back too, even if the error was caught, rather than committing half of the inner run.

### A container wired by hand
TypeScript keeps no constructor types at runtime, so nothing can be autowired, and Wrangler bundles with esbuild, which does not emit the decorator metadata that container libraries need. A small `Container` with typed `Token`s offers `singleton` and `bind`, and reports a missing or circular binding by name. Each feature's `provider.ts` registers its bindings; `workspace/container.ts` is the composition root, built once per Durable Object. Alternative: `typed-inject`, which makes each class list its dependencies for the container.

### One Worker, one Durable Object, RPC
The entry file exports the Hono app and the `Workspace` class, which extends `DurableObject` from `cloudflare:workers`. The Worker reaches it with `env.WORKSPACE.getByName("default")`, the one fixed name that makes every request share a database. The Worker calls typed RPC methods on it, one per use case, rather than forwarding HTTP requests to a `fetch` on the object, so routing lives in one place and the object's surface is plain methods. Values crossing RPC are structured-cloned, so a class instance arrives without its methods and a thrown error without its fields. RPC methods therefore return plain views inside an `Outcome`, `{ok, value}` or `{ok, error}`, and take ids as plain numbers, checked on arrival.

### SQLite from the first migration, and the whole schema in it
The Wrangler migration declaring the class uses `new_sqlite_classes` at tag `v1`, since a class created with key-value storage cannot be switched to SQLite later. Schema migration 1, in `shared/infrastructure/schema.ts`, is the Go store's six migrations folded into one, with these differences:
- Names are unique through `COLLATE NOCASE`, ignoring ASCII case, instead of a `name_key` written by a custom `fold()` function, which Durable Objects cannot register.
- Every table that holds records uses `AUTOINCREMENT`, so an id in history always names the same record.
- `links` gains `refresh_error`, for a refresh that fails once the Worker refreshes links itself.

### Schema migrations inside the object
Migrations are an ordered list of `{ version, sql }`. The constructor runs them synchronously, so they finish before any request is served:
- Read the version from a `schema_version` table, treating a missing table as 0. Migration 1 creates that table.
- For each migration above the current version, run its SQL and record its version in one `transactionSync`, so a failure rolls both back.
- If the recorded version is above the latest known, or a migration fails, keep the error instead of throwing, and fail every RPC method with it. Throwing from the constructor would reset the object and retry on every request.

The runner takes the storage and the migration list as arguments, so tests run it with a failing or future list. The studied Workers project ran `CREATE TABLE IF NOT EXISTS` on every wake with no version, which cannot change a table later.

### Hono for routing
Hono routes `/healthz` and `/api/*`, answers 405 for a known path asked with another method, and turns everything else into the error shape through `notFound` and `onError`. It is small, runs on Workers natively, and is what the agents SDK and OAuth provider examples sit beside. The adapter checks each body field's JSON type and maps snake_case to the domain's inputs; what a value may be is the domain's to decide.

### Errors and logging
A `DomainError`, subclassed as `InvalidError`, `NotFoundError` and `ConflictError`, carries a code and, for one field, its name. The Workspace turns it into the error body; anything else is a bug, logged with `console.error` as one object holding the operation and the error, and answered as `internal` with a fixed message. Logs are plain objects so Workers Logs indexes their fields. Request ids wait for the MCP change.

### Generated types only
`wrangler types` writes `worker-configuration.d.ts` with both the runtime types and `Env`, typing the `WORKSPACE` binding with the class's RPC methods. It is committed, and `@cloudflare/workers-types` is not installed. `pnpm check` runs `wrangler types --check`, so a binding added to `wrangler.jsonc` without regenerating fails.

### Tests on the Workers runtime
Vitest with `@cloudflare/vitest-pool-workers`, configured from `wrangler.jsonc`, so tests run in workerd with real Durable Object SQLite storage. Storage is shared within a run, so tests that touch it either use a uniquely named object or call `reset()` after each test. Request tests go through `exports.default.fetch`; storage tests use `runInDurableObject`; use case tests wire the real container on fresh storage with a frozen clock, or use the in-memory adapters. The Durable Object is never mocked; the studied project mocked it and so never tested it. Coverage uses Istanbul, which instruments the source, since V8's coverage needs Node's inspector, which workerd lacks; `pnpm coverage` reports it, outside `make check`.

### Lint and format
ESLint with `typescript-eslint`'s strict type-aware rules, which catch floating and misused promises, the easiest way to lose work in a Worker, plus the layer and file rules above, and Prettier for formatting. `pnpm check` runs the types check, `tsc --noEmit`, ESLint, `prettier --check` and the tests. Biome was considered as one tool for both; it lacks the type-aware promise rules.

### Make targets
`make worker-install` runs `pnpm install --frozen-lockfile` in `worker/`, `make worker-dev` runs `wrangler dev`, and `make check` runs `pnpm check` in `worker/` after the Go checks, failing with a pointer to `make worker-install` when `worker/node_modules` is missing.

### Versions
Exact versions pinned in `package.json`: the newest releases at least two weeks old on 2026-10-17, held back where a peer range requires it. `compatibility_date` is 2026-08-15, a date both Wrangler's workerd and the test pool's older workerd know, and is moved deliberately with the versions.

| Package | Version | Note |
|---|---|---|
| pnpm | 12.9.0 | `packageManager` |
| wrangler | 4.147.0 | needs Node 22 or later |
| typescript | 6.0.3 | 7.x is newer, but typescript-eslint supports below 6.1 |
| vitest | 4.1.11 | 5.x is newer, but the Workers pool supports 4.1 only |
| @cloudflare/vitest-pool-workers | 0.22.0 | |
| @vitest/coverage-istanbul | 4.1.11 | matches vitest |
| hono | 4.13.12 | the one runtime dependency |
| eslint | 10.12.0 | |
| @eslint/js | 10.0.1 | |
| typescript-eslint | 8.71.0 | |
| prettier | 3.9.9 | |
| globals | 17.13.0 | |

## Risks / Trade-offs

- [The HTTP API has no authentication] → It runs locally only; deploying waits for the OAuth change.
- [Snoozes are judged by the UTC date, and the Go store used the machine's local date] → `port-list-query` adds a `TIME_ZONE` setting.
- [Local and deployed behaviour differ, as the studied project found with alarms] → Tests run on the Workers runtime; deploying is a separate change that adds its own smoke check.
- [`make check` now needs Node and installed dependencies] → It says how to install them; Go-only work can still run `make test`.
- [A schema error kept instead of thrown leaves a broken object running] → Every request fails with `internal` and the error is logged, so it is visible, and nothing writes to a database the Worker does not understand.
- [No savepoints means a caught inner failure still rolls back the whole write] → Intended: use cases check before they write, and a write is all or nothing.
- [Pinned versions age] → Accepted; they are updated deliberately, with the lockfile.

## Migration Plan

Nothing deployed and no data. Rolling back is deleting `worker/` and reverting `Makefile`, `go.mod` and `README.md`.
