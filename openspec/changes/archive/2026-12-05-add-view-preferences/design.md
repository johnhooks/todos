## Context

After `add-display-properties`, every part of a view's state is a parameter its handler reads (`parseFilters` in `filters.go`, with `display.go`), and every link the header draws is built from those parameters with sorted keys. The header's controls are boosted links carrying `filterLink()`'s attributes, so a choice on the page is a `GET` with `HX-Request: true`; an action (pick, status, priority) posts and its 303 to `next` is followed by htmx with the same header. Back is a full page load, since the htmx history cache and htmx history restores are off. The pages take a `store.Service`, which the HTTP API's client also implements; `todos serve` builds them from the local `*Store`. The store keeps every write in history with revisions; nothing it keeps is about how the pages look.

## Goals / Non-Goals

**Goals:**
- One preference per view, saved by choices made on the page and restored from the view's plain address.
- A link with a query always shows exactly what it names and changes nothing.
- A preferences table general enough for the next preference, without growing `store.Service`.

**Non-Goals:**
- Preferences through the HTTP API, MCP or the command line.
- Saving the search or the page: both are passing, and a saved search would hide issues on the next visit.
- Restoring without script, or saving without it.

## Decisions

### A key and value table, outside history

`preferences (key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_at TEXT NOT NULL)`, written by an upsert and removed by an empty value. A view's key is `view:/backlog`, so later preferences (a start page, say) are other keys. Preferences are not issue data: no history entry, no revision, no `via`; the write log line names the key, never the value, since a value can hold a label or a search.

### Its own interface

`store.Preferences` has `Preference(ctx, key) (string, bool, error)` and `SetPreference(ctx, key, value) error`, implemented by `*Store` beside `Service`, not in it, so the HTTP client, the API and the command line do not change. `web.New` takes it as a second argument; `todos serve` passes the store for both, and the web tests pass their real store, or a fake where a test needs a preference write to fail.

### The header's controls mark their requests

An action's redirect is a `GET` with `HX-Request` too, so that header alone would let a pick on a followed link save the link's state. The header's links carry `hx-headers='{"Todos-View-Choice": "true"}'` beside `filterLink()`'s attributes, and only a request with it saves. The search form submits as a page load and saves nothing, which is right, since the search is not saved. The htmx attribute allow-list grows by `hx-headers` on the same links.

### Restore by redirect, only from a bare path

A page load with an empty `RawQuery` reads the view's preference, parses it as a request's query, and redirects 302 to the view with it, so the address bar names what is listed, Back has an entry, and every link the page draws carries the state. `/backlog?` and any query at all count as a link. A preference that no longer parses (a property later removed, a project id format changed) is removed and the defaults shown; the redirect target is the parsed state written back with the links' own encoder, so it always reads.

### What is saved

The parsed state without `q` and `page`, written by the encoder the links use, so an equal state is an equal string and the defaults are the empty string, which removes the key.

## Risks / Trade-offs

- [A `GET` that writes] → it writes only the reader's own preference, only for requests the page's controls mark, and is idempotent; cross-origin requests are already refused by the server.
- [Reset without script] → a plain `/backlog` restores the saved state rather than the defaults; without script nothing saves, so this only follows a choice made with script. Accepted.
- [A saved filter hides work] → the chips show every filter in effect, and Reset clears it and saves the defaults.

## Tests

The store tests the preferences table through `*Store` (written and read, removed by an empty value, too long, upgrade keeps the data), as other store records are tested. The web package tests saving and restoring through its routes over a real store, and does not test the store's rules again.

- `todo-store`: Written and read, Removed by an empty value, Too long, Upgrade keeps the data, beside the existing migration tests.
- `view-preferences`: What is saved, A filter saves (as a request with both headers), Reset saves the defaults, A link saves nothing, An action saves nothing, A refused request saves nothing, Back to the last state, Nothing saved, A saved state that no longer reads.
- Back keeps the address, and choosing in a browser, are checked by hand.
