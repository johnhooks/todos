# view-display Specification

## Purpose

How a view's list is shown, chosen from its page: the Display popover and, for now, the ordering of the list, carried in the URL like the view's filters.

## Requirements

### Requirement: Ordering parameters
A view's page SHALL accept `order` and `dir`, each at most once. `order` SHALL be one of the fields below and `dir` SHALL be `asc` or `desc`; a `dir` that is absent SHALL mean the field's own direction, and a `dir` without `order` SHALL apply to the view's default ordering field, priority.

| `order` | Sorts by | Own direction | Offered on |
|---|---|---|---|
| `priority` | priority, urgent first, no priority last | `asc` | every view |
| `due` | due date, soonest first, no due date last | `asc` | every view |
| `created` | when the issue was added, newest first | `desc` | every view |
| `updated` | when the issue last changed, newest first | `desc` | every view |
| `title` | title, A to Z, ignoring case | `asc` | every view |
| `closed` | when the issue was closed, newest first, open issues last | `desc` | Issues |

Issues that tie SHALL keep the store's order for ties. Without `order` and `dir`, a view SHALL list in its default order. An `order` the view does not offer, an unknown `order` or `dir`, and a repeated parameter SHALL answer status 400 with an HTML explanation naming the parameter, and change nothing. Changing `order` or `dir` SHALL return to page 1; the view's filter, chip, search and paging links SHALL keep them.

#### Scenario: Soonest first
- **WHEN** issues due on 2026-12-10, 2026-12-05 and none are on Backlog and `/backlog?order=due` is requested
- **THEN** they are listed due 2026-12-05, then 2026-12-10, then the one with no due date

#### Scenario: Reversed
- **WHEN** `/issues?order=updated&dir=asc` is requested
- **THEN** the issue changed longest ago is listed first

#### Scenario: Closed only on Issues
- **WHEN** `/backlog?order=closed` and `/issues?status=all&order=closed` are requested
- **THEN** Backlog answers status 400 naming `order`, and Issues lists the most recently closed issue first and open issues last

#### Scenario: Bad ordering
- **WHEN** a view is requested with `order=size`, `dir=up`, and `order=due&order=title`
- **THEN** each answers status 400 naming its parameter

#### Scenario: Filters keep the ordering
- **WHEN** `/backlog?order=due&page=2&priority=urgent` is requested
- **THEN** its filter links, chip links, Reset link, paging links and search form carry `order=due`, and its filter, chip and Reset links carry no `page`

### Requirement: Ordering on Today
Today SHALL accept `order` and `dir` and order the doing picks and the other picks each by them, keeping Doing before Next, and SHALL still never page.

#### Scenario: Today by due date
- **WHEN** two doing picks and two open picks have due dates and `/today?order=due` is requested
- **THEN** the doing picks are listed under Doing soonest first and the open picks under Next soonest first

### Requirement: Display popover
Each view's header SHALL hold a Display button after the Filter button, at the right of its tools row, with a touch area at least 24 CSS pixels square and named "Display" in visible or visually hidden text, that opens a popover (`popover` and `popovertarget`) of labelled rows, the label on the left and its controls on the right. Its first row SHALL be labelled "Ordering" and hold a direction link and a field button. The field button SHALL name the field in effect and open a second popover, nested in the first so opening it keeps the first open, listing the fields the view offers, in the order of the table above, by name: Priority, Due date, Created, Updated, Title and, on Issues, Closed. The field in effect SHALL be marked by `aria-current` and a visible check, not by colour alone, and each field SHALL link to the view ordered by it in its own direction. The direction link SHALL show an up arrow while the direction in effect is `asc` and a down arrow while it is `desc`, SHALL be named, in visually hidden text and its title, by the direction in effect and the one it shows, in words for what they mean ("Urgent first" and "Low first" for priority, "Soonest first" and "Latest first" for due date, "Newest first" and "Oldest first" for created, updated and closed, "A to Z" and "Z to A" for title), as "Soonest first; show latest first", SHALL have a touch area at least 24 CSS pixels square, and SHALL link to the view ordered by the same field in the other direction. Each link SHALL lead to the view's path with every other parameter of the request kept but `page`, `order` set to its field and `dir` set to its direction, left out when it is the field's own direction and `order` left out as well when the field is priority, the view's default. Opening and closing either popover by Escape or by activating elsewhere, and returning focus to its button, SHALL need no script. The popovers SHALL be flat: a thin line, no shadow and no transition, from the colour roles, never the alert colour, with every row at least 24 CSS pixels tall.

#### Scenario: Choices per view
- **WHEN** Backlog and Issues are requested
- **THEN** Backlog's list of fields offers Priority, Due date, Created, Updated and Title, and Issues' offers those and Closed

#### Scenario: Links for an ordering
- **WHEN** `/backlog?priority=high&page=3` is requested
- **THEN** the field button reads "Priority", Priority is marked current and links to `/backlog?priority=high`, Due date links to `/backlog?order=due&priority=high`, and the direction link shows an up arrow, is named "Urgent first; show low first" and links to `/backlog?dir=desc&priority=high`

#### Scenario: Reversing a field
- **WHEN** `/backlog?order=created` and then `/backlog?order=created&dir=asc` are requested
- **THEN** the first's direction link shows a down arrow, is named "Newest first; show oldest first" and links to `/backlog?dir=asc&order=created`, and the second's is named "Oldest first; show newest first" and links to `/backlog?order=created`

### Requirement: Ordering updates the list in place
Each ordering link SHALL be boosted as the filter links are: with script, following it SHALL replace the list panel, put its address in the address bar and the browser's history, and announce its name and count, leaving the Display popover, and the list of fields if it was open, open again after the swap with focus on the choice, as `htmx-extension` describes; without script, it SHALL load the page at that address.

#### Scenario: An ordering in a browser
- **WHEN** Display, the field button, then Due date, is chosen on Backlog in a browser that runs scripts
- **THEN** only the list panel and the header change, the address is `/backlog?order=due`, a history entry is added, the Display popover and the list of fields are open again with focus on Due date, and Back returns to `/backlog` with its list

#### Scenario: Reversing in place
- **WHEN** the direction arrow is then chosen
- **THEN** the address is `/backlog?dir=desc&order=due`, the Display popover is open again with focus on the arrow, and the arrow points down

### Requirement: Display design examples
The design page SHALL draw the Display button and its popover open in the flow from made-up data, with its choices drawn without links, so nothing on the design page leads to a real view. A display experiment SHALL precede adoption, checked in light and dark at desktop width and at 360 CSS pixels.

#### Scenario: Inert display example
- **WHEN** `/design` is requested
- **THEN** it holds the Display popover, none of whose choices is a link
