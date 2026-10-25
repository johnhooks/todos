## MODIFIED Requirements

### Requirement: Today page
`GET /today` SHALL list every issue picked for today, in the store's order, and SHALL NEVER page: every pick SHALL be listed at once. When any pick is `doing`, the page SHALL list the doing issues first, under the heading Doing, and then the other picks under the heading Next, each in the store's order; Next SHALL have no heading when every pick is doing. With nothing doing, the picks SHALL be listed with neither heading. The page SHALL say how many issues are picked. Each issue SHALL show its id, its priority unless it has none, and its title, and, when they apply, that it is waiting, the names of the people it waits on and is owed to, its due date, its project, its labels, the issues blocking it, and the day it was picked when that day is before today, so an issue carried over says since when. A doing issue SHALL say since when it has been doing: the time, with the date as well when it began before today. That it is waiting, and the people it waits on, SHALL be marked as waiting. A due date before today, and the issues blocking it, SHALL be marked as needing attention. Its project SHALL be shown with the project's colour. Each issue SHALL also show each of its links, as a link to its address opening in a new tab when the link is a web address, and as text otherwise, and its notes as text keeping their line breaks, closed until opened. Today SHALL be the server's local date, as a pick's day is. With nothing picked, the page SHALL say so.

#### Scenario: What today holds
- **WHEN** issue 4 is picked, issue 5 is not, and `GET /today` is requested
- **THEN** the page lists issue 4 and not issue 5, and says one issue is picked

#### Scenario: Every pick on one page
- **WHEN** 35 issues are picked and `GET /today` is requested
- **THEN** the page lists all 35

#### Scenario: Carried over
- **WHEN** issue 4 was picked on 2026-10-23, issue 6 on 2026-10-26, and `GET /today` is requested on 2026-10-26
- **THEN** issue 4 shows it was picked on `2026-10-23`, and issue 6 shows no day

#### Scenario: Waiting on someone
- **WHEN** issue 4 is picked and waits on `Sam Lee`
- **THEN** its row on the page names `Sam Lee`, marked as waiting

#### Scenario: Blocked
- **WHEN** issue 4 is picked and blocked by open issue 6
- **THEN** its row shows it is blocked by 6, marked as needing attention

#### Scenario: Overdue
- **WHEN** issue 4 is picked due 2026-10-25, issue 5 is picked due 2026-10-26, and `GET /today` is requested on 2026-10-26
- **THEN** issue 4's due date is marked as needing attention, and issue 5's is not

#### Scenario: Project colour
- **WHEN** issue 4 is picked in project `Launch`, coloured `rose`
- **THEN** its row shows `project Launch` with the `rose` colour

#### Scenario: Links on a row
- **WHEN** issue 4 is picked and linked to `https://github.com/acme/repo/pull/12`
- **THEN** its row links to that address in a new tab, reading `acme/repo#12`

#### Scenario: File link
- **WHEN** issue 4 is picked and linked to the file `/srv/notes/plan.md`
- **THEN** its row shows `/srv/notes/plan.md` as text and links nowhere

#### Scenario: Notes on a row
- **WHEN** issue 4 is picked with notes of two lines, and issue 5 is picked with none
- **THEN** issue 4's row holds its notes closed until opened, on two lines, and issue 5's row has no notes to open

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

### Requirement: Design page
`GET /design` SHALL show the palette and the parts the pages are built from, grouped by level, each part drawn exactly as the page that uses it draws it, and filled with made-up issues rather than anything in the database. The page SHALL take the whole window, on a background of its own that no part uses, with the colours beside the other tokens and atoms beside molecules when both fit, and organisms across its whole width, and SHALL show each part on the background it sits on in the pages: rows, icons, priorities and project colours on the list's background, bars and displays on a panel's, and whole panels on the frame. It SHALL show:
- **Tokens:** a swatch of each colour role, named, with what the role is for, in the mode the page is shown in; and a sample of each type, spacing, size and border token, drawn with that token, named, with its value and what it is for;
- **Atoms:** each icon, each priority on its own, a display of a date and of a count, and each project colour, named;
- **Molecules:** a panel's bar, with a name alone and with a date and a count; and rows on their own, one for each variation: no priority and nothing else, each priority, waiting with no one named, waiting on someone, owed to someone, a due date, an overdue due date, blocked by another issue, a pick carried over from an earlier day, doing since a time today, doing since an earlier day, a project and labels, a web link and a file link, notes, and a title long enough to wrap across two lines at the page's full width, with ids of one, two and three digits;
- **Organisms:** a Today panel holding made-up picks, a Today panel with picks doing and next, a Today panel with nothing picked, and an error panel;
- **Experiments:** a link to each experiment, by its title, or a note that there are none yet.

The page SHALL read nothing from the database and change nothing, so it shows the same over any database. It SHALL be served whenever the pages are.

#### Scenario: Every colour
- **WHEN** `GET /design` is requested
- **THEN** the page holds a swatch for every colour role the stylesheet defines, each filled with that role

#### Scenario: Every token
- **WHEN** `GET /design` is requested
- **THEN** the page holds a sample for every type, spacing, size and border token the stylesheet defines, drawn with that token and showing the value the stylesheet gives it

#### Scenario: Every state on one page
- **WHEN** `GET /design` is requested
- **THEN** the response is status 200 with an HTML page holding each icon, each priority, a display of a date and of a count, each project colour, a bar with a name alone and with displays, a row for each variation above, a Today panel with picks, a Today panel with picks doing and next, a Today panel saying nothing is picked, and an error panel, each on the background it sits on in the pages

#### Scenario: Nothing from the database
- **WHEN** the store cannot be read and `GET /design` is requested
- **THEN** the response is status 200 with the same page
