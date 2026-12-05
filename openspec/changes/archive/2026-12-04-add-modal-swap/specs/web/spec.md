## MODIFIED Requirements

### Requirement: Design page
`GET /design` SHALL show the palette and the parts the pages are built from, grouped by level, each part drawn exactly as the page that uses it draws it, and filled with made-up issues rather than anything in the database. The page SHALL take the whole window, on a background of its own that no part uses, with the colours beside the other tokens and atoms beside molecules when both fit, and organisms across its whole width, and SHALL show each part on the background it sits on in the pages: rows, icons, priorities and project colours on the list's background, bars and displays on a panel's, and whole panels on the frame. It SHALL show:
- **Tokens:** a swatch of each colour role, named, with what the role is for, in the mode the page is shown in; and a sample of each type, spacing, size and border token, drawn with that token, named, with its value and what it is for;
- **Atoms:** each icon, each priority on its own, a display of a date and of a count, and each project colour, named;
- **Molecules:** a panel's bar, with a name alone and with a date and a count; a priority menu, drawn open in the flow with its choices disabled and outside any form; and rows on their own, one for each variation: no priority and nothing else, each priority, waiting with no one named, waiting on someone, owed to someone, a due date, an overdue due date, blocked by another issue, a pick carried over from an earlier day, doing since a time today, doing since an earlier day, a project and labels, a web link and a file link, notes, and a title long enough to wrap across two lines at the page's full width, with ids of one, two and three digits;
- **Organisms:** a Today panel holding made-up picks, a Today panel with picks doing and next, a Today panel with nothing picked, an error panel, a notice and a confirm dialog, each drawn open and not modal so the page stays usable, and a button that loads a made-up confirm dialog from the server into the modal dock and opens it as a modal, so the mechanism can be tried;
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
- **THEN** the response is status 200 with an HTML page holding each icon, each priority, a display of a date and of a count, each project colour, a bar with a name alone and with displays, a priority menu with its five choices and the current one marked, a row for each variation above, a Today panel with picks, a Today panel with picks doing and next, a Today panel saying nothing is picked, an error panel, an open notice, an open confirm dialog with its controls inert and a button that opens one from the server, each on the background it sits on in the pages

#### Scenario: The confirm dialog from the server
- **WHEN** `GET /design/confirm` is requested
- **THEN** the response is status 200 with a `dialog.confirm` alone, not a page, made up, with its confirm button disabled and no form that posts, and the same over any database

#### Scenario: Nothing from the database
- **WHEN** the store cannot be read and `GET /design` is requested
- **THEN** the response is status 200 with the same page
