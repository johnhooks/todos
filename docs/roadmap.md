# Roadmap

What we are building and in what order. OpenSpec tracks each change; this file is the
layer above it: the goal, the phases, and which change comes next. Update it when a
change is proposed, archived, or the plan moves.

## Goal

One place for the follow-ups that come out of reviews, investigations and
conversations, so they are not forgotten. Each item says what to do, links to where it
came from, and shows whether it is waiting on someone else.

It is a manager's personal layer over the tools the work lives in: closer to Things
than to Linear in how it is used, with deep integrations Things lacks. Linear is where
the people doing the work track it, and it has no private place for notes and
expectations on someone else's issue, nor for work that never reaches it. So Linear,
GitHub and Slack are linked and their state is kept current, never copied.

Done when:

- any Claude session, in any repo and on any device, can add an item in one call and
  read the list back;
- each morning the list shows what is owed, to whom, and what is waiting on someone else.

## Decisions

`docs/plans/mcp-server.md` records why the app moved to a hosted server, and why it came
back to Go after a port to Cloudflare.

- Go, one binary: `todos` is the command line, the HTTP server and the MCP server, over
  one SQLite file.
- Built in layers: data, then the service's interfaces over it, then the ways in (the
  command line, the HTTP API, MCP), then web. Each layer uses only the ones below it.
- A server holds the database, so every device and agent reaches the same list, and the
  command line works on a local file or against the server. Nothing but a health check
  is reachable without signing in, through an authorization server built into the
  binary and answering on `auth.johnhooks.dev`, with GitHub as the only way to sign in.
- The list holds issues, modelled loosely on Linear: sub-issues, projects, labels,
  links, comments, priority and snooze. A task with steps is a parent issue with
  sub-issues; statuses do not cascade.
- Every change is recorded as history in the database, in the same transaction, with
  where it came from and an optional reason. Diagnostics go to a log file beside the
  database.
- Link state (merged, closed, new replies) is refreshed by agents with the access they
  already have; whether the server also holds read-only GitHub and Linear tokens is
  decided with where it runs. Nothing is ever written to Slack, Linear or GitHub.
- Start simple. Look and feel are refined once the list is in daily use.

## Phases

Status: `next`, `planned`, `proposed`, `in progress`, `done`.

### 1. Data

| Change | Covers | Status |
|---|---|---|
| `add-todo-store` | The whole data model: issues and sub-issues, projects, labels, links (with URL parsing), comments, priority, snooze, who it waits on and is owed to | done |
| `add-delete` | Soft delete, restore and purge for issues (with their sub-issues), projects and comments; deleted records hidden from reads and counts | done |
| `add-history` | Every write recorded as a changeset of old and new values, entry point and optional reason; history read per issue, per project or since a time; purge erases it | done |
| `add-log` | Structured JSON log file beside the database: every operation with its outcome and duration, internal errors with their detail, no record content; `TODOS_LOG_LEVEL` | done |
| `fix-link-label-ids` | Link and label ids never reused, with a migration that keeps existing ids and data | done |

### 2. CLI

| Change | Covers | Status |
|---|---|---|
| `add-cli-issues` | cobra CLI: `todos add`, `list`, `show`, `edit`, `done`, `drop`, `reopen`, `wait`; comments and labels; `rm`, `restore`, `purge`; `todos project` commands; text or `--json` output | done |
| `add-list-query` | One view for every list, in a shape inspired by DataViews: fixed filter fields and operators, sorting, paging with totals; `list --sort`, `--page`, `--per-page` and `--view`; history read the same way | done |
| `add-issue-relations` | Blocks, related and duplicate-of between issues; derived blocked state and `list --blocked`; relations in `show`, list output and history; `todos relate` and `unrelate` | done |
| `fix-dependency-loops` | Reject blocking loops through preserved relations on deleted issues, so restore cannot introduce a new loop | done |
| `add-project-views` | Projects listed through a view: fixed fields, sorting, paging and search; deleted projects as a filter; `project list` takes the same view flags as `list` | done |
| `add-cli-links` | `todos link` and `unlink`; `todos add --link`; stricter link recognition and one rule for matching a URL or ref | done |
| `harden-views` | Views the store can't run are rejected as invalid, not internal errors: limits on filters, values and search, paging that can't overflow, exact JSON keys and typed values; large pages load in chunks | done |
| `fix-text-input` | Invalid UTF-8, control characters and invisible-only text rejected on input; text output escapes anything that could drive the terminal | done |
| `fix-names` | Unicode case folding for project and label names, search and person; numeric project names; lookup by name and by id agree | done |
| `polish-cli-errors` | `--json` errors wherever the flag appears; help without side effects; one JSON error for several ids; plain messages; `relate` help; `project show` lists snoozed issues | done |
| `fix-view-limit-defaults` | A list's default filters do not count toward the view limits, so a view returned as applied can always be passed back | done |

