## Context

See proposal.md for why. What exists today:

- `internal/store/labels.go` has `AddLabel`, `RemoveLabel` and `ListLabels`. Each label write is its own `write` transaction: it checks the name with the one-line rule, finds the live issue, inserts or finds the label by its folded name, changes `issue_labels`, calls `touchIssue` (which advances the revision) and records `label_added` or `label_removed`. `NewIssue` and `IssuePatch` carry no labels.
- `NewIssue.Links` and `IssuePatch.Comment` already ride in the issue's own write: `AddIssue` adds each link in its transaction, and `UpdateIssue` records `comment_added` in the changeset that `saveIssue` started. Writes hold the SQLite write lock from BEGIN, so `record` attaches each change to the newest changeset, the current write's.
- `GetIssue` and `ListIssues` already load labels, and the HTTP issue JSON already carries them. Nothing on the read side changes.
- `todos mcp` runs over a local database, or over the HTTP API through `TODOS_SERVER`, where the service is the HTTP client. The `Service` contract test holds the store and the client to the same answers, so any new field of `NewIssue` or `IssuePatch` must travel over HTTP.
- The MCP trail (`internal/mcpserver/history.go`) maps changesets to entries by a fixed list of kinds, and a changeset holding only label changes maps to none.
- `add-link` and `remove-link` take no `if_revision`; `add_comment` is the same. Only writes that replace what another write set are guarded.
- The MCP server is a stdio process each Claude session starts from the repo's `todos` binary. Rebuilding the file does not change a process already running, so a session sees new tools only after it reconnects or a new one starts.
- This change's `mcp` deltas for Tools, Updating an issue and Issue trail are written over `add-comments`, which must be archived first.

## Goals / Non-Goals

**Goals:**
- Setting labels with an issue write is one transaction: fields, labels and a comment land together or not at all, under the revision check `update_todo` already has.
- One implementation of "put a label on an issue" and "take one off", used by the single-label methods and the issue writes.
- A session can discover the existing labels before it invents a new one.

**Non-Goals:**
- A replace-all `labels` argument, a limit on the number or length of labels, label deletion or renaming, command line flags, web pages.
- Changing what a label name may hold.

## Decisions

### Labels ride in the issue write

`NewIssue` gains `Labels []string`; `IssuePatch` gains `AddLabels` and `RemoveLabels []string`. `AddIssue` and `UpdateIssue` apply them inside their transaction, after the issue row is saved, so the `issue_updated` change comes first and the label changes follow in the same changeset, as the comment's does. The revision advances once per write: `saveIssue` already advances it, so label helpers never call `touchIssue`; the caller does that only when it saved no issue row and no comment (a labels-only patch).

Alternatives: loop `AddLabel` and `RemoveLabel` from the MCP layer. Rejected: each is its own write, so a bad third name leaves two applied, history gets one changeset per label, and there is no place for `if_revision`. A separate batch method such as `SetLabels(id, add, remove, ifRevision)` is atomic but is a second write path beside `update_todo`; changing a status and a label would take two calls and two revisions, and `add_todo` would still need the fields on `NewIssue`.

### One implementation, in-transaction helpers

`labels.go` splits out two helpers over a `*sql.Tx`: one finds or creates the label by its folded name and attaches it, and one detaches it; each reports the stored spelling and whether anything changed, and records the change. `AddLabel` and `RemoveLabel` become their transaction wrapper, name check, `liveIssue`, helper, `touchIssue`, so their behaviour, ops and history are as they are now; the issue writes call the same helpers. A helper takes the field name to put in an error, `name` for the single-label methods and `labels`, `add_labels` or `remove_labels` for the lists.

### Validate first, then apply

Before any row changes, the write checks every name with the one-line rule, folds the lists, and refuses a name in both. The revision check stays first of all, as it is for comments. Only then are labels created and attached. A failure after that point, such as a missing label to remove, rolls the transaction back, so the label that an earlier name in the same call created is not left behind. The remove check needs a read, so it runs in the transaction, after validation, before the first insert.

Errors: a malformed name is `errs.Field(<list field>, ...)` with the quoted name in the message, built for the batch path since the store's own text rule says only "Label must be one line". A label to remove that does not exist is the existing `label_not_found`, with the list's field. The overlap is `invalid` naming `remove_labels`. No new code is needed, so `internal/errs/codes.go` and `docs/errors.md` are untouched.

### Remove of an absent label

Removing a label the store has but the issue lacks is a no-op, as `RemoveLabel` is today; removing one that does not exist is an error. A session that mistypes a label to remove learns it, and a retry of a call that already took effect, such as one cut off before its answer arrived, still succeeds. Adding a label the issue has is a no-op for the same reason.

