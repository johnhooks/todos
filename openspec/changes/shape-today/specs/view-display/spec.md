## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: Display properties
The Display popover on Backlog, Someday and Issues SHALL hold, after the Ordering row, a section labelled "Display properties" with one chip per property the view offers, in the order of the table below, each named by its property. A chip SHALL show whether its property is shown by its edge, solid when shown and dashed when not, and by its name, which says so ("Labels, shown", "Created, hidden"), not by colour alone, and SHALL be a link to the view with the property turned on or off, as `Properties in the URL` describes. Each chip SHALL be at least a control high with a touch area at least 24 CSS pixels square.

| Property | Word | What a row shows | Shown by default |
|---|---|---|---|
| ID | `id` | the issue's id | every view |
| Status | `status` | the status glyph and its menu | every view |
| Priority | `priority` | the priority glyph and its menu | every view |
| Due date | `due` | its due date, marked when before today | every view |
| Waiting on | `waiting` | that it is waiting, and who it waits on | every view |
| Owed to | `owed` | who it is owed to | every view |
| Picked | `picked` | the day it was picked, when before today | every view |
| Doing since | `doing` | since when it has been doing | every view |
| Project | `project` | its project, in the project's colour | every view |
| Labels | `labels` | its labels | every view |
| Blocked by | `blockers` | the issues blocking it, marked | every view |
| Blocks | `blocks` | the live issues it blocks, with their titles, marked | Someday |
| Links | `links` | its links | every view |
| Notes | `notes` | its notes, closed until opened | every view |
| Sub-issues | `subissues` | how many of its live sub-issues are closed, of how many, when it has any | none |
| Comments | `comments` | how many live comments it has, when it has any | none |
| Snoozed until | `snoozed` | the day its snooze ends, when it is snoozed | none |
| Created | `created` | the day it was added | none |
| Updated | `updated` | the day it last changed | none |
| Closed | `closed` | the day it was closed, when it is done or dropped; offered on Issues only | none |
| Source | `source` | where it was captured, as text | none |

A row SHALL always show its title and its actions, and SHALL show each property in effect, and no other: its id and glyphs where rows show them now, and its details in one line, those rows show now in their present order and the others after them in the order of the table. With a view's default properties every row SHALL be drawn exactly as before this change. Today offers no Display properties and its rows SHALL always show its default properties.

#### Scenario: A property turned off
- **WHEN** `/backlog` is requested with every default property but Due date
- **THEN** no row shows a due date and its chip is named "Due date, hidden"

#### Scenario: A property turned on
- **WHEN** Issues is requested with Created and Sub-issues added to its default properties, and an issue added on 2026-11-02 has two of its three sub-issues closed
- **THEN** its row on Issues shows "sub-issues 2/3" and "created 2026-11-02"

#### Scenario: Defaults draw rows as before
- **WHEN** a view is requested with no `props`
- **THEN** each row is drawn as it was before this change, and the chips for Created, Updated, Closed, Source, Snoozed until, Sub-issues and Comments say they are hidden

#### Scenario: Closed only on Issues
- **WHEN** Backlog and Issues are requested
- **THEN** Issues offers a Closed chip and Backlog does not

### Requirement: Properties in the URL
Backlog's, Someday's and Issues' pages SHALL accept `props`, at most once: the words of the properties to show, comma-separated, each a property the view offers and each at most once, or `none` to show none. Without `props` a view SHALL show its default properties. A chip SHALL link to the view with its property added to or taken out of the properties in effect, every other parameter kept but `page`, and `props` left out when the result is the view's defaults. An unknown or repeated word, a property the view does not offer, `none` beside a word, a repeated `props` and `props` on Today SHALL answer status 400 with an HTML explanation naming `props`. The view's filter, chip, Reset, ordering, toggle, search and paging links SHALL keep `props`. The Display button SHALL carry its mark while the properties differ from the view's defaults.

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
