## Context

See proposal.md for motivation. `IssuePatch` and `PersonPatch` currently carry `IfUpdatedAt`. Their checks compare second-precision timestamps inside `Store.write`. That transaction inserts its changeset before calling the mutation callback, acquiring SQLite's writer lock before reading the precondition. Multiple entry points share these store methods, including the CLI, HTTP client and MCP.

Not all mutations go through the ordinary update helpers. Delete/restore use direct SQL; project purge clears issue projects; person purge removes issue memberships; issue purge removes relation rows. Relations touch both endpoints and marking a duplicate also saves the source issue. Existing databases must be migrated in place.

## Goals / Non-Goals

**Goals:** Make guarded replacements safe against intervening committed mutations, regardless of clock resolution or clock movement. Preserve transaction rollback, history, privacy and existing error precedence for missing/deleted records.

**Non-Goals:** Version projects, provide a snapshot of the entire graph, make every command conditional, add automatic merging/retries, change timestamp precision, or introduce event sourcing. Read projections currently assemble associated data separately; this change does not promise a globally consistent graph read.

## Decisions

### Persist revisions as bounded integers

Add a new migration after the current migrations with `revision INTEGER NOT NULL DEFAULT 1` on issues and people, constrained to integer values between 1 and 9007199254740991. Use `int64` internally and JSON integers on the wire. The upper bound is exactly representable by JavaScript clients. A constraint failure at exhaustion must roll the write back as an internal error, never wrap or convert to floating point. No practical record should approach it.

Keep revision metadata separate from business fields and history diffs; update the existing history field-list exclusions. New records start at 1 including their initial links and identities. Existing live and deleted records start at 1 without rewriting history or timestamps. Epoch timestamps, milliseconds and random tokens were considered: clocks still collide or move backwards, while integer counters are simpler to inspect and persist than random tokens.

### Check under the existing writer transaction

Replace `IfUpdatedAt *time.Time` with `IfRevision *int64`. Validate supplied bounds, load the live record and compare its revision inside `Store.write`, after its initial changeset INSERT has acquired the writer lock. Keep the lock through mutation and commit. This serialization prevents a second writer from slipping between comparison and mutation; a comparison outside the transaction would not.

Reuse `issue_stale` and `person_stale` with field `if_revision`. Check before no-op detection, so an empty stale patch still fails. Omission remains unconditional. No-op and rejected callbacks roll back the opened changeset. Keep failure messages instructing the caller to read again. Do not automatically retry a stale payload.

Use SQL `revision = revision + 1` in effective mutation paths, never assign from an application snapshot. A compound operation may increment more than once, such as touching a duplicate's relation then saving its dropped status. Clients compare equality only. This avoids transaction-wide deduplication machinery with no safety benefit; all increments still roll back together.

### Audit all mutation paths explicitly

| Path | Records whose revisions advance |
| --- | --- |
| Issue field or role edit | Edited issue |
| Comment add/delete, label attach/remove, link add/remove | Owning issue |
| Relation add/remove, including duplicate handling | Both endpoints |
| Issue subtree delete/restore | Each row whose deletion state changes |
| Person field, private note or identity edit; delete/restore | Person |
| Person purge | Each surviving issue losing membership or changing status |
| Project purge | Each surviving issue losing its project |
| Issue purge | Surviving endpoints losing relation rows |

Extend `saveIssue`, `touchIssue`, person updates and direct SQL paths rather than adding database triggers. Application paths know whether a mutation is effective and already own history behavior. Initial inserts remain at revision 1. For purge, collect surviving endpoint IDs before deleting relations and bump each affected endpoint without recording a history entry that names an erased issue. Purged records themselves need no new revision. Preserve current timestamp semantics on lifecycle and purge paths; advancing revision does not require changing `updated_at` behavior.

A person's rename or another issue's status can alter a projected display without changing an issue's stored fields or memberships. Such projections are outside this record's revision boundary. Private-note changes do advance the person revision even though MCP omits the private content.

