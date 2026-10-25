## Why

Second-precision timestamps let two writes in the same second pass the same stale-write check. Issues and people need a persistent version independent of the clock so an agent cannot unknowingly overwrite intervening changes.

## What Changes

- Add persisted positive integer revisions to issues and people, including existing records through a new migration. Return revisions wherever full issue and person records are exposed.
- Advance a record's revision atomically with effective changes, including associated data and lifecycle changes. Rejected writes and no-ops leave it unchanged.
- **BREAKING**: Replace `if_updated_at` with `if_revision` in store patches, HTTP requests and MCP tools. Reject legacy request fields rather than silently losing protection.
- Retain `issue_stale` and `person_stale`, now naming `if_revision`. Preserve optional guards in the store and HTTP API and the existing MCP requirements for guarded writes.
- Tell agents to reread and reconsider their intended edit after a conflict, rather than replaying the old payload with a fresh revision.
- Keep timestamps at second precision and existing CLI editing behavior unchanged.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `todo-store`: Persist issue revisions and compare expected revisions atomically; define associated changes that advance them.
- `people`: Persist person revisions and protect updates independently of timestamps.
- `http-api`: Expose revisions and replace timestamp preconditions with validated integer preconditions.
- `mcp`: Use revision preconditions in tools, results and conflict recovery instructions.
- `cli`: Include revisions in issue and person JSON output.

## Impact

A new SQLite migration, store models/read projections and mutation paths, HTTP encoding/decoding and client conversion, MCP schemas and instructions, and CLI JSON serializers. Existing timestamp-based clients must upgrade together with the server. No new dependency, new error code, timestamp precision change, automatic merge, or implementation is part of this proposal.
