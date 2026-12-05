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

### Requirement: Display properties
The Display popover SHALL hold, after the Ordering row, a section labelled "Display properties" with one chip per property the view offers, in the order of the table below, each named by its property. A chip SHALL show whether its property is shown by its edge, solid when shown and dashed when not, and by its name, which says so ("Labels, shown", "Created, hidden"), not by colour alone, and SHALL be a link to the view with the property turned on or off, as `Properties in the URL` describes. Each chip SHALL be at least a control high with a touch area at least 24 CSS pixels square.

| Property | Word | What a row shows | Shown by default |
|---|---|---|---|
| ID | `id` | the issue's id | every view |
| Status | `status` | the status glyph and its menu | every view |
| Priority | `priority` | the priority glyph and its menu | every view |
| Due date | `due` | its due date, marked when before today | every view |
| Waiting on | `waiting` | that it is waiting, and who it waits on | every view |
| Owed to | `owed` | who it is owed to | none |
| Picked | `picked` | the day it was picked, when before today | none |
| Doing since | `doing` | since when it has been doing | Today |
| Project | `project` | its project, in the project's colour | every view |
| Labels | `labels` | its labels | none |
| Blocked by | `blockers` | the issues blocking it, marked | none |
| Blocks | `blocks` | the live issues it blocks, with their titles, marked | none |
| Links | `links` | its links | none |
| Notes | `notes` | its notes, closed until opened | none |
| Sub-issues | `subissues` | how many of its live sub-issues are closed, of how many, when it has any | none |
| Comments | `comments` | how many live comments it has, when it has any | none |
| Snoozed until | `snoozed` | the day its snooze ends, when it is snoozed | none |
| Created | `created` | the day it was added | none |
| Updated | `updated` | the day it last changed | none |
| Closed | `closed` | the day it was closed, when it is done or dropped; offered on Issues only | none |
| Source | `source` | where it was captured, as text | none |

A row SHALL always show its title and its actions, and SHALL show each property in effect, and no other: its id and glyphs where rows show them now, and its details in one line, those rows show now in their present order and the others after them in the order of the table. A view's default properties SHALL be those the table shows by default on it: ID, Status, Priority, Due date, Waiting on and Project on every view, and Doing since on Today as well; everything about an issue SHALL be shown in its issue panel, as `issue-panel` describes, whatever its row shows.

#### Scenario: A property turned off
- **WHEN** `/backlog` is requested with every default property but Due date
- **THEN** no row shows a due date and its chip is named "Due date, hidden"

#### Scenario: A property turned on
- **WHEN** Issues is requested with Created and Sub-issues added to its default properties, and an issue added on 2026-11-02 has two of its three sub-issues closed
- **THEN** its row on Issues shows "sub-issues 2/3" and "created 2026-11-02"

#### Scenario: Slimmer defaults
- **WHEN** a view is requested with no `props`
- **THEN** each row shows only its id, status, priority, due date, who it waits on and its project, with Doing since on Today as well; the chips for Owed to, Picked, Labels, Blocked by, Blocks, Links, Notes, Created, Updated, Closed, Source, Snoozed until, Sub-issues and Comments say they are hidden

#### Scenario: Defaults draw rows as before
- **WHEN** Backlog is requested with `props` naming the defaults it had before this change (`id,status,priority,due,waiting,owed,picked,doing,project,labels,blockers,links,notes`)
- **THEN** each row is drawn as Backlog drew it before this change

#### Scenario: Closed only on Issues
- **WHEN** Backlog and Issues are requested
- **THEN** Issues offers a Closed chip and Backlog does not

### Requirement: Properties in the URL
A view's page SHALL accept `props`, at most once: the words of the properties to show, comma-separated, each a property the view offers and each at most once, or `none` to show none. Without `props` a view SHALL show its default properties. A chip SHALL link to the view with its property added to or taken out of the properties in effect, every other parameter kept but `page`, and `props` left out when the result is the view's defaults. An unknown or repeated word, a property the view does not offer, `none` beside a word, and a repeated `props` SHALL answer status 400 with an HTML explanation naming `props`. The view's filter, chip, Reset, ordering, toggle, search and paging links SHALL keep `props`. The Display button SHALL carry its mark while the properties differ from the view's defaults.

Each chip link SHALL be boosted as the ordering links are: with script, following it SHALL replace the list panel and the header, put its address in the address bar and the browser's history, and leave the Display popover open with focus on the chip, as `htmx-extension` describes. Without script, it SHALL load the page at that address.

#### Scenario: A chip's link
- **WHEN** `/backlog?priority=high&page=2` is requested
- **THEN** the Labels chip says it is shown and links to `/backlog?priority=high&props=` followed by every default word but `labels`, and the Created chip links to `/backlog?priority=high&props=` followed by every default word and `created`

