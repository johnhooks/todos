# issue-panel Specification

## Purpose

An issue's properties in a panel beside its view's list, selected on the page from a row and remembered per view, so rows can stay short while the issue's page, one step away, holds the rest.

## Requirements

### Requirement: The issue panel
Today, Backlog, Someday and Issues SHALL show, unless the panel is hidden, a panel (`aside`, named by its heading) under the view header, on the right of the list panel and level with its top. It SHALL hold the issue selected on the page, as `Selecting an issue` says; on a page load, the view's remembered selection while that issue exists and is not deleted, whether or not it is still in the list; else the list's first issue as the list draws it (on Today, the first under Doing when any is doing); and with the list empty, that there is no issue to show. The row of the issue the panel holds, when it is on the list, SHALL be marked as the selected one. The view's address SHALL NOT name the issue. The panel SHALL hold what a pass through the list needs of its issue, its issue page holding the rest:

- a head with its priority, its status, its id and its title as the panel's heading;
- the actions its row offers: the priority menu, the status menu, pick or unpick where the issue's state allows it, and copy context;
- the day it was picked, beside unpick, when that day is before today;
- its properties, each a label and its value, in this order: Project (in its colour), Labels, Waiting on, Owed to, Due date (marked when before today), Snoozed until, Doing since and its time doing in all, Created, Updated, Closed, Source; a property with no value SHALL say so in muted text ("No project", "No due date", "Not snoozed"). Status, priority and whether it is picked SHALL NOT be repeated among them, as the head and the actions say them;
- its links, a web address opening in a new tab and a file as text;
- its parent, if it has one, and how many of its sub-issues are closed, of how many, when it has any;
- the live issues it blocks and the live issues blocking it, each with its id and title, a blocker marked as needing attention;
- when it has notes or comments, a line naming them ("Notes and 2 comments", "Notes", "1 comment") that links to its issue page, which shows them; none when it has neither;
- an Open link to its issue page.

Its notes, the list of its sub-issues and its comments SHALL NOT be in the panel.

Its parent and each related issue SHALL select that issue, as a row's preview does. Text from the store SHALL be set as text. The panel SHALL be flat: the view's background, a thin line, no shadow and no transition, from the colour roles. Reading the panel SHALL record no history.

#### Scenario: Everything about an issue
- **WHEN** issue 7 is in project Launch, labelled review, waits on Sam Lee, is due 2026-10-25, has a link, two lines of notes, two of three sub-issues closed, is blocked by issue 38 and has one comment, and it is selected on Backlog on 2026-10-26
- **THEN** the panel's heading is issue 7's title, and it shows Launch in its colour, review, Sam Lee marked as waiting, the due date marked as needing attention, the link, "2 of 3" sub-issues closed, blocked by 38 with its title, a line "Notes and 1 comment" linking to `/issues/7`, and an Open link to `/issues/7`; neither the notes, the sub-issues' titles nor the comment are in the panel

#### Scenario: What does not apply
- **WHEN** issue 9 has no project, no due date and no notes, and is selected
- **THEN** the panel says "No project" and "No due date", and holds no line about notes or comments

#### Scenario: Actions in the panel
- **WHEN** an open unpicked issue is selected on Backlog
- **THEN** its panel offers its priority menu, its status menu, pick and copy context, and picking it from the panel acts as picking it from its row does

#### Scenario: The first issue by default
- **WHEN** Backlog lists issue 7 first, it has no remembered selection, and `/backlog` is requested with the panel shown
- **THEN** the panel holds issue 7, issue 7's row is marked as the selected one, and the address names no issue

#### Scenario: An empty list
- **WHEN** no issue is someday, Someday has no remembered selection, and `/someday` is requested with the panel shown
- **THEN** the panel says there is no issue to show

#### Scenario: Back as it was left
- **WHEN** issue 12 was selected on Backlog, then picked so it left Backlog, and `/backlog` is loaded again
- **THEN** the panel holds issue 12, and no row is marked

#### Scenario: A remembered issue that is gone
- **WHEN** issue 12 was selected on Backlog and has since been deleted, and `/backlog` is loaded
- **THEN** the panel holds Backlog's first issue

### Requirement: Hiding the panel
The view header SHALL hold, beside Filter and Display, a toggle that hides the panel while it shows and shows it while it is hidden, named by what it does ("Hide the issue panel", "Show the issue panel") and marked while the panel shows; the panel's Close SHALL hide it as the toggle does. Hidden or shown SHALL be one preference for every view, `panel`, kept as `view-preferences` keeps a view's state, and writing it SHALL record no history. The toggle SHALL be a form posting `state`, `hide` or `show`, and `next`, the view's address, to `POST /panel`, which SHALL save the choice and answer status 303 to `next` as an action does; any other `state` SHALL answer status 400 naming `state`. While hidden, a view loaded as a page SHALL draw no panel; selecting an issue SHALL show its panel and SHALL NOT change the preference, and a list request naming a selected issue SHALL keep its panel shown.

#### Scenario: Hidden on every view
- **WHEN** the panel is hidden from Backlog
- **THEN** Backlog, Today and Issues draw no panel, each header offers to show it, and the history has no new entry

#### Scenario: An issue chosen while hidden
- **WHEN** the panel is hidden and issue 7's preview is chosen on Backlog in a browser that runs scripts
- **THEN** the panel holds issue 7, and the panel is still hidden for a page load of any view

