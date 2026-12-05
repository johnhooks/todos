## ADDED Requirements

### Requirement: Grouping
Backlog's and Someday's Display popover SHALL hold, above the Ordering row, a row labelled "Grouping" with a field button naming the grouping in effect that opens a list nested in the popover, as Ordering's does, of No grouping, Priority, Project, Label, Waiting on, Owed to and Due date, the one in effect marked by `aria-current` and a visible check. Each choice SHALL link to the view with `group` set to its field (`priority`, `project`, `label`, `waiting`, `owed`, `due`) or left out for No grouping, every other parameter kept but `page`, boosted as the ordering links are and leaving the Display popover open after the swap. Today and Issues SHALL offer no Grouping row, and `group` on them, an unknown field and a repeated `group` SHALL answer status 400 with an HTML explanation naming `group`. The view's filter, chip, Reset, ordering, toggle, property and search links SHALL keep `group`; the Display button SHALL carry its mark while a grouping is in effect, and the display's Reset SHALL leave `group` out.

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
| `waiting` | each person it waits on, by name, then No one |
| `owed` | each person it is owed to, by name, then No one |
| `due` | Overdue (before today), Today, This week (the six days after today), Later, No due date |

Waiting on and Owed to SHALL be separate groupings: an issue SHALL be grouped by the people it waits on under one and by the people it is owed to under the other. An issue with several labels, or several people in the grouping's role, SHALL be listed under each of them. Within a group, issues SHALL keep the ordering in effect. Without `group`, Backlog and Someday SHALL page as before.

#### Scenario: By priority
- **WHEN** Backlog holds two urgent issues, one low one and one with no priority, and `/backlog?group=priority` is requested
- **THEN** it shows Urgent with 2, Low with 1 and No priority with 1, in that order, no High or Medium heading, a total of 4 and no paging links

#### Scenario: Every match on one page
- **WHEN** 45 issues are on Backlog and `/backlog?group=project` is requested
- **THEN** all 45 are listed, under their projects, and no paging is offered

#### Scenario: Several labels
- **WHEN** an issue on Someday is labelled review and release, and `/someday?group=label` is requested
- **THEN** it is listed under both release and review, and the total counts it once

#### Scenario: Waiting on and Owed to apart
- **WHEN** an issue on Backlog waits on Sam and is owed to Kim, and `/backlog?group=waiting` and `/backlog?group=owed` are requested
- **THEN** the first lists it under Sam only and the second under Kim only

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