#### Scenario: Back to the defaults
- **WHEN** `/backlog?props=` with every default word but `labels` is requested
- **THEN** the Labels chip links to `/backlog`

#### Scenario: Bad properties
- **WHEN** a view is requested with `props=size`, `props=due,due`, `props=none,due`, and `/backlog?props=closed`
- **THEN** each answers status 400 naming `props`

#### Scenario: A chip in a browser
- **WHEN** Display, then the Labels chip, is chosen on Backlog in a browser that runs scripts
- **THEN** only the list panel and the header change, the address carries `props`, a history entry is added, no row shows labels, and the Display popover is open again with focus on the Labels chip

### Requirement: Show sub-issues and Show snoozed
The Display popover SHALL hold, between the Ordering row and Display properties, a row labelled "Show sub-issues" and a row labelled "Show snoozed" on Backlog, Someday and Issues, and neither on Today, each with a switch on its right. A switch SHALL show its state by the position of its knob and by its name, which says the state ("Show snoozed: off"), not by colour alone, and SHALL be a link, boosted as the ordering links are, to the view with the toggle's parameter set to the other state, every other parameter kept but `page`, and the parameter left out when the other state is the view's default.

| Toggle | Parameter | Off lists | Default |
|---|---|---|---|
| Show sub-issues | `subissues=show` or `subissues=hide` | only issues without a parent | on, Backlog, Someday and Issues |
| Show snoozed | `snoozed=show` or `snoozed=hide` | only issues not snoozed | off on Backlog and Someday, on on Issues |

Each parameter SHALL be accepted at most once on the views that offer it; another value, a repeat, and `subissues` or `snoozed` on Today SHALL answer status 400 with an HTML explanation naming the parameter. The view's filter, chip, Reset, ordering, property, search and paging links SHALL keep them. The Display button SHALL carry its mark while a toggle, the ordering or the properties differ from the view's defaults.

#### Scenario: Top-level work only
- **WHEN** an open issue and its open sub-issue are on Backlog and `/backlog?subissues=hide` is requested
- **THEN** only the parent is listed, and the Show sub-issues switch is off and links to `/backlog`

#### Scenario: Snoozed on Backlog
- **WHEN** an open issue is snoozed until a later day and `/backlog?snoozed=show` is requested
- **THEN** it is listed, and without the parameter it is not

#### Scenario: Snoozed hidden on Issues
- **WHEN** a snoozed open issue exists and `/issues?snoozed=hide` is requested
- **THEN** it is not listed, and the Show snoozed switch is off and links to `/issues`

#### Scenario: Bad toggle
- **WHEN** `/backlog?subissues=maybe`, `/backlog?snoozed=show&snoozed=hide` `/today?snoozed=show` and `/today?subissues=hide` are requested
- **THEN** each answers status 400 naming its parameter

#### Scenario: Links keep a toggle
- **WHEN** `/backlog?subissues=hide&priority=high` is requested
- **THEN** its filter, chip, Reset and ordering links carry `subissues=hide`, and the Display button carries its mark

### Requirement: Reset display
While the ordering, a toggle or the properties differ from the view's defaults, the Display popover SHALL end with a Reset link leading to the view's path with `order`, `dir`, `subissues`, `snoozed`, `props` and `page` left out and every filter and `q` kept, as the filters' Reset keeps the display. The link SHALL be boosted as the ordering links are, leaving the Display popover open after the swap. While the display is the view's default, there SHALL be no Reset in the popover.

#### Scenario: Back to the default display
- **WHEN** `/backlog?dir=desc&order=due&page=2&priority=high&props=id,due&subissues=hide` is requested
- **THEN** the Display popover ends with a Reset link to `/backlog?priority=high`

#### Scenario: Nothing to reset
- **WHEN** `/backlog?priority=high` is requested
- **THEN** the Display popover holds no Reset link

### Requirement: Display properties design example
The design page's Display example SHALL draw the toggles and the Display properties section with their chips and switches drawn without links, so nothing on the design page leads to a real view.

#### Scenario: Inert properties example
- **WHEN** `/design` is requested
- **THEN** its Display example holds the Display properties chips and both switches, and none of them is a link

### Requirement: Done and dropped on Today
Today SHALL show, after its picks, a fold (`details`) holding every live issue whose status is done or dropped and that was closed today, by the server's day, whether or not it was picked, most recently closed first, narrowed by a person filter in effect. Its summary SHALL read "Done and dropped" and how many it holds, and it SHALL be folded when the page is drawn. Each of its rows SHALL show only the issue's status glyph, without its menu, its id and its title, with no details, links, notes or actions, so it reads as a reference of what was wrapped up. The fold SHALL be left out when nothing closed today, and its issues SHALL NOT be counted in Today's "N picked". Opening and closing the fold SHALL need no script; with script, an opened fold SHALL stay open across a swap, as `htmx-extension` describes.

