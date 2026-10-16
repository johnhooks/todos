## Context

`add-list-query` gave issues and history a view: a `query.Definition` lists the fields, operators, sorts and defaults, and `query.Compile` turns a view into SQL. Projects were left on `ListProjects(statuses...)` and `ListDeletedProjects`, two slices with no paging. The CLI calls both from `project list` and from the project-name lookup in `parse.go`.

## Goals / Non-Goals

**Goals:**
- Projects listed by the same view code as issues, so a filter, sort or page means the same thing on every list.

- `project list` taking views the way `list` does, with the same flags for the same things.

**Non-Goals:**
- A shared generic list function for issues and projects in the store.

## Decisions

**A `projectView` definition beside `issueView` in `views.go`.** It is built per read like `issueView`, since date filters on times need the store's location. `target_on` is a `Date` field with the issue date operators and `Nullable`, so `is` null finds undated projects. The time fields reuse `dateOps`. `status` is an enum over `ProjectStatuses()` with `idOps`.

**Default sort `target_on` with `name` as its tie-break.** The spec orders projects by target date, undated last, then by name. `SortKey` already has `Empty` for undated-last and `Then` for fixed orderings before the id, which is how `priority` falls back to due date. `Then` is ascending in both directions, so a `desc` sort on `target_on` still breaks ties by name A to Z; that matches how `priority` behaves.

**`deleted` `is` true drops every default.** The issue view does the same, for the same reason: deleted records are listed to be restored or purged, so the status default would hide some of them.

**Deleted projects use the default sort.** `ListDeletedProjects` returned the most recently deleted first. A definition has one default sort, and adding a `deleted_at` sort only for this would be a field the CLI cannot ask for. Deleted projects are few, and issues listed with `--deleted` already use the default sort. The test asserting newest-first changes to assert the default order.

**`ListProjects(ctx, v query.View) (query.Page[Project], error)`, mirroring `listIssues`.** One statement takes `COUNT(*) OVER ()` before `LIMIT`, so the total and the page agree, with the same fallback count for a page past the end. Issues add labels and blockers after the read and history pages by changeset, so a generic helper would need hooks for each; two copies of the short skeleton read more plainly. `ListDeletedProjects` is removed, and the `list_deleted_projects` log op with it.

**`project list` follows `list`.** `--status` becomes `status` `isAny`, `--all` becomes `status` `isAny` every status, `--deleted` becomes `deleted` `is` true, `--text` the search; each filter records the flag behind it so `flagError` can name it. The sort, page and `--view` flags, the rule that `--view` stands alone, and `parseView` are shared with `list`: the flag names go in a list like `filterFlags`, and the sort and page flags are registered by one helper used by both commands, so their help and parsing cannot drift. `--sort` with only `--desc` sorts by the default field, `target_on`.

**One page printer for both lists.** `printPage` becomes generic over the item, taking the row printer and the noun for the footer (`issues`, `projects`), and prints the JSON page object for both. `project list --json` changes from an array to that object; it is a personal tool with no scripts reading the array, and one shape for every list is what the MCP server will return too.

**The project-name lookup** asks for every status, or for deleted projects only, through a view.

## Risks / Trade-offs

- [Deleted projects change order in `project list --deleted`] → They are few, and the order now matches the live list's; the change is named in the proposal.
- [`project list --json` changes shape] → Named as breaking in the proposal; nothing in the repo reads it, and it now matches `list --json`.
