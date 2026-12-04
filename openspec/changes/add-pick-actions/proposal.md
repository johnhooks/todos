## Why

Picking an issue for Today is the one move the owner makes all day, and it is only possible from the command line or through an agent. The pages show Backlog and Today but cannot move an issue between them, so the owner reads a list in the browser and then switches to a terminal to act on it. A pick and an unpick action on each row closes that gap, using the actions area the copy-context change adds.

## What Changes

- `POST /issues/{id}/pick` and `POST /issues/{id}/unpick`: the first writes the pages make. Each is a plain form post that answers with a redirect back to the page it came from, so it works without script.
- Backlog rows get a pick action; Today rows that are not doing get an unpick action. Someday rows and doing rows get neither, because the store refuses to pick a someday issue or unpick a doing one.
- The design page and experiments draw the actions disabled, so a made-up issue can never pick a real one that shares its id.
- Writes from the pages record the entry point `web`, which the history spec already names.
- **BREAKING (policy):** the web spec says Backlog rows have no mutation controls and that non-GET requests to pages keep their method-not-allowed answer. Both change for these two routes only.

Not included: moving a someday issue to open and picking it in one step, picking from a search or detail view that does not exist yet, undo, a reason field, and a script that updates the row in place. After an action the page reloads.

## Capabilities

### New Capabilities
- `pick-actions`: the two routes, what they change, where they send the browser back, how they refuse, and which rows carry which action.

### Modified Capabilities
- `web`: Backlog rows carry the pick action instead of no mutation control, the filtering requirement's method rule names the two routes as the exception, and the actions area holds the pick actions beside copy context.

## Impact

- `internal/web`: two POST handlers and a return-path check, `Picked` and `Pickable` facts on the issue row, the action forms in `molecule_issue.templ`, two icons in `atom_icons.templ`, stylesheet rules for a form button, design-page data.
- `docs/design-system.md` (Actions), `README.md` and `docs/roadmap.md`.
- No store, HTTP API, MCP or schema change: the pick is `UpdateIssue` with `Today`.
- Depends on `add-issue-context-copy`, which adds the actions area and `/assets/copy.js`; that change must be archived first, since this change's `web` delta is written over its requirement.