### 3. Worker (removed)

The store was ported to a Cloudflare Worker in TypeScript, then the app came back to
Go. The Worker was parked as a reference, fell behind the Go app, and was removed;
`git log -- worker` finds its last state.

| Change | Covers | Status |
|---|---|---|
| `add-worker-scaffold` | `worker/`: the `Workspace` Durable Object with the whole schema; issues, projects, labels, comments and history in hexagonal layers; a local HTTP API; Worker checks in `make check` | done |
| `port-list-query` | Views for issues, projects and history as `list-query` describes; strict JSON for views; a `TIME_ZONE` setting for days | done |
| `port-store-parity` | The rest of the Go store: links with a `HOME` setting for `~/` paths, relations and blocked issues, deleting, restoring and purging issues, comments and projects, moving issues between parents, project updates and lookups, the label list, and their RPC methods and HTTP routes | done |
| `remove-worker` | `worker/` and its spec deleted, and `make check` Go only; the phase and its changes stay here as history, the code in git history | done |

### 4. Server and MCP

The command line, the HTTP API and MCP are three ways into one service over the store,
so each behaves the same and none reaches the database another way.

| Change | Covers | Status |
|---|---|---|
| `add-service-interface` | The store's operations behind one Go interface; the command line calls it instead of the store | done |
| `add-http-api` | `todos serve`: the JSON HTTP API over the service, its contract taken from the Worker's (error shape, input checks, path ids, views in `?view=`, health) and now in the `http-api` spec; an HTTP client, so the command line works against a server | done |
| `add-mcp-server` | MCP at `/mcp` on `todos serve`, stateless, with the Go MCP SDK tried against Claude Code first: `list_todos` taking a view, `get_todo` with everything connected to the issue; results in the HTTP API's JSON | done |
| `add-mcp-write` | `add_todo`, `update_todo`, `add_link`, `remove_link`; `update_todo` requires the `updated_at` it read and the store refuses a stale update; the capture rule in the server's instructions | done |
| `add-default-page-size` | `per_page` defaults to 30 for every list, from every entry point, so a list over closed or deleted issues, or history, does not come back whole unless asked for; `-1` for every match, 0 refused | done |
| `fix-view-names` | Views in snake_case like the rest of the JSON: `per_page`, and `is_not`, `is_any`, `is_none`, `is_all`, `before_inc`, `after_inc`; DataViews was the inspiration, not a client | done |
| `add-error-codes` | Error codes that say what went wrong: a domain and a kind, such as `issue_stale`, `project_deleted` or `relation_cycle`, in place of `conflict`; one list in `internal/errs`, the HTTP status from the kind; `docs/errors.md` | done |
| `add-people` | People as records in the store: a name unique ignoring case, an email, GitHub login, Linear id and Slack id each unique, so one person is known across the three, and private notes; viewed, deleted, restored and purged as projects are; every write in history | done |
| `add-people-commands` | `todos person` commands over the store, the HTTP routes and the client, so they work against a server too | done |
| `add-private-people-notes` | Private notes on a person beside their notes, for the owner alone: kept from search and from any tool that serves an agent, so `notes` can be shared with agents | done |
| `add-people-mcp` | MCP tools to find, add and update people, so an agent seeds them from the roster in `ideas/` by email, keeps their ids current, and reads and adds to their notes, never their private notes; changing notes needs the version read | done |
| `squash-migrations` | The eight migrations become one `0001_initial.sql` building the same schema, written as designed; until real items are stored a schema change edits it in place, and local databases are recreated | done |
| `add-issue-people` | `issue_people(issue_id, person_id, role)`, roles `waiting_on` and `owed_to`, in place of the text columns: an issue can wait on and be owed to several people; the store, the HTTP API and MCP take ids, an agent finding them with `list_people`; the command line takes an id or a name and refuses a name that matches no one; each set edited whole; `person show` lists what waits on them and what is owed to them; a purge takes a person off their issues; `add_todo` given people to wait on adds the issue as waiting | done |
| `add-person-identities` | `person_identities(person_id, service, value, value_key)` in place of the email, GitHub, Linear and Slack columns: a person can have several of any and a new service needs no column; each service keeps its own rule, and each value names one person; the fields keep their names as lists, each edited whole; the people view keeps its filter names; `update_person` needs the read time to change ids; after `add-issue-people` | done |
| `add-mcp-stdio` | `todos mcp`: the same tools over standard input and output, for a client that launches its server; on the database `TODOS_DB` names or through `TODOS_SERVER`, beside `todos serve` rather than instead of it | done |
| `add-auth` | Sign-in built in: `internal/auth` as an OAuth authorization server on `auth.johnhooks.dev` (GitHub login, client registration, PKCE, consent, signed tokens, refresh); the HTTP API and MCP accept only its tokens, for the one allowed user; the command line signs in | planned |
| `deploy-server` | The first deploy, behind sign-in, where work allows: TLS, backups, keeping it running, its name | planned |
| `add-link-refresh` | Link state kept current: `stale_links` and `record_link_state` for agents; a Linear issue's state and assignee kept, and the assignee filterable, so the list shows whose work an item depends on; whether the server also refreshes GitHub and Linear is decided with where it runs | planned |

