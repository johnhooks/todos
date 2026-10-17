## 1. Project

- [x] 1.1 Create `worker/` with `package.json` (the versions in design.md, `packageManager` pnpm, `engines` Node 22), `.nvmrc`, `pnpm-workspace.yaml` allowing the `esbuild` and `workerd` builds, `tsconfig.json` with strict flags and `erasableSyntaxOnly`, and `wrangler.jsonc` (the `WORKSPACE` binding and migration `v1` with `new_sqlite_classes: ["Workspace"]`); verified `pnpm install` succeeds and writes `pnpm-lock.yaml`
- [x] 1.2 Add `ignore ./worker` to `go.mod`, the Worker's ignores to `worker/.gitignore`, and limit `make fmt` and the format check to `cmd` and `internal`; verified `make check`'s Go steps pass with `worker/node_modules` present and `git status` shows no ignored directory
- [x] 1.3 Generate `worker-configuration.d.ts` with `wrangler types` and add `types:check` (`wrangler types --check`); verified it passes and that the binding is typed with the class's RPC methods

## 2. Shared kernel

- [x] 2.1 Write the shared domain: the `DomainError` classes, branded ids, timestamps, paging, the text and date rules ported from Go, and the `Clock` and `Transaction` ports; verified by the text, date, id and paging tests
- [x] 2.2 Write `Sql`, `DurableTransaction` (singleton, after-commit queue, async callbacks rolled back, a failed nested run rolling back the outer), `SystemClock` and the `Container` with `Token`; verified by their tests against real storage, including that nested `transactionSync` and `SAVEPOINT` give no partial rollback
- [x] 2.3 Write the migration runner and schema migration 1 with the whole data model; verified the New database, Restart, Failed migration and Newer database scenarios

## 3. Features

- [x] 3.1 Port issues: the `Issue` model and its rules, `AddIssue`, `UpdateIssue`, `GetIssue`, the stand-in `ListIssues`, and the SQLite repository and reader; verified by domain tests, the repository contract suite against SQLite and in memory, `AddIssue` through in-memory ports, and the reader against SQLite, including the Sub-issue takes its parent's project and Update that changes nothing scenarios
- [x] 3.2 Port projects: the `Project` model, `AddProject`, the stand-in `ListProjects`, and the SQLite repository and reader; verified the Name in another case and Letters outside ASCII scenarios and the reader's filters, counts, order and paging
- [x] 3.3 Port labels, comments and history: `AddLabel`, `RemoveLabel`, `AddComment`, `SqliteHistory` and `GetIssueHistory`; verified the Label added twice and Rejected write scenarios and history's grouping, order and entry point checks
- [x] 3.4 Register each feature in its `provider.ts`, and build the container in `workspace/container.ts`

## 4. Workspace and HTTP

- [x] 4.1 Write `Workspace` with migrations in its constructor, a kept schema error failing every method, and RPC methods returning an `Outcome`; verified the Two requests see the same database scenario, ids checked on arrival, and internal errors hidden and logged
- [x] 4.2 Write the Hono app with `/healthz`, the HTTP API routes, the listing stand-in, 405s and the error shape; verified the Healthy, Unknown path, Field at fault, Wrong method, Adding an issue, Wrong JSON type, Entry point recorded and Closed issues left out scenarios end to end
- [x] 4.3 Configure ESLint (strict type-aware rules, the layer rules, `max-classes-per-file`, types-only `types.ts`) and Prettier, and the `check` script; verified `pnpm check` passes and that a domain file importing infrastructure, a file with two classes and a `types.ts` holding a value each fail lint

## 5. Make, docs and coverage

- [x] 5.1 Add `worker-install` and `worker-dev`, and run `pnpm check` from `make check`; verified `make check` passes and `wrangler dev` serves `/healthz` and the API locally
- [x] 5.2 Add `pnpm coverage` with Istanbul; verified it reports 98.8% of statements and 92% of branches, the rest defensive
- [x] 5.3 Add the Worker's commands to `README.md`
- [x] 5.4 Add `add-worker-scaffold` and `port-list-query` rows to `docs/roadmap.md`, in a new Worker phase ahead of MCP