#### Scenario: Close
- **WHEN** the panel holds an issue on `/backlog?priority=high` and its Close is chosen
- **THEN** the panel is hidden and the browser returns to `/backlog?priority=high`

#### Scenario: Bad state
- **WHEN** `POST /panel` is sent with `state=maybe`
- **THEN** it answers status 400 naming `state`

### Requirement: The panel updates in place
With script, a row's preview and the panel's parent and relation links SHALL select their issue without loading a page: choosing one SHALL mark its row as selected at once, before the answer, as `htmx-extension` says, and SHALL replace the panel alone with that issue's, leaving the address, the history, the list panel, its scroll and the header as they were; it SHALL move focus to the new panel's heading and announce the issue's id and title. While the answer is outstanding past a short delay, the panel SHALL dim its contents, without motion, so an answer that comes sooner shows nothing. Every list fragment SHALL carry the panel out of band, on the issue the request names as selected, so a pick, a status or priority change, a filter and an action taken in the panel refresh it with the list; an action taken in the panel SHALL post as the row's does. Without script, a row's preview and the panel's issue links SHALL open the issue page, as a row's title always does.

#### Scenario: Opening in a browser
- **WHEN** a row's preview is chosen on Backlog in a browser that runs scripts
- **THEN** the row is marked at once, the panel then holds that issue, the list keeps its scroll, the address and the history are unchanged, and focus is on the panel's heading

#### Scenario: A change refreshes the panel
- **WHEN** issue 7 is selected on Backlog and its priority is set to urgent from its row
- **THEN** the list and the panel both show it urgent, and the panel still holds issue 7

### Requirement: The panel on a narrow screen
Below the width at which the list and the panel fit side by side, the panel of an issue selected on the page SHALL take the screen's width above the list panel, with Close first; the panel a page load draws (the remembered selection or the list's first issue) SHALL NOT be drawn there, as it would push the list below it, and the header's toggle SHALL NOT be drawn there either, as it would have nothing to hide; a selected issue's panel keeps its Close. At 360 CSS pixels wide nothing in the panel SHALL scroll the page sideways.

#### Scenario: A phone
- **WHEN** Backlog is opened at 360 CSS pixels wide, and then an issue's preview is chosen
- **THEN** the list shows with no panel above it and no panel toggle in the header, and then the chosen issue's panel fills the width above the list with Close first, and no part of the page scrolls sideways

### Requirement: Issue panel design examples
The design page SHALL draw an issue panel from made-up data with every section filled, and one with nothing but its title and status, all without links or forms. An issue panel experiment SHALL precede adoption, checked in light and dark at desktop width and at 360 CSS pixels.

#### Scenario: Inert panel
- **WHEN** `/design` is requested
- **THEN** it holds a full issue panel and an empty one, and neither holds a link or a form

### Requirement: Selecting an issue
Each row's title SHALL be a link to the issue's page, `/issues/{id}`, opening it with or without script. Each row's preview, a small eye icon named "Preview issue {id}" between its status and its title, SHALL also link to the issue's page, and with script SHALL select the issue instead: it SHALL request `GET /issues/{id}/panel`, which SHALL answer that issue's panel alone, not a page, with status 200 and the content type pages have, followed by the status region's text; an issue that does not exist, or is deleted, SHALL answer a panel saying so; a malformed id SHALL answer status 400 naming the id. A request from a view's page SHALL name the selected issue in the header `Todos-Issue`, a positive issue id; a view's page or list fragment SHALL draw the panel on that issue and mark its row, and SHALL ignore the header when it is malformed. Selecting an issue on a view's page SHALL save it as that view's remembered selection, a preference keyed by the view's path, recording no history; only a panel request htmx made from a view's page with `Todos-View-Choice: true` SHALL save it, and the view's address SHALL never hold it. A view's page SHALL NOT read an `issue` parameter: `issue` SHALL be refused as an unsupported parameter, as any parameter a view does not read is.

#### Scenario: A row's title
- **WHEN** `/backlog?priority=high&page=2` is requested
- **THEN** issue 7's title links to `/issues/7` and selects nothing, its preview links to `/issues/7` and selects it, and no link the page draws names an issue as a parameter

#### Scenario: The panel's route
- **WHEN** `GET /issues/7/panel` is requested with `HX-Request: true`
- **THEN** it answers issue 7's panel alone with status 200, followed by the status region's text naming issue 7 and its title

#### Scenario: An issue that is not there
- **WHEN** `GET /issues/999/panel` is requested and no issue 999 exists, and `GET /issues/abc/panel` is requested
- **THEN** the first answers a panel saying issue 999 was not found, with status 200, and the second answers status 400 naming the id

#### Scenario: Kept across a list request
- **WHEN** `/backlog?priority=high` is requested with `HX-Request: true` and `Todos-Issue: 7`
- **THEN** the list fragment carries issue 7's panel out of band and marks issue 7's row

#### Scenario: Remembered for the view
- **WHEN** issue 7's panel is requested from Backlog's page with `HX-Request: true` and `Todos-View-Choice: true`, and `/backlog` is then loaded
- **THEN** Backlog's remembered selection is issue 7, the page's panel holds issue 7, and Today's remembered selection is unchanged

#### Scenario: Not remembered from elsewhere
- **WHEN** `GET /issues/7/panel` is requested without `Todos-View-Choice`
- **THEN** no view's remembered selection changes

#### Scenario: The old parameter
- **WHEN** `/backlog?issue=7` is requested
- **THEN** it answers status 400 naming `issue`
