## 0. Before starting

- [x] 0.1 Archive `add-comments`, which this change's `mcp` deltas for Tools, Updating an issue and Issue trail are written over. Verify `openspec list` no longer shows it and `openspec validate add-mcp-labels --strict` reports no archive warning.

## 1. Store

- [x] 1.1 Split `labels.go` into in-transaction attach and detach helpers that take the field name for errors, record `label_added` and `label_removed`, and report the stored spelling and whether anything changed; make `AddLabel` and `RemoveLabel` wrap them with the name check, `liveIssue` and `touchIssue`. Verify the existing label tests in `labels_test.go` and the history tests pass unchanged.
- [x] 1.2 Add `Labels` to `NewIssue` and `AddLabels` and `RemoveLabels` to `IssuePatch`, validate all names and the overlap before any change, apply them in `AddIssue` and `UpdateIssue` after the issue row is saved and in the same changeset, and keep one revision step per write, including a labels-only patch and a patch whose label changes are all no-ops. Add store tests for Labels with the fields, Labels when adding, Bad name stores nothing, Unknown label to remove, Label the issue does not carry, Same name in both lists and Stale update with labels, each checking the revision, the labels and the set of labels afterwards.
- [x] 1.3 Confirm the store's `history` for a labelled update holds `issue_updated`, `label_added` and `label_removed` in one changeset. Verify with the Labels with the fields test from 1.2 rather than a second test.

## 2. HTTP API

- [x] 2.1 Accept `labels` on `POST /api/issues` and `add_labels` and `remove_labels` on `PATCH /api/issues/{id}` with the strict body rules (null and non-arrays refused, the error's field naming the key, refused on other routes), and send them from the client. Add route tests for Labels on add, Labels on patch, Bad label on patch, Not an array and Wrong route.
- [x] 2.2 Extend `TestServicesAgree` with an add and an update carrying labels, and verify the store and the HTTP client answer the same.

## 3. MCP

- [x] 3.1 Add `store.Labels` to the `Service` interface in `internal/mcpserver`, then `list_labels` (read-only, answering `{"labels":[...]}` with the API's items), `add_label` and `remove_label` (adds and destructive annotations, `id` and `label`, answering with the issue), their descriptions stating how labels work, and register them. Add tests for Listing labels, Same answer as the HTTP API, Adding a label, Adding it again, Removing a label, Unknown label to remove and Malformed name, and update the tool list and Annotations tests for fourteen tools.
- [x] 3.2 Add `labels` to `add_todo` and `add_labels` and `remove_labels` to `update_todo`, in the schemas and the handlers, with null refused. Add tests for Added with labels, Bad label adds nothing, Labels with a change, Labels only, Stale update with labels, Bad label changes nothing and Same label in both lists, and Filtering after labelling.
- [x] 3.3 Read `label_added` and `label_removed` in the trail, add the `labels` kind last in the kind order and the `labels` object to every entry whose changeset has label changes, and update the comment on `trail` that says label-only writes have no entry. Add tests for Label change in the trail and Labels with a change, and verify the existing trail tests still pass.

## 4. Documentation and verification

- [x] 4.1 Update README's MCP section, docs/roadmap.md and docs/term-sheet.md for the three tools, the new arguments, the label rules stated once (created on first use, case folded in any script (accents are not stripped) with the first spelling kept, one line, no length limit, no replace-all) and the rebuild and `/mcp` reconnect step. Verify the wording matches the deltas and holds no real task data.
- [x] 4.2 For each added or changed test, break the behaviour it guards on a temporary copy and confirm it fails, such as skipping the rollback of created labels, touching the revision twice, or dropping a label-only changeset from the trail; fix or delete any test that still passes. Record the evidence under `tmp/`.
- [x] 4.3 Run `make check` with Go's test cache on, `openspec validate add-mcp-labels --strict` and main-spec validation. Then build the binary and, with `TODOS_DB` set to a scratch database on every call, add an issue with labels through `todos mcp`, update it with `add_labels` and `remove_labels`, call `list_labels`, and read `get_todo` with `history` true, checking the answers against the specs. Do not run it against the default database.
