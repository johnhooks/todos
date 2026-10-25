## 1. Persist and return revisions

- [x] 1.1 Read docs/testing.md and docs/errors.md, then add the next migration for bounded issue/person revisions with default 1. Extend `TestOlderDatabase` to prove “Existing issue gets a revision” and “Existing person gets a revision” for populated live/deleted rows without changing data or history; verify new records with initial owned data start at 1 in existing creation tests.
- [x] 1.2 Add revision to store models and all full-record reads, including list and nested projections, excluding lightweight references and business history fields. Update `TestFieldListsMatchColumns` metadata exclusions; verify through the existing creation/read tests and history assertions rather than tests of trivial accessors.

## 2. Enforce store preconditions and advance versions

- [x] 2.1 Replace timestamp preconditions with optional `IfRevision` in issue/person patches. Validate bounds and compare under the existing writer transaction before no-op detection. Adapt `TestUpdateFromTheVersionRead` and `TestUpdatePersonFromTheVersionRead` to prove changed/unchanged scenarios with a frozen clock, greater-than-current mismatch, invalid preconditions, stale empty patches and unchanged history on rejection; retain omission behavior.
- [x] 2.2 Advance revisions in effective issue edits, comments, labels, links and both relation endpoints; handle duplicate auto-drop atomically. Extend the existing tests in issues_test.go, comments_test.go, labels_test.go, links_test.go and relations_test.go only where needed to prove “Owned data changed within one second” and “Compound duplicate write”, plus no-op/rollback preservation. Assert greater revisions, not exactly one increment for compound writes.
- [x] 2.3 Advance person revisions for fields, private notes and identities, and issue/person revisions for delete/restore, including subtrees. Extend existing people and lifecycle tests to prove “Private notes and identities invalidate a read”, both “restored after a read” scenarios and “Cascades invalidate affected records”; preserve private-note omission from agent results.
- [x] 2.4 Audit project/person/issue purge SQL and bump surviving issues losing stored project, membership or relation data. Extend existing purge tests to prove the remaining “Cascades invalidate affected records” cases, preserving erased history behavior. Review all issue/person UPDATE statements against the design's mutation inventory.
- [x] 2.5 Add one store-owned competing-writer test table for issue and person patches, using two store instances on one real database, proving “Competing issue updates” and “Competing person updates” without sleeps. Verify no-op, rollback and revision exhaustion preserve state/history in the owner-layer tests, adding cases only where existing tests do not prove these behaviors.

## 3. Carry the contract across entry points

- [x] 3.1 Replace HTTP patch fields with validated optional integer `if_revision`, reject legacy `if_updated_at`, and propagate numeric revisions through server JSON and client conversions. Adapt existing HTTP route cases for “Stale patch”, “Stale person patch”, “Invalid revision on the wire” and “Legacy precondition rejected”; update `TestServicesAgree` for “Read and write revisions round trip”, including omission and exact integer preservation. Do not repeat store mutation rules in HTTP tests.
- [x] 3.2 Update MCP tool schemas, runtime decoding, descriptions and initialization instructions to use revisions and require rereading/re-evaluation on conflict. Adapt `TestUpdateTodoScenarios`, `TestUpdatePersonScenarios` and existing server instruction/chained-write cases to prove required versus optional preconditions, invalid/legacy rejection, result chaining and recovery guidance. Remove obsolete timestamp backdating helpers and verify the instruction-size limit still passes.
- [x] 3.3 Expose revisions in CLI issue/person JSON without changing text output or adding edit flags. Extend `TestJSONFields` and `TestPersonAsJSON` to prove “Revision available to a script” in the existing local and remote test runs, including full nested records where those serializers are distinct.

## 4. Verify the integrated change

- [x] 4.1 Confirm each added or materially changed regression assertion fails when its guarded behavior is deliberately broken on a temporary copy. Record which behavior each assertion protects, consolidate overlapping tests and retain existing scenario tests that already prove unchanged behavior, following docs/testing.md.
- [x] 4.2 Run `make check` with Go's cache enabled, `openspec validate revision-based-writes --strict` and `openspec validate --specs`. Review the final diff for omitted revision paths, stale timestamp-precondition documentation and unintended timestamp/history changes; report verification results and the coordinated client/server migration requirement.

## Verification results

- `make check` passed: formatting, generated templates, lint, tests, race tests and the CLI suite against the HTTP server, with Go's cache enabled.
- Strict change validation and all 14 main specs passed; `git diff --check` passed.
- 22 deliberate mutations on a temporary copy were detected. Migration/default and range changes failed migration or exhaustion tests; disabled guards failed stale-write and competing-writer tests; omitted increments failed owned-data, lifecycle and cascade tests; a no-op increment failed rollback tests. Dropped client preconditions failed `TestServicesAgree`; missing JSON revisions failed the existing serialization/CLI/MCP tests; missing MCP guards or recovery instructions and accepted legacy fields failed their boundary tests.
- Revision checks remain inside the SQLite writer transaction. Timestamps retain their precision; old clients must switch to `if_revision` and MCP sessions must reconnect.
