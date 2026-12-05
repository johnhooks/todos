## Context

After `add-display-popover`, a view's state is its address: filters and search (`filters.go`), ordering (`display.go`), each read against what the view's definition offers (`views.go`) and kept by every link the header draws through one set of parameters. The Display popover is labelled rows; its links are boosted, push their address, and the `todos` extension reopens the header's popovers after the swap with focus on the choice. A row (`issueRow`, built by `newIssueRow` and `details` in `today.go`) shows its id, priority, status, title, a line of details in the command line's order, its links and its notes; Someday adds the issues each row blocks. The store already returns every field the new properties need on the issue read whole: `CreatedAt`, `UpdatedAt`, `ClosedAt`, `Source`, `SnoozedUntil`, `SubIssueCount`, `SubIssueClosedCount` and `CommentCount`, and filters on `parent_id` and `snoozed`.

## Goals / Non-Goals

**Goals:**
- Properties and toggles as two more tables beside the filter fields and orderings, read by the parser, the popover and the links.
- Rows drawn from one set of properties in effect, so the defaults draw exactly today's rows.

**Non-Goals:**
- Remembering a view's state; that is `add-view-preferences`, which stores the address this change makes complete.
- Grouping, capped groups and an always-grouped Issues; a later change.
- Showing sub-issues nested under their parent.

## Decisions

### Properties are the shown set, in the URL as a list

`props` names the properties shown, not a difference from the defaults, so an address reads the same whatever the defaults later become, and a chip's link is the set in effect with one word added or taken out. It is left out while it equals the view's defaults, so the plain view is the plain address. `none` stands for the empty set, since an empty value means "no filter" everywhere else. A difference (`+created,-labels`) would be shorter but harder to read and to type.

### The table carries each view's defaults

Each property row says which views offer it and which show it by default: Blocks is shown on Someday only, as now; Closed is offered on Issues only, the one view with closed issues. The defaults are read from the table, so the "defaults draw today's rows" promise is one place to check.

### Rows draw what is in effect

`newIssueRow` keeps building every part, and the row takes the set in effect: the templates skip a part that is off, and `details` skips a detail that is off. The new details are appended after the existing ones in the table's order, worded as the existing ones are: "sub-issues 2/3", "3 comments", "snoozed until 2026-12-10", "created 2026-11-02", "updated 2026-12-01", "closed 2026-12-04", "source ~/Projects/x". Blocks moves from the view's `Blocks` flag to the property; the relations are on the issue read whole already, so any view can show it.

### Toggles are parameters with a view's default

`subissues` and `snoozed` take `show` or `hide`. Sub-issues hidden adds `parent_id` is none. Snoozed moves out of Backlog's and Someday's locked filters into their defaults, and Issues' locked "snoozed or not" becomes its default, so the toggle replaces a default the way a filter parameter does; Today offers no `snoozed`, since its locked "picked" already decides. The `holds` recheck that mirrors locked filters loses its snoozed test with it, and the toggle in effect is checked beside the status in effect, as `allows` does.

### The popover's sections

Ordering, then the two toggle rows, then "Display properties" with its chips wrapping, each section divided by a thin line as Linear's are. A switch is a link drawn as a track and knob: the knob's side and the link's name ("Show snoozed: off") carry the state. A chip is a link with a solid edge when shown and a dashed edge when not, and a name that says which, the same dashed-versus-solid language the filter values use.

## Risks / Trade-offs

- [Long addresses] → `props` appears only when it differs from the defaults, and `add-view-preferences` brings a view back from its plain address, so a typed or menu address stays short.
- [`aria-pressed` on a link] → a link is the right element for a place in history, and `aria-pressed` is not valid on one; the chip says its state in its visually hidden name instead ("Labels, shown"), with the edge for sight.
- [Twenty-one chips at 360 CSS pixels] → they wrap, a control high, in the popover's width; checked in the experiment.

## Tests

The web package tests this change through its routes over a real store, as `view-filters` and the ordering are tested; the store's filters on `parent_id` and `snoozed` are already tested in the store and are not tested again.

- `view-display`: A property turned off, A property turned on, Defaults draw rows as before, Closed only on Issues, A chip's link, Back to the defaults and Bad properties through the pages; Top-level work only, Snoozed on Backlog, Snoozed hidden on Issues, Bad toggle and Links keep a toggle; the inert design example.
- `views`: Snoozed is a default, beside the existing view membership tests.
- The chip and switch in a browser, with the popover staying open, are checked by hand.