#### Scenario: Wrapped up today
- **WHEN** two issues are picked, a picked issue was marked done today, an issue never picked was dropped today and one was done yesterday, and `/today` is requested
- **THEN** the picks are listed as before with "2 picked", and below them a folded "Done and dropped, 2" holds the two closed today, picked or not, the latest first, each with its glyph, id and title and nothing else

#### Scenario: Nothing wrapped up
- **WHEN** nothing was closed today and `/today` is requested
- **THEN** there is no Done and dropped fold

#### Scenario: One person's wrap-up
- **WHEN** two issues closed today, one waiting on Sam, and `/today?person=` with Sam's id is requested
- **THEN** the fold holds only Sam's

### Requirement: Grouping
Backlog's and Someday's Display popover SHALL hold, above the Ordering row, a row labelled "Grouping" with a field button naming the grouping in effect that opens a list nested in the popover, as Ordering's does, of No grouping, Priority, Project, Label, Owed to and Due date, the one in effect marked by `aria-current` and a visible check. Each choice SHALL link to the view with `group` set to its field (`priority`, `project`, `label`, `owed`, `due`) or left out for No grouping, every other parameter kept but `page`, boosted as the ordering links are and leaving the Display popover open after the swap. Today and Issues SHALL offer no Grouping row, and `group` on them, an unknown field and a repeated `group` SHALL answer status 400 with an HTML explanation naming `group`. The view's filter, chip, Reset, ordering, toggle, property and search links SHALL keep `group`; the Display button SHALL carry its mark while a grouping is in effect, and the display's Reset SHALL leave `group` out.

#### Scenario: Grouping choices
- **WHEN** `/backlog?priority=high&page=2` is requested
- **THEN** Grouping names No grouping, which is marked, and Project links to `/backlog?group=project&priority=high`

#### Scenario: Not on Issues or Today
- **WHEN** `/issues?group=priority`, `/today?group=project` and `/backlog?group=size` are requested
- **THEN** each answers status 400 naming `group`, and neither Issues nor Today shows a Grouping row

### Requirement: Grouped lists
A view with a grouping SHALL list every issue that matches it, in groups, each under a heading with the group's name and how many issues it holds, and SHALL NOT page: it SHALL offer no paging, and `page` beside `group` SHALL answer status 400 naming `page`. The total SHALL count each matching issue once. Groups SHALL come in this order, and a group with no issue SHALL be left out:

| `group` | Groups, in order |
|---|---|
| `priority` | Urgent, High, Medium, Low, No priority |
| `project` | each project by name, then No project |
| `label` | each label by name, then No label |
| `owed` | each person it is owed to, by name, then No one |
| `due` | Overdue (before today), Today, This week (the six days after today), Later, No due date |

There SHALL be no Waiting on grouping, as no view that groups lists a waiting issue, and only a waiting issue waits on anyone. An issue with several labels, or owed to several people, SHALL be listed under each of them. Within a group, issues SHALL keep the ordering in effect. Without `group`, Backlog and Someday SHALL page as before.

#### Scenario: By priority
- **WHEN** Backlog holds two urgent issues, one low one and one with no priority, and `/backlog?group=priority` is requested
- **THEN** it shows Urgent with 2, Low with 1 and No priority with 1, in that order, no High or Medium heading, a total of 4 and no paging links

#### Scenario: Every match on one page
- **WHEN** 45 issues are on Backlog and `/backlog?group=project` is requested
- **THEN** all 45 are listed, under their projects, and no paging is offered

#### Scenario: Several labels
- **WHEN** an issue on Someday is labelled review and release, and `/someday?group=label` is requested
- **THEN** it is listed under both release and review, and the total counts it once

#### Scenario: Owed to
- **WHEN** an issue on Backlog is owed to Sam and Kim, another is owed to no one, and `/backlog?group=owed` is requested, and then `/backlog?group=waiting`
- **THEN** the first lists the issue under Kim and under Sam, then the other under No one, and the second answers status 400 naming `group`

#### Scenario: Due buckets
- **WHEN** the day is 2026-10-26 and Backlog holds issues due 2026-10-20, 2026-10-26, 2026-10-30, 2026-11-15 and none, and `/backlog?group=due` is requested
- **THEN** they are listed under Overdue, Today, This week, Later and No due date, one in each

#### Scenario: No paging when grouped
- **WHEN** `/backlog?group=priority&page=2` is requested
- **THEN** it answers status 400 naming `page`

### Requirement: Grouping design examples
The design page SHALL draw a grouped Backlog panel from made-up data, and the Display example SHALL draw the Grouping row, both without links.

#### Scenario: Inert grouping examples
- **WHEN** `/design` is requested
- **THEN** it holds a grouped panel with group headings and a Grouping row, none of whose choices is a link