### Nothing to store means nothing stored

A patch whose label changes are all no-ops and whose fields and comment change nothing stores nothing, leaves the revision as it was, and writes no changeset: the existing `row == old` check gains "and no label changed". A patch that changes only labels advances the revision once through `touchIssue`.

### Single-label MCP tools mirror the link tools

`add_label` and `remove_label` take `id` and `label` and answer with the issue, as `add_link` and `remove_link` do. They have no `if_revision`: adding replaces nothing, and a removal takes off exactly the label it names. A session that needs a guard uses `update_todo`. They call the existing `AddLabel` and `RemoveLabel`, so the `Service` interface in `internal/mcpserver` gains `store.Labels`. The argument is `label` for both, matching `remove_link`'s `link` rather than a bare `name`.

`list_labels` calls `ListLabels` and encodes with the HTTP API's label items. Structured content has to be an object, so the result is `{"labels":[...]}`; the items equal `GET /api/labels`.

### The trail gains a `labels` kind

A write that only touched labels would otherwise vanish from `get_todo`'s history. The trail adds `label_added` and `label_removed` to the changes it reads and one entry kind, `labels`, last in the order of kinds, so a write that also created or changed the issue keeps its `created` or `changed` entry. Every entry carries `labels` `{added, removed}` when its changeset has label changes, built from the `label` field of each `label_added` and `label_removed` change. Names come from the changes, not from the issue, so a label later removed from the issue still reads in its old entries.

### HTTP carries the lists as plain body keys

`POST /api/issues` takes `labels`; `PATCH /api/issues/{id}` takes `add_labels` and `remove_labels`. The strict body rules (known keys only, no repeats, types checked, null refused for lists the way `comment` is) apply. The client sends them, which `TestServicesAgree` checks by running the same call on the store and the client. The label routes (`PUT` and `DELETE /api/issues/{id}/labels/{name}`) are unchanged.

### Documentation

README's MCP section lists the new tools and arguments and states the rules once: created on first use (a typo makes a new label), case folded in any script, accents not stripped, with the first spelling kept, one line with no control characters, no length limit, no replace-all. The three tool descriptions say the same in a few sentences, since a session reads nothing else. The MCP instructions are left alone: a session gets the rule where it is about to use it.

## Risks / Trade-offs

- [A typo creates a label nobody meant] → The descriptions tell a session to call `list_labels` first. There is no guard, because creating on first use is the rule everywhere else; removing a stray label is not offered here.
- [One call can add many labels, with no cap] → Same as other lists on a write; the single-user list makes abuse a non-issue, and a cap can come with a reason.
- [`add_label` has no guard, so two sessions can race] → Both succeed and the label is set once; the revision advances per effective write, so a session holding an older read is refused at its next guarded update, which is what the reread is for.
- [A write that only changes labels now needs the `row == old` path to touch the issue] → Covered by the labels-only scenarios in the store and the MCP tests.
- [Sessions started before the rebuild have no label tools] → The README and proposal say to rebuild and reconnect; nothing server-side can push a new tool list into a running process.
- [Archiving order] → Archive `add-comments` first, or the Tools, Updating an issue and Issue trail deltas will not find their requirements.

## Migration Plan

No schema change; `label_added` and `label_removed` already exist. Deploy: `make build`, restart `todos serve` if one runs, then `/mcp` reconnect or start a new session. Rolling back to the old binary is safe: it reads the same tables and ignores nothing it needs. Nothing touches the live database as part of this change; any bulk relabelling of existing issues is a separate step the owner asks for.

## Tests

Each behaviour is tested in the layer that owns it, per docs/testing.md; none repeats a store rule.

- **Store** owns the rules: labels with fields in one changeset and one revision step (update), labels on add, creation on first use with the first spelling kept, no-ops storing nothing, a bad name or an absent label to remove rolling back everything including labels the call would have created, the same name in both lists, a stale revision creating nothing, a labels-only patch advancing the revision once. The existing single-label tests stay as they are and now exercise the shared helpers.
- **HTTP API** owns the wire: `labels`, `add_labels` and `remove_labels` accepted on the issue routes and refused elsewhere, null and non-array values and the error's field. `TestServicesAgree` gains an add and an update with labels, so the store and the client answer alike. It does not retest store rules.
- **MCP** owns its tools: the tool list and annotations (fourteen tools), `list_labels` equal to the API's items, `add_label` and `remove_label` results and errors naming `label`, `labels` on `add_todo`, `add_labels` and `remove_labels` on `update_todo` including a stale read, the atomic failure through the tool, labels in the trail, and a `labels` filter finding an issue after `add_label`.
- **Command line** has no change and no test.