### Propagate versions through existing contracts

Add `Revision` to store issue/person models and every full-record projection. Add numeric `revision` to HTTP and CLI JSON and HTTP client conversions, including nested full records. Lightweight references stay as they are. MCP inherits the HTTP shapes while continuing to remove private notes.

Replace request and tool fields with `if_revision`. HTTP allows omission; MCP requires it for every `update_todo` and for notes/identity replacements in `update_person`, retaining the optional guard for name-only edits. Link tools remain unguarded but their changes invalidate earlier issue revisions. Validate argument values in handlers as well as published schemas; never rely solely on MCP schema validation. Reject `if_updated_at` explicitly through existing unknown-field handling, including when the new field is also present.

Keep post-write reads as the existing result semantics: another committed writer may have advanced the returned record again. Clients must evaluate the complete returned record before their next edit, not assume a revision is the only thing that changed. MCP instructions must tell agents to reread and re-evaluate after conflicts, while preserving the existing concise instruction limit and capture rules.

## Risks / Trade-offs

- A missed direct SQL or cascading path can leave an old revision valid. Mitigate with the mutation inventory and store-owned regression cases for each distinct path.
- Old clients cannot use timestamp guards after the change. Reject legacy fields and upgrade local clients/server together; do not silently accept a weaker guard.
- Already-running pre-revision processes can bypass revision advancement after another process migrates the database. Stop all old writers before migration and restart them with the new binary. Database-level fencing of old processes is deferred; this operational requirement is accepted for the local deployment.
- Unguarded HTTP/store and existing CLI writes remain unconditional. They still advance revisions, so guarded agents notice them. Making every command guarded is separate work.
- Revisions can have gaps after compound operations. Document equality semantics, and assert advancement rather than exactly one increment in tests.
- SQLite transaction ordering is essential. A competing-writer test on two store connections to one real database must catch moving the check outside the writer transaction.

## Migration Plan

1. Add the next numbered migration; do not modify old migrations or recreate the database. Verify preservation against a populated pre-revision database, including deleted records and history.
2. Stop all old HTTP servers, stdio MCP servers and development processes using the database before an upgraded process opens it. Ship store, serializers, HTTP client, MCP schemas and CLI together, then restart those processes with the new binary. Restart MCP sessions so they discover the new tool schemas. Existing clients reread records to obtain revisions.
3. Keep a normal database backup before upgrading. There is no down migration; rollback to a pre-revision binary requires restoring the matching backup while stopped. Older binaries refuse the newer schema version at startup only; processes that already opened the database must be stopped as described above.

## Tests

Follow docs/testing.md. Store tests own stale-write and revision semantics. Adapt `TestUpdateFromTheVersionRead` and `TestUpdatePersonFromTheVersionRead` to fixed-clock revisions, preserving stale no-op assertions. Extend existing mutation tests with revision assertions for their distinct paths; add cases only for uncovered cascade, rollback or concurrent-write behavior. Prove the same-revision competing writers case against real SQLite through two store instances. Extend `TestOlderDatabase` for the migration and retain `TestFieldListsMatchColumns` with revision excluded as metadata.

HTTP tests own integer decoding, null/legacy rejection and 409 code/field mapping, not a second set of store mutation tests. `TestServicesAgree` owns store/client parity and exact version round trips. Adapt existing MCP scenario tests for required/optional guards, schema/runtime agreement, result chaining and recovery instructions; remove timestamp backdating fixtures. CLI `TestJSONFields` and `TestPersonAsJSON` own JSON exposure in local and remote modes, with no new conflict-rule suite.

For each added or materially changed regression assertion, deliberately break the guarded behavior on a temporary copy and confirm it fails. Run `make check` with Go's cache enabled and validate the OpenSpec change and main specs. Browser testing is unnecessary because page behavior is unchanged.
