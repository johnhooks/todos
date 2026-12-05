# issue-panel Specification

## Purpose

Everything about one issue in a panel beside its view's list, opened from a row and carried in the view's address, so rows can stay short while nothing about an issue is out of reach.

## Requirements

### Requirement: The issue panel
Today, Backlog, Someday and Issues SHALL show, unless the panel is hidden, a panel (`aside`, named by its heading) under the view header, on the right of the list panel and level with its top. It SHALL hold the issue the address names; with none named, the list's first issue as the list draws it (on Today, the first under Doing when any is doing), that row marked as the opened one; and with the list empty, that there is no issue to show. It SHALL hold its issue whole:

- a head with its priority, its status, its id and its title as the panel's heading;
- the actions its row offers: the priority menu, the status menu, pick or unpick where the issue's state allows it, and copy context;
- the day it was picked, beside unpick, when that day is before today;
- its properties, each a label and its value, in this order: Project (in its colour), Labels, Waiting on, Owed to, Due date (marked when before today), Snoozed until, Doing since and its time doing in all, Created, Updated, Closed, Source; a property with no value SHALL say so in muted text ("No project", "No due date", "Not snoozed"). Status, priority and whether it is picked SHALL NOT be repeated among them, as the head and the actions say them;
- its links, a web address opening in a new tab and a file as text;
- its notes in full, keeping their line breaks, or that it has none;
- its parent, if it has one, and its sub-issues with how many of them are closed;
- the live issues it blocks and the live issues blocking it, each with its id and title, a blocker marked as needing attention;
- its comments, oldest first, each with when it was written.

Each parent, sub-issue and related issue SHALL be a link opening that issue in the panel. Text from the store SHALL be set as text. The panel SHALL be flat: the view's background, a thin line, no shadow and no transition, from the colour roles. Reading the panel SHALL record no history.

#### Scenario: Everything about an issue
- **WHEN** issue 7 is in project Launch, labelled review, waits on Sam Lee, is due 2026-10-25, has a link, two lines of notes, two of three sub-issues closed, is blocked by issue 38 and has one comment, and `/backlog?issue=7` is requested on 2026-10-26
- **THEN** the panel's heading is issue 7's title, and it shows Launch in its colour, review, Sam Lee marked as waiting, the due date marked as needing attention, the link, both lines of notes, "2 of 3" with the three sub-issues, blocked by 38 with its title, and the comment

#### Scenario: What does not apply
- **WHEN** issue 9 has no project, no due date and no notes, and is opened
- **THEN** the panel says "No project", "No due date" and that it has no notes

#### Scenario: Actions in the panel
- **WHEN** an open unpicked issue is opened from Backlog
- **THEN** its panel offers its priority menu, its status menu, pick and copy context, and picking it from the panel acts as picking it from its row does

#### Scenario: The first issue by default
- **WHEN** Backlog lists issue 7 first and `/backlog` is requested with the panel shown
- **THEN** the panel holds issue 7, issue 7's row is marked as the opened one, and the address names no issue

#### Scenario: An empty list
- **WHEN** no issue is someday and `/someday` is requested with the panel shown
- **THEN** the panel says there is no issue to show

