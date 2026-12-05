# view-filters Specification

## Purpose

Narrowing a view from its page: the filter popover and its submenus, the chips that show and remove active filters, and the readable URL parameters that carry them, so a filtered view is a link.

## Requirements

### Requirement: Filter parameters
A view's page SHALL accept one query parameter per field it offers, each at most once, and, on Backlog, Someday and Issues, `q` for search. Values SHALL be separated by commas and matched as follows, every filter combining with the view's locked filters, its remaining default filters and each other by AND:

| Parameter | Values | Matches | Offered on |
|---|---|---|---|
| `status` | one or more of the view's statuses, or `all` on Issues | status is any of them; `all` is no status filter | Issues (open, doing, waiting, someday, done, dropped) |
| `priority` | one or more of urgent, high, medium, low, none | priority is any of them | Backlog, Someday, Issues |
| `project` | one or more positive project ids | project is any of them | Backlog, Someday, Issues |
| `label` | one or more label names | has any of the labels | Backlog, Someday, Issues |
| `person` | one positive person id | waits on or is owed to that person | every view |
| `due` | one of `overdue`, `today`, `week`, `none` | due before today; due today; due from today through six days later; no due date | Backlog, Someday, Issues |
| `blocked` | one of `yes`, `no` | an open issue blocks it; none does | Backlog, Someday, Issues |

An empty value SHALL mean no filter on that field. A parameter the view does not offer, a repeated parameter, an unknown or repeated value, more than one value where the field takes one, `all` beside another status or on a view other than Issues, and a malformed id SHALL each answer status 400 with an HTML explanation naming the parameter, and change nothing. A well-formed project or person id that does not exist, and a label name that no label has, SHALL match nothing and SHALL stay in the filter, as a chip naming it. Today SHALL be the day in the server's time zone, as the store reckons due dates.

#### Scenario: Several fields
- **WHEN** `/backlog?priority=urgent,high&label=review&due=overdue` is requested
- **THEN** only backlog issues of urgent or high priority, labelled review and due before today are listed

#### Scenario: One person
- **WHEN** `/issues?person=3,4` is requested
- **THEN** the response is status 400 naming `person`

#### Scenario: Only Person on Today
- **WHEN** `/today?priority=high`, `/today?status=doing` and `/today?q=plan` are requested
- **THEN** each answers status 400 naming its parameter, and `/today?person=3` lists the picks that wait on or are owed to person 3

#### Scenario: Not offered here
- **WHEN** `/backlog?status=waiting` is requested
- **THEN** the response is status 400 naming `status`, and no waiting issue is listed on Backlog

#### Scenario: Bad values
- **WHEN** a view is requested with `priority=urgent,urgent`, `priority=soon`, `due=overdue,none`, `project=abc`, `status=all,open` and `status=all` on Backlog
- **THEN** each answers status 400 naming its parameter

#### Scenario: A filter that matches nothing
- **WHEN** `/issues?project=999` is requested and no project 999 exists
- **THEN** the page lists no issues and shows a chip naming project 999

### Requirement: Default filters can be removed
A view's default filter SHALL apply only while its parameter is absent. A parameter on the same field SHALL replace the default, and on Issues `status=all` SHALL remove it, so done and dropped issues are listed with the rest.

#### Scenario: Closed issues on Issues
- **WHEN** open, waiting, done and dropped issues exist and `/issues?status=all` is requested
- **THEN** all four are listed

#### Scenario: Status chosen on Issues
- **WHEN** `/issues?status=done` is requested
- **THEN** only done issues are listed

### Requirement: View header
Each view's page SHALL show, above its list panel and outside it, a header with the `id` `view-header` holding: a header bar with the view's name as the page's heading, and on Today the day, whose height matches the menu's header bar; and under it a tools row, present even when no filter is set, holding the search box, on every view but Today, the chips and their Reset link on the left and the Filter button on the right. The list panel SHALL keep the view's count, its rows and its paging, and no heading. Every answer to a request htmx made that holds the list panel SHALL hold the header as well, after the panel, with `hx-swap-oob="true"`, so a pick, a status or priority change and a filter each refresh the search box, where there is one, the chips and the popover's marks with the list. A full page SHALL carry the header in place, without `hx-swap-oob`.

#### Scenario: Header above the panel
- **WHEN** `GET /backlog` is requested
- **THEN** a header with `id="view-header"` and the heading "Backlog" comes before the list panel and outside it, and the panel holds the count and no heading

#### Scenario: An empty tools row
- **WHEN** `/backlog` is requested with no parameters
- **THEN** the header's tools row holds the search box and the Filter button, and no chip

#### Scenario: The header follows the panel
- **WHEN** `GET /backlog?priority=high` is requested with `HX-Request: true`
- **THEN** the answer is the list panel, then the header with `hx-swap-oob="true"` holding the chip "Priority is high", and the full page answer holds the same header without `hx-swap-oob`

