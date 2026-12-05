## MODIFIED Requirements

### Requirement: Today page
`GET /today` SHALL list every issue picked for today, in the store's order, and SHALL NEVER page: every pick SHALL be listed at once. When any pick is `doing`, the page SHALL list the doing issues first, under the heading Doing, and then the other picks under the heading Next, each in the store's order; Next SHALL have no heading when every pick is doing. With nothing doing, the picks SHALL be listed with neither heading. The page SHALL say how many issues are picked. Across its row and its issue panel each issue SHALL show its id, its priority unless it has none, and its title, and, when they apply, that it is waiting, the names of the people it waits on and is owed to, its due date, its project, its labels, the issues blocking it, and the day it was picked when that day is before today, so an issue carried over says since when. A doing issue SHALL say since when it has been doing: the time, with the date as well when it began before today. That it is waiting, and the people it waits on, SHALL be marked as waiting. A due date before today, and the issues blocking it, SHALL be marked as needing attention. Its project SHALL be shown with the project's colour. Each issue SHALL also show each of its links, as a link to its address opening in a new tab when the link is a web address, and as text otherwise, and its notes as text keeping their line breaks, closed until opened. Its row SHALL show what the properties in effect name, as `view-display` describes, and its panel SHALL show all of it, as `issue-panel` describes. Today SHALL be the server's local date, as a pick's day is. With nothing picked, the page SHALL say so.

#### Scenario: What today holds
- **WHEN** issue 4 is picked, issue 5 is not, and `GET /today` is requested
- **THEN** the page lists issue 4 and not issue 5, and says one issue is picked

#### Scenario: Every pick on one page
- **WHEN** 35 issues are picked and `GET /today` is requested
- **THEN** the page lists all 35

#### Scenario: Carried over
- **WHEN** issue 4 was picked on 2026-10-23, issue 6 on 2026-10-26, and `GET /today` is requested on 2026-10-26
- **THEN** issue 4's panel shows it was picked on `2026-10-23`, and issue 6's shows no day

#### Scenario: Waiting on someone
- **WHEN** issue 4 is picked and waits on `Sam Lee`
- **THEN** its row on the page names `Sam Lee`, marked as waiting

#### Scenario: Blocked
- **WHEN** issue 4 is picked and blocked by open issue 6
- **THEN** its panel shows it is blocked by 6, marked as needing attention

#### Scenario: Overdue
- **WHEN** issue 4 is picked due 2026-10-25, issue 5 is picked due 2026-10-26, and `GET /today` is requested on 2026-10-26
- **THEN** issue 4's due date is marked as needing attention, and issue 5's is not

#### Scenario: Project colour
- **WHEN** issue 4 is picked in project `Launch`, coloured `rose`
- **THEN** its row shows `project Launch` with the `rose` colour

#### Scenario: Links on a row
- **WHEN** issue 4 is picked and linked to `https://github.com/acme/repo/pull/12`
- **THEN** its panel links to that address in a new tab, reading `acme/repo#12`

#### Scenario: File link
- **WHEN** issue 4 is picked and linked to the file `/srv/notes/plan.md`
- **THEN** its panel shows `/srv/notes/plan.md` as text and links nowhere

#### Scenario: Notes on a row
- **WHEN** issue 4 is picked with notes of two lines, and issue 5 is picked with none
- **THEN** issue 4's panel shows its notes on two lines, and issue 5's says it has no notes

#### Scenario: Nothing picked
- **WHEN** no issue is picked and `GET /today` is requested
- **THEN** the response is status 200 and the page says nothing is picked for today

#### Scenario: Doing first
- **WHEN** issues 4 and 5 are picked, issue 5 has been `doing` since 09:12 today, and `GET /today` is requested
- **THEN** the page lists issue 5 under Doing, saying doing since 09:12, and then issue 4 under Next

#### Scenario: Doing since an earlier day
- **WHEN** issue 5 has been `doing` since 2026-10-25 16:10 and `GET /today` is requested on 2026-10-26
- **THEN** issue 5 says doing since 2026-10-25 16:10

#### Scenario: Nothing doing
- **WHEN** issues 4 and 5 are picked, neither is `doing`, and `GET /today` is requested
- **THEN** the page lists both with neither a Doing nor a Next heading

### Requirement: Backlog page
`GET /backlog` SHALL show live open issues that are not snoozed and not picked for Today, in the store's default order. Blocked issues SHALL remain eligible and show their blockers. Waiting, doing, someday, done, dropped and deleted issues SHALL be excluded. Due dates SHALL NOT by themselves add an item to Today or remove it from Backlog. The page SHALL show the matching total and the current page of issues, with an empty state when none match.

Rows and the issue panel SHALL show the same applicable issue details, external links and plain-text notes as Today's. Each row SHALL carry the pick action `pick-actions` describes and no other mutation control. The page SHALL NOT introduce a backlog status or change an issue merely by reading it.

#### Scenario: Backlog membership
- **WHEN** open unpicked, open picked, snoozed open, waiting, doing, someday, closed and deleted issues exist
- **THEN** Backlog includes only live unsnoozed unpicked open issues

#### Scenario: Blocked work remains in Backlog
- **WHEN** an otherwise eligible open issue is blocked by a someday issue
- **THEN** Backlog lists it, and its panel identifies that blocker

### Requirement: Someday page
`GET /someday` SHALL show live issues whose status is someday, in the store's default order, with the matching total and current page. It SHALL use the same row details, links, notes and empty-state behavior as Backlog. Each issue's panel, and its row while Blocks is shown, SHALL additionally identify its direct live `blocks` targets by ID and title, including targets outside the current page or filters. Deleted targets SHALL be omitted. These are relationship details, not a list of issues selected for movement. Reading the page SHALL NOT change dependent issues or offer bulk movement or confirmation controls.

#### Scenario: Possibilities with consequences
- **WHEN** someday issue 4 blocks open issue 7, someday issue 8 and deleted issue 9
- **THEN** the panel for 4, opened from Someday, shows that it blocks 7 and 8, with their titles, and omits 9

#### Scenario: No possibilities
- **WHEN** no live someday issues match
- **THEN** the page shows zero matching issues and an empty-state message
