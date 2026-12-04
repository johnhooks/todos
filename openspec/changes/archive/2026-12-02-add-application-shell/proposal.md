## Why

Today, Backlog and Someday currently look like separate centered pages, with navigation and width rules attached to each list. An initial application shell will give them a consistent frame and establish where navigation, view controls and issue content belong before browser actions or other view types are added.

## What Changes

- Introduce a shared shell with a left menu and a flexible main issue-list area on desktop.
- Put Today, Backlog and Someday in the menu, with the current destination identified. Keep their existing URLs and list behavior.
- Make the shell own page width, spacing and responsive layout; keep the view name, counts, filters and paging with the selected view.
- Draw the menu as Ableton Live's browser, as the rest of the pages are: a header bar with the application name that lines up with the view's bar, a small section label, and dense, flat destination rows with the current one on the view colour. It stays three plain links; the workspace experiment's counts, glyphs and project and person sections are not adopted.
- Reflow the menu into a compact, labelled navigation area above the list on narrow screens, without JavaScript or stored layout preferences.
- Preserve the existing issue rows, priority badges, details, notes and external links. Record the already approved neutral badges and No priority dash in the web contract, whose current text still says none has no icon. Keep this first shell read-only.
- Prototype the reduced shell using the workspace experiment as visual reference, then show its actual parts on `/design` with made-up data.

This does not add an All issues view, issue selection/detail pane, quick capture, sidebar counts, project/person navigation, web mutations, scheduling, or the workspace experiment's unimplemented destinations.

## Capabilities

### New Capabilities

None. This extends the existing web capability.

### Modified Capabilities

- `web`: shared application shell, responsive left navigation, consistent issue-list geometry and shell design examples.

## Impact

- Depends on the implemented `add-backlog-and-someday` change. Its web delta must be synced before this change is archived; its lifecycle, filter and paging contracts remain intact.
- Changes are confined to web page composition, templ components, stylesheet, web presentation tests and documentation. The relevant entry points are `layout.templ`, `page_today.templ`, `page_work_list.templ`, `molecule_work_controls.templ`, the list organisms and `assets/site.css`.
- `experiment_workspace.templ` is a visual reference, not a feature checklist. `/design`, experiments and generic error pages retain their standalone purposes.
- No database migration, new service query, API/CLI/MCP behavior, frontend dependency or CSP expansion is required.
