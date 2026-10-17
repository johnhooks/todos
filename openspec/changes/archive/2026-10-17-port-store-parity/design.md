## Context

See proposal.md for why. The Go store does all of this in `internal/links` and `internal/store` (`links.go`, `relations.go`, `delete.go`, `projects.go`, `labels.go`), about 1,400 lines with their tests named in tasks.md. The Worker already has the layers, the container, the view compiler, the transaction, the logger and every table and column these need. What it lacks is the code.

Constraints carried over from the earlier Worker changes:
- Durable Object SQLite allows 100 bound parameters, 50-byte `LIKE` patterns and expressions 100 deep. Go builds `IN (?, ?, ...)` over a whole sub-tree or a page of ids; the Worker binds id lists as one JSON array read with `json_each`, as the view compiler does.
- No savepoints: a use case checks everything it can before it writes, and a failure rolls the whole transaction back.
- Writes go through domain models and repositories; reads go straight from SQL to views.

## Goals / Non-Goals

**Goals:**
- Every write and read of `todo-store`, `issue-links`, `issue-relations`, `projects`, `labels` and `history` in the Worker, apart from the differences the `worker` spec names.
- The Go tests for these, ported, against real Durable Object storage.

**Non-Goals:**
- Link refresh: filling a link's title, state and detail is `add-link-refresh`.
- MCP, authentication, a web page.
- Folding letters outside ASCII.

## Decisions

### Two new packages, the rest in their features
- `link/`: the parser and ref rule in `domain/` (pure functions), `AddLink` and `RemoveLink` in `application/`, `SqliteLinkRepository` in `infrastructure/`.
- `relation/`: the relation kinds and their sides in `domain/`, the blocking and duplicate rules as a domain service over a `RelationRepository` port, `AddRelation` and `RemoveRelation`.
- Deleting, restoring and purging live with what they act on: `DeleteIssue`, `RestoreIssue` and `PurgeIssue` in `issue/`, the comment ones in `comment/`, the project ones in `project/`, each a use case of its own.
- `project/` gains `UpdateProject`, and its reader gets by id and finds by name. `label/` gains a reader for the label list. `UpdateIssue` takes `parentId`.

Alternative: one `deletion/` package for every delete. It would reach into three features' tables, which their repositories already own.

### The link parser, ported as functions
`parseLink(input, home)` and `linkRef(input, home)` are pure functions in `link/domain`, ported line for line from `internal/links`, with Go's `TestParse` and `TestRef` cases and the `FuzzParse` seeds as their tests. Two parts cannot be copied:
- **URLs:** the scheme, authority, path and query are cut from the text as Go's `net/url` cuts them, with its checks on user info, host and port, and the path percent-decoded. JavaScript's `URL` is not used: it reads `https:///x` as host `x` and resolves `..` segments, where Go finds no host. A plain `url` link's ref is the input text up to its fragment with the scheme lowercased, not `URL.href`, since `href` also lowercases the host, adds a trailing slash and re-encodes characters where Go's `url.String()` keeps them. `file://` paths are percent-decoded and cleaned with a small POSIX `clean`, as `filepath.Clean` does.
- **Home:** a `~/` path is joined to the `HOME` setting and cleaned. With no setting it is refused, with a message saying to give an absolute path.

`HOME` is a `vars` entry like `TIME_ZONE`, bound in the container as a `HomeDir` value (the name, or null), so the parser stays pure and tests pass any home.

### Relations: rules in a domain service
`RelationRules` holds the checks of `issue-relations` that need more than the two issues: one relation per pair, duplicates that do not chain, and the blocking loop. It asks a `RelationRepository` port: `between(a, b)`, `duplicateOf(id)`, `hasDuplicates(id)`, and `reaches(from, to)`, a recursive CTE over preserved `blocks` relations whatever the issues' status or deletion, as Go's loop check is. `AddRelation` loads both issues, applies the rules, inserts the stored form, marks both updated, drops a new duplicate that is open or waiting, and records `relation_added` on each side, all in one transaction. Stored forms follow Go: `blocked_by` is stored as `blocks` from the other issue, `duplicate_of` as `duplicate`, and `related` lower id first.

### Deletes, restores and purges
- `DeleteIssue` marks the issue and every live sub-issue below it with the same time and `deleted_with`, found by a recursive CTE, and records `issue_deleted` for each. `RestoreIssue` refuses an issue under a deleted parent and clears the mark on the issue and the sub-issues deleted with it, recording `issue_restored` for each.
- `PurgeIssue` removes the issue's sub-tree with its comments, links, label assignments and relations at either end, erases every change naming a removed issue, including as a relation's other end, and prunes changesets left empty. It records no changeset of its own, as in Go.
- Comments and projects follow `todo-store` and `projects` the same way: a comment's writes refuse a deleted issue and touch the issue; purging a project clears it from its issues, which keep everything else, and erases only the project's own changes.
- Erasing history is a `History` port method, `erase(target)` with `pruneEmpty()`, so purges in three features share one implementation of the history spec's rules.

Each sub-tree is bound as one JSON array, so a purge of any size stays within 100 parameters.

### Reads
- The issue detail gains `links` and `relations` (other side's id, title and status, leaving out deleted issues); list items gain `blocked_by` from a subquery like `labels`, `json_group_array` over live open or waiting blockers. No batching is needed, unlike Go's chunks of 500 ids: a subquery per row binds nothing.
- The issue list's `link` field compares `links.ref` with the input passed through `linkRef`; `blocked` is an `EXISTS` over live open or waiting blockers. Both join the issue list spec, and the test that each list's spec and SQL agree covers them.
- `ProjectReader` gains `byName(name)`, matching `projects.name` with its `NOCASE` collation, deleted or not. `LabelReader.list()` counts open and waiting live issues per label, ordered by name.

### The HTTP API
Routes follow the `worker` spec. Two choices it leaves open:
- Removing a link takes its URL, path or ref in a JSON body, `{"link": ...}`, on `DELETE /api/issues/:id/links`. A ref holds `/` and `#`, which do not survive as a path segment.
- Every route keeps the allowlist of body keys from `771872a`, so an unsupported field is refused before anything changes.

## Risks / Trade-offs

- [The port cuts URLs apart differently from Go's `net/url` in some case] → The parser's tests are Go's `TestParse`, `TestRef` and `FuzzParse` seeds; a case that differs fails there and is decided case by case.
- [A plain URL's ref taken from the input text keeps characters Go would re-encode] → Refs only have to match within the Worker; the same URL typed back gives the same ref.
- [A `HOME` set for one machine is wrong for another] → It names the owner's home on the machine their paths come from; with several, absolute paths still work everywhere.
- [Purge is permanent] → It runs only on a record already deleted, as the specs require, and the HTTP route is a `POST` to `/purge`, never a `DELETE`.
- [The change is large] → Tasks are grouped so each group ends green: links, relations, deletes, projects and labels, then the Workspace and HTTP.

## Migration Plan

No schema change and no stored data affected. The Worker's API grows; the one change to an existing route is `PATCH /api/issues/:id` accepting `parent_id`.

## Open Questions

None.
