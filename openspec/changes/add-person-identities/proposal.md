## Why

A person holds one email, one GitHub login, one Linear id and one Slack id, each in a column of its own. Real people have more than one: a work and a personal address, a second GitHub account, an id in each Slack or Linear workspace. When an agent meets the second one, it has nowhere to put it. Identities kept as rows remove that limit, and a new service needs rules but no column.

## What Changes

- **BREAKING**: a person's emails, GitHub logins, Linear ids and Slack ids become lists, kept in a new `person_identities` table keyed by service and value. The six identity columns on `people` go. The schema is edited in place in `0001_initial.sql`, so local databases are recreated.
- Each service's list is edited as a whole: a write gives the full list, and an empty list clears it. The fields keep their names everywhere (`email`, `github`, `linear_id`, `slack_id`) and take and return lists of strings.
- **Rules:** each service keeps its rules for a value, and each value still names one person, deleted people included. A value given twice in one list counts once, and a new spelling of a value the person holds replaces the old one. Values are returned in order, ignoring case.
- **People view:** it keeps its filter names. `email` `is` a value finds the person who holds that value among theirs, and null finds people with none for that service. Search matches any of a person's emails.
- Command line: `--email`, `--github`, `--linear-id` and `--slack-id` are repeatable on `person add` and `person edit`. On `edit`, one empty value clears a service. Lists print joined with commas.
- **HTTP API and MCP:** the four fields take and return arrays.
  - `update_person` now needs `if_updated_at` whenever it sets identities, as it already does for notes, since a whole list can drop a value another session added.
  - The instructions say to pass the whole list when adding an id.
- This change builds on `add-issue-people`, and its deltas carry that change's edits to the requirements both touch. It is applied and archived after `add-issue-people`, with those requirements rebuilt from the main specs first.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `people`: identities as lists per service; creating, updating and reading people with them; the view's filters and search over lists.
- `history`: identities recorded as lists.
- `cli`: repeatable identity flags, and lists in text and JSON.
- `http-api`: identity fields as arrays in bodies and responses.
- `mcp`: identity arguments as arrays, `if_updated_at` required when setting identities, and the instructions for adding an id.

## Impact

- `internal/store`:
  - `migrations/0001_initial.sql`: the `person_identities` table, and the identity columns leave `people`.
  - `people.go`: the identity rules, writes and reads; purging a person.
  - The people view.
- `internal/cli/people.go`: the flags and output.
- `internal/httpapi`: the person bodies, JSON and client.
- `internal/mcpserver/people.go`: the schemas, arguments and the `if_updated_at` rule; the instructions.
- `README.md` and `docs/roadmap.md`.
- Local databases must be recreated. No new dependency.