### Requirement: Filter popover
Each view's header SHALL hold, at the right of its tools row, a Filter button, with a touch area at least 24 CSS pixels square and named "Filter" in visible or visually hidden text, that opens a popover (`popover` and `popovertarget`) listing, in the order of the table above, each field the view offers, by its name: Status, Priority, Project, Label, Person, Due date, Blocked. Each field SHALL open a submenu, a popover of its own, listing every value the field takes with its name as visible text, Status and Priority with their glyphs, Project with its colour; Project and Person SHALL list every project and person that is not deleted, however many there are, and Label every label. A value that is part of the current filter SHALL be marked by `aria-current` and a visible check, and SHALL NOT rely on colour. Each value SHALL be a link to the view's path with every other parameter of the request kept, that value toggled on or off, or for a field that takes one value, set or cleared, and no `page`. Opening and closing the popovers, by Escape or by activating elsewhere, and returning focus to their buttons SHALL need no script. The popovers SHALL be flat: a thin line, no shadow and no transition, from the colour roles, never the alert colour, with every row at least 24 CSS pixels tall.

#### Scenario: Fields per view
- **WHEN** Today, Backlog, Someday and Issues are requested
- **THEN** Today's popover lists Person only, Issues' lists Status first and Backlog's and Someday's list no Status, Backlog's, Someday's and Issues' then listing Priority, Project, Label, Person, Due date and Blocked

#### Scenario: A value toggles
- **WHEN** `/backlog?priority=urgent&q=plan&page=2` is requested
- **THEN** the Priority submenu's Urgent is marked current and links to `/backlog?q=plan`, and its High links to `/backlog?priority=urgent,high&q=plan`

#### Scenario: One value replaces another
- **WHEN** `/issues?due=overdue` is requested
- **THEN** the Due date submenu's Overdue is marked current and links to `/issues`, and its No due date links to `/issues?due=none`

#### Scenario: Every person
- **WHEN** 40 people exist
- **THEN** the Person submenu lists all 40

### Requirement: Filters update the list in place
Each value's link SHALL be boosted, so with script following it SHALL replace the list panel and the header with those the server answers for the link, put the link's address in the address bar and the browser's history, so Back returns to the view as it was, and announce its name and count as a pick does. A value chosen in the popover SHALL leave the menu and its submenu open again after the swap, with focus on the value, as `htmx-extension` describes, so several values can be chosen in a row; a chip or Reset link SHALL move focus to the new panel. Without script, following it SHALL load the page at that address.

#### Scenario: A filter in a browser
- **WHEN** Priority, then Urgent, is chosen on Backlog in a browser that runs scripts
- **THEN** only the list panel and the header change, the address is `/backlog?priority=urgent`, a history entry is added, the menu and the Priority submenu are open again with focus on Urgent, and Back returns to `/backlog` with its list

### Requirement: Filter chips
In the header's tools row, each filter in effect that came from a parameter or a default filter SHALL show as a chip reading the field's name, "is" and its values by name, "Priority is urgent, high", "Project is Launch", with a remove link, with a touch area at least 24 CSS pixels square and named "Remove {field} filter". The remove link SHALL lead to the view's path without that parameter and with every other parameter kept but `page`, or, for Issues' status default, with `status=all`. A project or person that is deleted SHALL be named with "(deleted)", and an id that does not exist as "Project #{id}" or "Person #{id}". Locked filters SHALL NOT show as chips. When the filters differ from the view's defaults, a Reset link SHALL lead to the view's path without any filter parameter, `q` or `page`, every other parameter kept. Values SHALL be set as text.

#### Scenario: Chips on Backlog
- **WHEN** `/backlog?priority=urgent,high&project=2&q=plan` is requested and project 2 is Launch
- **THEN** chips read "Priority is urgent, high" and "Project is Launch", the first removes to `/backlog?project=2&q=plan`, and a Reset link leads to `/backlog`

#### Scenario: The default chip on Issues
- **WHEN** `/issues` is requested
- **THEN** a chip reads "Status is open, doing, waiting, someday", its remove link leads to `/issues?status=all`, and there is no Reset link

#### Scenario: No locked chips
- **WHEN** `/backlog` and `/someday` are requested with no parameters
- **THEN** neither shows a chip or a Reset link

### Requirement: Filters on Today
Today SHALL accept `person`, the one filter it offers, and no `q`, and list the picks that match it, keeping its Doing and Next split over those picks and never paging; `page` SHALL answer status 400 naming `page`. Its count SHALL be of the picks that match.

#### Scenario: Doing only
- **WHEN** `/today?status=doing` is requested
- **THEN** it answers status 400 naming `status`, since Doing and Next already split the picks

#### Scenario: One person's picks
- **WHEN** two picks wait on Sam, one doing and one open, a third pick does not, and `/today?person=` with Sam's id is requested
- **THEN** the page lists the doing pick under Doing and the open one under Next, and says two match

### Requirement: Filter design examples
The design page SHALL draw the Filter button, the popover and a submenu open in the flow, and chips including a deleted and a missing project, from made-up data, with their values and remove controls drawn without links, so nothing on the design page leads to a real view. A filter experiment SHALL precede adoption, checked in light and dark at desktop width and at 360 CSS pixels.

#### Scenario: Inert examples
- **WHEN** `/design` is requested
- **THEN** it holds the filter popover, a submenu and chips, none of whose values or remove controls is a link
