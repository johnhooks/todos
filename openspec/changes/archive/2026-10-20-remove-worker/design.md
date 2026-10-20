## Context

See proposal.md for why. `worker/` is its own TypeScript project: tracked sources and config, plus untracked `node_modules/` and an empty `.wrangler/`, which held local Durable Object state and has nothing in it. Outside it, the Worker is named by the `check`, `worker-install` and `worker-dev` targets in the `Makefile`, `ignore ./worker` in `go.mod`, `exclude_dir` in `.air.toml`, the README, the roadmap, `docs/plans/mcp-server.md`, the `worker` spec and the archived changes that built it. No other spec names it.

## Goals / Non-Goals

**Goals:**
- Nothing left in the tree that sends a search to the Worker, apart from its history.

**Non-Goals:**
- Rewriting the record of why the Worker was built and why the app came back to Go.
- Removing or editing the archived Worker changes.

## Decisions

### Git history, not a tag

The parent of the commit that removes `worker/` holds it whole, and `git log -- worker` finds that commit from any clone. A tag would hold the same commit but lives only where it was made unless pushed. The roadmap and the plan say where to look.

### The record stays, its present tense changes

`docs/plans/mcp-server.md` keeps why Cloudflare, and why back to Go; only "The Worker is parked" and "Built, and parked" become "removed", with where to find it. The roadmap keeps its Worker phase and rows, retitled from parked to removed, so the changes that built it still read in order, and gains this change as a row. The archived changes stay as they are, as every archived change does.

### The spec goes with its last requirement

Every `worker` requirement is removed with a reason and where its behaviour now lives, so archiving the change retires the capability and deletes `openspec/specs/worker/`.

## Risks / Trade-offs

- [The Worker is wanted back, as a fallback host] → Its last state is one `git checkout` away, and it was already behind the Go app on MCP, views and error codes, so a revival would port the Go app's specs either way.

## Tests

No behaviour of the Go app changes and no test is added. `make check` passing with no Node or pnpm step, and `go build ./...` with no `ignore` line, show nothing depended on the Worker.