### 5. Web

| Change | Covers | Status |
|---|---|---|
| `add-today` | Things' Today, cut to the pick: `todos today` lists every issue picked for today, without paging, each showing the day it was picked so carry-over is plain; picking and snoozing clear each other, and closing clears the pick; `0002`, the first migration that keeps data | done |
| `add-web-today` | The first page on `todos serve`: Today, read only, each pick with its details, its links one click away and its notes closed until opened; plain HTML and one stylesheet built into the binary, no script; the pages answer their own misses in HTML, while paths under `/api/` and `/healthz` keep the JSON error shape | done |
| `fix-today-pick-day` | `todos today` shows a pick's day only once it has carried over, as the pages do; `todos list`, `todos show` and the JSON keep it on every pick | done |
| `add-web-theme` | A small design system after Ableton Live: grey panels on a darker frame, Live's amber kept for urgent priorities, dense rows; light and dark following the system, in CSS alone; colours as primitives and roles, with text held to 4.5:1 by a test; `docs/design-system.md` | done |
| `add-web-design-page` | The parts organised by atomic level; `/design`: the palette and every part, by level, in each of its variations, from made-up issues and the pages' own templates, so a change to how they look is checked in one place, in light and dark; experiments beside it for trying concepts; Live's colours from the first experiment on Today's rows: waiting, overdue and blocked marked, and every project given a clip colour when it is created | done |
| `adopt-templ` | The pages' templates as templ components: parts with typed parameters the build checks, children for a part that wraps markup, a part chosen by value in Go; levels by file name in one package; the templ tool pinned in `go.mod`, its generated code committed and checked by `make check`; the pages unchanged | done |
| `add-doing` | A `doing` status for work in hand: starting picks the issue for today and it stays picked until set to another status; time doing read from history, each stretch from a move into doing to the next move out, on `show` and an issue read alone; Today lists Doing, then Next, when anything is doing; `todos start`; `0005` rebuilds the issues table for the new status, keeping ids and the id sequence | done |
| `add-backlog-and-someday` | Read-only Backlog (open, unsnoozed, unpicked) and Someday pages, shared navigation, GET filters and paging; someday as an uncommitted status across store, CLI, API and MCP; direct blocks targets remain visible; migration `0006` preserves data | done |
| `add-application-shell` | Shared left menu and flexible issue-list area for Today, Backlog and Someday; labelled navigation above the list at narrow widths, stable spacing and keyboard skip navigation; read-only and server-rendered | done |
| `add-comments` | Comments as the record of what happened: editable, with the old text in history; a comment added with an update is attached to that change, and each reads back with its entry point; `todos comment edit`, `rm`, `restore`, `purge` and `--comment` on edits and status changes; `PATCH /api/comments/{id}`; MCP `add_comment`, `update_comment`, `comment` and `source` on `update_todo`, and `get_todo` with `history` for an issue's trail; comment writes advance the issue's revision; no migration | done |
| `add-mcp-labels` | MCP can read and change labels: `list_labels`, `add_label` and `remove_label`, `labels` on `add_todo` and `add_labels` and `remove_labels` on `update_todo`, stored in the same write and under the same `if_revision` as the fields, so a bad name changes nothing; label changes in the `history` trail; the HTTP API carries the lists | done |
| `add-issue-context-copy` | A copy-context icon on every row that puts the issue and all that is connected to it on the clipboard as markdown, to start a thread with an agent; `/issues/{id}/context` serves the text; the pages run one same-origin script that only upgrades the link, and an actions area ends each row | done |
| `add-pick-actions` | Pick and unpick as icon actions on rows: form posts that work without script, the pages' first writes, recorded with entry point `web`; Backlog rows pick, Today rows unpick unless doing, and the design page draws them disabled | done |
| `add-htmx` | htmx vendored and pinned, served from the server itself: the pick and unpick forms are boosted and swap only the list panel, which Today, Backlog and Someday return alone to a header request; a page past the last redirects to the last, so picking the last row of a page lands on the one before | done |
| `add-swap-resilience` | The boosted pick forms made safe: focus moves to the swapped panel and a status region announces it, a button is disabled while its request is in flight and released however it ends, a newer answer replaces an older one, and a request that gets no answer shows a flat modal notice with Retry and Close, one part made by the server and by script from one markup; a timeout in the htmx config | done |
| `add-priority-popover` | The priority badge on a Today, Backlog or Someday row opens a flat popover of the five priorities, the current one marked; a choice posts to a new route, recorded with entry point `web`, and swaps the list panel like a pick, since a row moves when lists sort by priority; the platform's popover, placed by CSS anchor positioning, needs no new script | done |
| `add-htmx-extension` | The app's behaviour around htmx in one extension, `todos`, switched on at the body and replacing `swap.js`: focus after a swap is `autofocus` and the announcement an out-of-band status update, both written by the server and only in a fragment; the failure notice moves in unchanged | done |
| `add-modal-swap` | A `modal` swap style in the `todos` extension and a flat `confirm` dialog the server draws: `hx-swap="modal"` puts it into an empty dock the pages carry and opens it as a modal, and a swapped panel clears the dock; a failed request that is not a form post says the server did not answer; the design page opens a made-up confirm | done |
| `add-status-menu` | A status glyph on every row (an empty, half-filled, paused or dashed circle) after the priority, and a popover menu to set open, doing, someday, done or dropped in place; done and dropped load the server-drawn confirm with an optional comment; doing gets a colour role; waiting is not offered until a person can be named | done |
| `add-views-sidebar` | Today, Backlog and Someday as views, each a definition with locked filters, default filters and an order; an Issues view of all live work, where a waiting issue that is not picked can be found; the menu lists the views under "Views", without counts | done |
| `add-filter-popover` | A view header above each list, its tools row holding search, chips and a Filter popover with a submenu per field: status, priority, project, label, person, due date and blocked, in readable URL parameters so a filtered view is a link; a view's default filters can be removed, so Issues reaches done and dropped | done |
| `add-display-popover` | A Display popover that orders any view by priority, due date, created, updated, title or, on Issues, closed, in either direction, carried in the URL; grouping and visible properties later | done |
| `add-display-properties` | The Display popover's Display properties chips, which row details each view shows, with created, updated, closed, source, snoozed until, sub-issue progress and comment count among them, and Show sub-issues and Show snoozed toggles; all carried in the URL | done |
| `add-view-preferences` | A view opens the way it was last left: the store keeps each view's state as chosen on the page, a plain address restores it, and a link with a query shows exactly what it names without changing it | done |
| `add-grouping` | Grouping in Backlog's and Someday's Display popover by priority, project, label, owed to or due date, a grouped view listing every match under its group headings and never paged; Issues stays the flat, paged list of everything and Today offers no grouping | done |
| `shape-today` | Today as a preconfigured view: only a Person filter and Ordering, no search, toggles or property chips; a Done and dropped fold under the picks of what closed today, picked or not, condensed to a line each and kept open across a swap | done |
| `add-issue-panel` | A properties panel under the header on the right of every view showing one issue whole (properties, links, notes, sub-issues, relations, comments) with its status, priority, pick and copy actions; always there unless hidden by one toggle for every view, holding the chosen issue (`issue` in the address) or the list's first; above the list on a phone only when chosen; rows default to ID, status, priority, due date, waiting on and project, the rest in the panel or as chips | done |
| `select-issue-in-page` | The selected issue out of the view's address: choosing a row selects it on the page, marked at once, and loads its panel alone; each view remembers its selection, and every request names it so list swaps keep it; an issue page at `/issues/{id}` is the address to share, linked from each title and the panel | done |
| `split-issue-page` | The issue page laid out as a view, a trail bar over a main column where the issue is read in full (title, notes, links, sub-issues, comments) beside the same properties panel a list has, which holds the actions; the list's panel keeps the properties and points at the page for notes and comments; rows read priority, id, status, preview, title, the title opening the issue's page and the preview showing it in the panel | done |
| `add-command-palette` | Find any issue fast: Cmd/Ctrl-K opens a palette, a dialog in the modal dock, whose input asks the server as you type (htmx, a short delay) and lists matching issues to open with Enter or a click, moving through them with the arrow keys; an id (`39` or `#39`) goes first, then matches by relevance. Behind it a full-text index of each issue (SQLite FTS5: title weighted above notes, comments, labels, link refs and titles, the project's name and the names of people it waits on or is owed to), kept current by the store in the same transaction as any write that changes that text and built for existing issues by a migration, the last word matched as a prefix so results come as you type; the HTTP API, MCP and the command line can search through it later. Commands (go to a view, pick) can join the list later | next |
| `slim-view-header` | A view's header in one row, as the issue page's is, so nothing shifts between a list and an issue: the search box gives way to the palette, and Filter, Display and the panel toggle move up into the bar beside the view's name; the filter chips and their Reset take a row of their own only while a filter is on | planned |
| `add-keyboard-navigation` | The lists by keyboard, the mouse still first: up and down move the selection through the rows and the panel follows, Enter opens the selected issue's page, Escape returns to the list, and a key opens the palette; the selection, the preview and the issue page already keep selecting and opening apart | planned |
| `add-web-list` | Pages served by `todos serve`, with htmx now carried by the pages, in Things' shape: Upcoming, Waiting by person, and a Logbook of what closed, by day; search through the view | planned |
| `add-web-actions` | Quick add with pasted URLs; done, wait, drop inline; notes with tickable checkboxes; confirmation and any dependent movement need their own design | planned |

The shell precedes browser actions. When finalizing the current changes, sync or
archive `add-backlog-and-someday` before `add-application-shell` so their web
contracts are applied in order.

## Later

- Output schemas for the MCP tools, generated from the HTTP API's JSON types, once a program calls the tools through an MCP SDK and needs typed results; Claude reads the text block, so none needs them yet.
- Feed the day's history into an end-of-day summary.
- Totals of time doing, to learn the owner's load: `add-doing` reads each issue's
  stretches from history, so time per day, in a Logbook, and picked against finished
  are reads over the same rows. Estimates are left out; the stretches measure what
  happened instead.
- Arranging Next by hand, as Things arranges a day, in place of the store's order.
- A switch on the page between light and dark, beside following the system; and Live's
  warm and cool tones and its high-contrast themes, perhaps through `prefers-contrast`.
- Setting a project's colour by hand, `--color` on `project add` and `project edit`
  and a field in the API; `add-web-design-page` assigns it and only shows it.
- Done's green, tried in the Live's colours experiment, once a page shows finished
  issues; a finished pick leaves Today.
- Keep long titles from pushing the list's details off-screen.
- A light notes editor on the page, as an option: the markdown itself in a textarea,
  with a preview the server renders and a few keys for lists, saved with the read
  time so an agent's write in between is not lost. Not a rich editor: converting
  markdown to a document and back rewrites the formatting agents wrote.

## Out of scope

Other users, sharing, sync, a mobile app, notifications, writing to Slack, Linear or
GitHub. With one database there is nothing to sync, and claude.ai on a phone reaches the
MCP server like any other client.

## Working rules

- Changes are scaffolded one at a time when their phase comes up, so later decisions
  can still reshape them.
- Specs and tests use made-up examples (`acme/repo#12`, `ABC-123`), never real names,
  tickets or PRs.
- Every schema change is a new migration that keeps the data. `0001_initial.sql` is
  the schema as designed up to the first real items, and `0002` (`add-today`)
  was the first to keep them.
