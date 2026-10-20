## 1. Remove the Worker

- [x] 1.1 Delete `worker/`, its tracked files and the untracked `node_modules/` and `.wrangler/` with them; verify `git ls-files worker` prints nothing and the directory is gone
- [x] 1.2 In the `Makefile`, drop the Worker steps and sentence from `check`, the `worker-install` and `worker-dev` targets, and their `.PHONY` entries; verify `make check` runs no `pnpm` step
- [x] 1.3 Drop `ignore ./worker` and its comment from `go.mod`, and `worker` from `exclude_dir` in `.air.toml`; verify `go build ./...` and `go vet ./...` pass and `go mod tidy` leaves `go.mod` and `go.sum` unchanged

## 2. Docs

- [x] 2.1 In the README, drop the Worker targets, say `make check` runs the Go checks, and remove the Worker's section and its routes; verify the README names no Worker and its Go HTTP API section is unchanged
- [x] 2.2 In `docs/plans/mcp-server.md`, say the Worker was removed and that `git log -- worker` finds it, where it says parked; verify why it was built and why the app came back to Go are unchanged
- [x] 2.3 In `docs/roadmap.md`, retitle the Worker phase as removed, say where it is in git history, and mark `remove-worker` done; verify the phase still lists the changes that built it

## 3. Wrap up

- [x] 3.1 Run `make check`, and `git grep -i worker` outside `openspec/changes/archive/`, `openspec/specs/worker/` and this change; verify the check passes and the search finds only the history in the roadmap and the plan
