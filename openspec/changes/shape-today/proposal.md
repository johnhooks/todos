## Why

Today is a preconfigured view into what is happening today, not a list to set up: it is short by design, so a search box, six filter fields, switches and property chips are mostly noise there. And the moment an issue is closed it leaves Today, so a day's work leaves no trace on the page that planned it.

## What Changes

- **Fewer controls on Today.** Today's header keeps its bar with the day, a Filter button whose popover offers Person only, and a Display button whose popover offers Ordering only. It drops the search box (the browser's own find is enough on a list this short), the Status, Priority, Project, Label, Due date and Blocked filters, Show sub-issues and Display properties. Its rows always show the default properties. A chip and Reset still show and clear a person filter, and the display's Reset clears an ordering.
- **Refused on Today.** `q`, `status`, `priority`, `project`, `label`, `due`, `blocked`, `subissues` and `props` on Today answer status 400 naming the parameter, as `page` already does.
- **Done and dropped.** Below its picks, Today always shows a fold, folded by default, whose summary reads "Done and dropped" and its count: every issue marked done or dropped today, by the server's day, whether or not it was picked, most recently closed first. Opened, each is one condensed line: its status glyph, id and title, with no details, links, notes or actions, a reference of what was wrapped up. A person filter narrows it too. It is not counted in "N picked", and it is left out when nothing closed today. It is drawn from the workspace experiment's "Done today" fold.
- **The fold stays open.** Opened, the fold stays open across a pick, a status or priority change and a filter, as the header's popovers do.
- Backlog, Someday and Issues are unchanged.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `view-filters`: Today offers only the Person filter and no search box.
- `view-display`: Today's Display popover offers only Ordering; Show sub-issues and Display properties are offered on Backlog, Someday and Issues; Today's Done and dropped fold.
- `web`: Today does not accept `q`.
- `htmx-extension`: the Done and dropped fold, opened, stays open across a swap.

## Impact

- `internal/web`: Today's view definition offering Person only and no search, toggles or properties; the header drawing no search box where the view offers none; Today's handler reading what closed today as list items and its panel drawing the fold; the `todos` extension keeping the fold open across a swap; the design page's Today examples.
- Builds on `add-display-properties`. Independent of `add-grouping` and `add-view-preferences`; preferences save Today's person filter and ordering with the rest.
- No change to the store, the HTTP API, MCP or the command line. No migration.
