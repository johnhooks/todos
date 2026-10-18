## Context

See proposal.md for why. The store's 27 operations are methods on `*store.Store`, each taking a `context.Context` first. Where a write came from and why travel in that context (`store.WithVia`, `store.WithReason`), and errors are `errs.Error` values carrying a code, so callers read both without knowing which implementation they called.

The command line opens the store lazily in `app.open`, so help and `--version` never create a database, keeps it in `app.store`, closes it at the end of a run, and wires commands with method expressions on the concrete type, such as `(*store.Store).AddLabel`. Its tests open the real store themselves, through `TODOS_DB`, to set up data, and do not reach into the app.

## Goals / Non-Goals

**Goals:**
- One interface that the command line, and later the HTTP API, MCP and an HTTP client, share.
- No change to what any command does, prints or returns.

**Non-Goals:**
- The HTTP API, the HTTP client and the command line's remote mode: `add-http-api`.
- Moving the store's types out of package `store`, or changing any operation's signature.

## Decisions

### `Service` lives in package `store`

```go
// Service is what the list can do, whichever way it is reached.
type Service interface {
	AddIssue(ctx context.Context, in NewIssue) (Issue, error)
	GetIssue(ctx context.Context, id int64) (IssueDetail, error)
	// ...the other 25, as *Store declares them
}

var _ Service = (*Store)(nil)
```

The operations' types (`Issue`, `NewIssue`, `IssuePatch`, `Project`, `Changeset`, and `query.Page` and `query.View` from package `query`) already live in `store` and `query`, so the interface sits beside them and nothing moves. Callers read `store.Service`.

Alternatives:
- **A new package holding the interface.** It would import `store` for every type, and an HTTP client would import both; it adds a package and buys no separation, since one binary links everything.
- **An interface defined by each consumer.** Go's usual advice, but here the command line, the HTTP API, MCP and the HTTP client all need the same full surface, and one definition keeps them from drifting.

### What is in it, and what is not

All 27 operations, with their current signatures. Not in it:
- `Open`, `Path` and `Close`. Whoever builds an implementation owns its lifecycle. The command line keeps opening the database lazily and closing it at the end of a run; an adapter that is handed a `Service` never closes it.
- `WithVia`, `WithReason` and `CheckReason`. They are functions of the context and of a reason, not operations, and stay as they are. Because where a write came from and why travel in the context, an implementation elsewhere reads them from there; `add-http-api` exports the readers its client needs.

### The command line holds a `Service`

`app.store` becomes a `store.Service`, `app.open` returns one, and a separate close function, set when the database is opened, runs at the end of a run. Helpers that take the store take a `store.Service`, and command wiring uses method expressions on the interface, `store.Service.AddLabel`, which Go allows, so each command's line changes only in its receiver type.

### Errors stay `errs.Error`

The command line maps errors through `errs.Public` and `errs.FieldOf`. Nothing changes here, but it is the contract the HTTP client in `add-http-api` must meet: it returns the same `errs.Error` codes and fields, so the command line reports a server's refusal exactly as a local one.

## Risks / Trade-offs

- [The interface goes stale when an operation is added to `*Store` alone] → The compile-time check fails for a changed signature but not for a new method; a test lists `*Store`'s exported methods by reflection and fails if one is missing from `Service`.
- [27 methods is a wide interface] → It is the list's whole surface, and every implementation needs all of it; splitting it would only move the width into each consumer.
- [Lazy opening becomes two fields] → `open` sets both together, and the run closes only what was opened, as now.

## Migration Plan

None: no schema, API or spec change. Reverting is reverting the commit.
