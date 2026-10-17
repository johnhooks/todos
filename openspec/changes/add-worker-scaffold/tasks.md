## 1. Project

- [ ] 1.1 Create `worker/` with `package.json` (the versions in design.md, `packageManager` pnpm, `engines` Node 22), `.nvmrc`, `tsconfig.json` and `wrangler.jsonc` (name, `main`, `compatibility_date`, the `WORKSPACE` Durable Object binding, migration `v1` with `new_sqlite_classes: ["Workspace"]`); verify `pnpm install` in `worker/` succeeds and writes `pnpm-lock.yaml`
- [ ] 1.2 Add `ignore ./worker` to `go.mod` and the Worker's `node_modules/`, `.wrangler/` and `.dev.vars` to `.gitignore`; verify `go test ./...` and `golangci-lint run ./...` pass with `worker/node_modules` present, and `git status` shows neither ignored directory
- [ ] 1.3 Generate `worker-configuration.d.ts` with `wrangler types` and add a `types:check` script that regenerates it and fails on a difference; verify the script passes, and fails after a binding is added to `wrangler.jsonc` without regenerating

## 2. Durable Object

- [ ] 2.1 Write the migration runner and `src/migrations.ts` with migration 1 creating `schema_version`; verify with `runInDurableObject` tests for the New database, Restart and Failed migration scenarios, using test migration lists for the last
- [ ] 2.2 Write `Workspace`, running migrations in `blockConcurrencyWhile`, keeping a newer-schema error and throwing it from every RPC method, with a `health()` method returning the schema version; verify the Newer database scenario in a test and that `health()` returns 1 on a new database

## 3. Worker

- [ ] 3.1 Write `AppError`, the Hono app with `GET /healthz` calling `health()` on the object named `default`, and `notFound` and `onError` producing the error shape and logging internal errors; verify with `SELF.fetch` tests for the Healthy, Unknown path, Wrong method and Internal failure scenarios, and that two requests reach the same object (Two requests see the same database)
- [ ] 3.2 Configure ESLint with `typescript-eslint` type-aware rules and Prettier, and a `check` script running `tsc --noEmit`, `types:check`, ESLint, `prettier --check` and the tests; verify `pnpm check` passes, and fails on an unawaited promise

## 4. Make and docs

- [ ] 4.1 Add `worker-install` and `worker-dev` targets, and run `pnpm check` in `worker/` from `make check`, failing with a pointer to `make worker-install` when `node_modules` is missing; verify `make check` passes, and `make worker-dev` serves `/healthz` locally with status 200
- [ ] 4.2 Add the Worker's commands to `README.md` and an `add-worker-scaffold` row to `docs/roadmap.md`; verify both read correctly
- [ ] 4.3 Run `make check`; verify it passes
