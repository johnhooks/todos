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
