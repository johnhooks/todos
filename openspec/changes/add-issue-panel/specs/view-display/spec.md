## MODIFIED Requirements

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
