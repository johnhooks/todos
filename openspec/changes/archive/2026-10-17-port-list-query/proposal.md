## Why

The Worker lists issues and projects with a stand-in: a status list, a project id and paging. Every list in the Go app takes a view in the WordPress DataViews shape (`list-query`), and the MCP server on the roadmap, `list_todos` taking a view, needs the same thing in the Worker. The view is the largest single piece of the store, so it is ported on its own, before MCP.

## What Changes

- A view package in the Worker: a view is parsed from JSON or from an already-parsed object, checked against the list's fixed fields, limits and defaults, and compiled to SQL with every value bound. It follows `list-query` as written: the view shape, operators, fixed fields, default filters, sorting, paging, the page result with the view as applied, and the view limits.
- JSON text that the Worker reads itself, such as a view passed over HTTP, is parsed strictly: a repeated key, or a key in another case, is rejected and named, which `JSON.parse` cannot do.
- Issues, projects and history are listed through a view, with the fields, sorts and defaults the Go store gives them in `todo-store`, `projects` and `history`. **BREAKING** for the Worker's own API only: the stand-in inputs (`status`, `project_id`, `page`, `per_page`) are replaced by `view`, and the history route returns a page.
- A `TIME_ZONE` setting, an IANA zone name, decides the days that date filters and snoozes use, as the specs' "local day" intends. Unset, it is UTC; an unknown name fails every request with an internal error until it is fixed.
- Matching ignoring case covers ASCII letters only, as decided for the Worker; the Go store's folding of every script is not ported.
- The issue list's `link` and `blocked` fields wait for the changes that port links and relations, since nothing in the Worker writes either yet.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `worker`: lists take a view by the `list-query` rules; the time zone setting; the issue fields not yet available; case ignored for ASCII letters extended from names to search, filters and sorts; the listing stand-in removed. `worker` is added by `add-worker-scaffold`, which is archived first.

`list-query`, `todo-store`, `projects` and `history` do not change: they are the contract the port meets.

## Impact

- `worker/src/query/`: new package for the view, its checks and its SQL compiler, and the strict JSON reader.
- `worker/src/issue/`, `project/`, `history/`: list definitions per feature; readers and list queries take a view; the stand-in list inputs are removed.
- `worker/src/workspace/` and `worker/src/http/`: RPC methods and routes take a view and return the page with the view applied.
- `worker/wrangler.jsonc`: a `TIME_ZONE` variable; generated types updated.
- No schema change and no new runtime dependencies.
