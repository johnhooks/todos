## Why

Today shows selected work but offers no way to browse the remaining commitments or distinguish them from possibilities. Add Backlog and Someday so the owner can review real items before adding browser write actions or scheduling.

## What Changes

- Add `someday` as an issue status for possible work without a current commitment. Keep existing issues unchanged; migration preserves their data and IDs.
- Keep ordinary lists focused on open, doing and waiting issues. Someday is explicitly queryable, remains unfinished, and retains dependency relationships.
- Someday cannot be picked for Today or snoozed. Moving into it clears an existing pick, snooze and waiting-on set; promotion to open does not select Today. Existing explicit transitions to doing or waiting remain available.
- Add read-only `/backlog` and `/someday` pages with shared navigation, search, project/person filters and pagination. Backlog shows open, unsnoozed, unpicked issues; Someday shows live someday issues. Someday rows show the live issues they block.
- Expose the new status through existing CLI, HTTP API and MCP operations. Keep dependency blocking active when a prerequisite becomes someday. Never move dependents or sub-issues automatically.
- **BREAKING for exhaustive status consumers:** issue status can now be `someday`; upgrade binaries and refresh MCP tool schemas together.
- Browser mutations, bulk movement, confirmation previews, a Waiting page, calendar integration, and scheduling remain separate changes.

## Capabilities

### New Capabilities

None. Extend existing capabilities.

### Modified Capabilities

- `todo-store`: Someday lifecycle, status validation, explicit reads and default-list exclusions.
- `issue-relations`: Someday blockers remain active; duplicate handling includes unfinished someday issues.
- `cli`: existing add/edit/list operations accept someday and all-status searches include it.
- `http-api`: the existing issue endpoints accept and return the new status without new routes.
- `mcp`: tool status schemas and descriptions include someday; capture searches include possibilities to avoid duplicates.
- `web`: Backlog and Someday pages, safe GET filters and paging, navigation, dependency details, and design-page examples.

## Impact

- Store status definitions, rules, view defaults, counts and migration `0006` after `0005_doing.sql`. Existing active project/label counts continue to exclude someday; unfinished dependency semantics include it.
- CLI help and filtering, HTTP status round trips, MCP schemas/instructions, and existing contract tests.
- Go web handlers and templ components over the existing service, local CSS, and a same-origin GET-form policy. No JavaScript or htmx dependency is necessary for this read-only change.
- Implementation updates the roadmap, README, design-system documentation and term sheet. No changes to external services or private task data.