### Requirement: Choosing an issue
A view's page SHALL accept `issue`, at most once, a positive issue id; a malformed or repeated `issue` SHALL answer status 400 naming `issue`. With `issue`, the page SHALL show that issue's panel, whether or not the issue is in the view's list and whether or not the panel is hidden; an issue that does not exist, or is deleted, SHALL show a panel saying so, and the list as it is, with status 200. Each row's title SHALL be a link to the view with `issue` set to its id and every other parameter kept, `page` included. Every link the view draws (filter, chip, Reset, ordering, toggle, property, search and paging links, and an action's return) SHALL keep `issue`. A view's saved preference SHALL NOT hold `issue`.

#### Scenario: A row opens its issue
- **WHEN** `/backlog?priority=high&page=2` is requested
- **THEN** issue 7's title links to `/backlog?issue=7&page=2&priority=high`

#### Scenario: Links keep the issue
- **WHEN** `/backlog?issue=7&priority=high` is requested
- **THEN** the filter, display and search links keep `issue=7`

#### Scenario: An issue that is not there
- **WHEN** `/today?issue=999` is requested and no issue 999 exists
- **THEN** the page lists Today's picks with status 200 and the panel says issue 999 was not found

#### Scenario: Bad issue
- **WHEN** `/backlog?issue=abc` and `/backlog?issue=7&issue=8` are requested
- **THEN** each answers status 400 naming `issue`

### Requirement: Hiding the panel
The view header SHALL hold, beside Filter and Display, a toggle that hides the panel while it shows and shows it while it is hidden, named by what it does ("Hide the issue panel", "Show the issue panel") and marked while the panel shows; the panel's Close SHALL hide it as the toggle does. Hidden or shown SHALL be one preference for every view, `panel`, kept as `view-preferences` keeps a view's state, and writing it SHALL record no history. The toggle SHALL be a form posting `state`, `hide` or `show`, and `next`, the view's address, to `POST /panel`, which SHALL save the choice and answer status 303 to `next` as an action does; any other `state` SHALL answer status 400 naming `state`. Hiding SHALL return to the view without `issue`, since an issue the address names is shown even while the panel is hidden, and with script SHALL put that address in the address bar. While hidden, a view SHALL draw the panel only for an issue its address names, and choosing one SHALL NOT change the preference.

#### Scenario: Hidden on every view
- **WHEN** the panel is hidden from Backlog
- **THEN** Backlog, Today and Issues draw no panel, each header offers to show it, and the history has no new entry

#### Scenario: An issue chosen while hidden
- **WHEN** the panel is hidden and `/backlog?issue=7` is requested
- **THEN** the panel holds issue 7, and the panel is still hidden for the other views

#### Scenario: Close
- **WHEN** `/backlog?issue=7&priority=high` is requested and its Close is chosen
- **THEN** the panel is hidden and the browser returns to `/backlog?priority=high`

#### Scenario: Bad state
- **WHEN** `POST /panel` is sent with `state=maybe`
- **THEN** it answers status 400 naming `state`

### Requirement: The panel updates in place
With script, a row's title link and the panel's own issue links SHALL be boosted: following one SHALL replace the panel and refresh the list panel and the header in place, without moving focus to them or the page's scroll, so their links, the actions' return and the opened row's mark name the issue now opened; it SHALL put the link's address in the address bar and the browser's history, move focus to the new panel's heading and announce the issue's id and title. A request htmx made for the panel SHALL be answered with the panel, then the list panel and the header out of band as the page draws them, with the status and content type the full page has. Every list fragment answered while an issue is opened SHALL carry the panel out of band as well, so a pick, a status or priority change and a filter refresh it with the list; an action taken in the panel SHALL post as the row's does and refresh both. Without script, each link SHALL load the page at its address.

#### Scenario: Opening in a browser
- **WHEN** a row's title is chosen on Backlog in a browser that runs scripts
- **THEN** the panel holds that issue, the list keeps its scroll with the chosen row marked, the address gains `issue`, a history entry is added, focus is on the panel's heading, and Back returns the panel to the issue before

#### Scenario: A change refreshes the panel
- **WHEN** issue 7 is opened on Backlog and its priority is set to urgent from its row
- **THEN** the list and the panel both show it urgent

### Requirement: The panel on a narrow screen
Below the width at which the list and the panel fit side by side, the panel of an issue the address names SHALL take the screen's width above the list panel, with Close first; the panel of the list's first issue, shown because the address names none, SHALL NOT be drawn there, as it would push the list below it, and the header's toggle SHALL NOT be drawn there either, as it would have nothing to hide; a chosen issue's panel keeps its Close. At 360 CSS pixels wide nothing in the panel SHALL scroll the page sideways.

#### Scenario: A phone
- **WHEN** Backlog is opened at 360 CSS pixels wide, and then an issue is chosen
- **THEN** the list shows with no panel above it and no panel toggle in the header, and then the chosen issue's panel fills the width above the list with Close first, and no part of the page scrolls sideways

### Requirement: Issue panel design examples
The design page SHALL draw an issue panel from made-up data with every section filled, and one with nothing but its title and status, all without links or forms. An issue panel experiment SHALL precede adoption, checked in light and dark at desktop width and at 360 CSS pixels.

#### Scenario: Inert panel
- **WHEN** `/design` is requested
- **THEN** it holds a full issue panel and an empty one, and neither holds a link or a form
