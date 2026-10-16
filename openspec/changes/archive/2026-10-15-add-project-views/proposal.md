## Why

Issues and history are read through a view, but projects still have their own listing: a list of statuses, and a separate call for deleted projects. The MCP server will take a view for every list, so projects need the same shape before `add-mcp-server`, or that server would carry a second way to filter.

## What Changes

- Projects are listed through a view (see `list-query`), with fixed fields: `status`, `target_on`, `created_at`, `updated_at`, `closed_at` and `deleted`.
- The defaults stay as they are: `active` and `paused` projects that are not deleted. Asking for deleted projects drops the status default, so every deleted project is listed.
- Sorting by `target_on` (the default, undated last, then by name), `name`, `created_at`, `updated_at`, `closed_at` or `id`, with paging and totals as for issues.
- `search` matches a project's name or description.
- The separate deleted-projects listing goes; deleted projects are a filter. They are now listed in the default order, by target date, rather than most recently deleted first.
- `todos project list` gains the flags `todos list` has for views: `--text`, `--sort`, `--desc`, `--page`, `--per-page` and `--view`. Its existing `--status`, `--all` and `--deleted` become filters in the view.
- **BREAKING** `todos project list --json` prints a page object (`items`, `total`, `page`, `per_page`, `total_pages`, `view`) instead of an array, as `todos list --json` already does. The JSON output requirement, which still described lists as arrays, is corrected for both.

Not in this change: filtering projects by their issue counts.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `projects`: projects are read through a view with fixed fields, sorts and defaults; deleted projects are a filter rather than a separate listing.
- `cli`: `project list` takes the view flags and prints a page; lists in JSON are page objects.

## Impact

- `internal/store`: a project view definition beside `issueView`; `ListProjects` takes a view and returns a page; `ListDeletedProjects` goes.
- `internal/cli`: `project list` flags and page output; project-name lookup builds views.- `docs/roadmap.md`: the phase 2 row marked done.
- No migration, no new dependencies.
