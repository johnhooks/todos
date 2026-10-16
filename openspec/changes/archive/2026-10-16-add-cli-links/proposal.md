## Why

A link to the pull request, ticket or thread an issue came from is most of what makes an issue useful later. The store has added and removed links since `add-todo-store`, but the CLI cannot, so linking a Slack thread to the first real issue took a one-off script. The parser behind it also still accepts some URLs whose refs are malformed or change when parsed again, and the CLI would expose those directly.

## What Changes

- `todos link <id> <url>...` adds each URL or path as a link on the issue and prints the issue's links. Each link is its own write, as with `label`, so one bad URL does not stop the rest.
- `todos unlink <id> <url-or-ref>...` removes each named link from the issue and prints the links left. A link is named by its URL, its path or its ref.
- `todos add --link <url>`, repeatable, adds the issue with its links in one write. A bad link adds nothing.
- A URL, path or typed ref is matched to a link the same way everywhere: by `list --link` and by `unlink`. A typed GitHub ref matches whatever the case of owner and repo, and a typed Linear key whatever its case.
- Stricter recognition:
  - A link is one line.
  - A GitHub link needs an owner, a repo and a number above zero, and leading zeros are dropped, so `pull/012` and `pull/12` are the same pull request.
  - A Slack link needs a channel. A `thread_ts` that is not seconds and microseconds is ignored.
  - A ref never begins or ends with a space.
  - A URL that misses these rules is kept as a plain `url` link, and anything else is rejected.
- A rejected link names the input in its message, so a command given several links says which one failed.
- The cli spec's list of commands gains `relate` and `unrelate`, which `add-issue-relations` left out, along with `link` and `unlink`.

Not in this change: refreshing link state (`add-link-refresh`), taking URLs out of an issue's title, and links on projects.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `issue-links`: stricter recognition rules, one rule for matching a URL or typed ref to a link, removing a link by URL or ref, links given when an issue is added, and the `link` and `unlink` commands.
- `cli`: the command list, `add --link`, and the JSON shape of `link` and `unlink`.

## Impact

- `internal/links`: stricter `Parse`, and a function that turns a URL, path or typed ref into the ref to match.
- `internal/store`: `NewIssue` carries links that `AddIssue` writes in the same transaction. A new method removes an issue's link by URL or ref. The issue view's `link` filter uses the shared matching.
- `internal/cli`: the `link` and `unlink` commands, and `add --link`.
- `docs/roadmap.md`: the phase 2 row marked done.
- No migration and no new dependencies. Links already stored keep their refs.
