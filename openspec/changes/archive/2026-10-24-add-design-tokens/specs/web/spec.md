## MODIFIED Requirements

### Requirement: Design page
`GET /design` SHALL show the palette and the parts the pages are built from, grouped by level, each part drawn exactly as the page that uses it draws it, and filled with made-up issues rather than anything in the database. The page SHALL take the whole window, on a background of its own that no part uses, with the colours beside the other tokens and atoms beside molecules when both fit, and organisms across its whole width, and SHALL show each part on the background it sits on in the pages: rows, icons, priorities and project colours on the list's background, bars and displays on a panel's, and whole panels on the frame. It SHALL show:
- **Tokens:** a swatch of each colour role, named, with what the role is for, in the mode the page is shown in; and a sample of each type, spacing, size and border token, drawn with that token, named, with its value and what it is for;
- **Atoms:** each icon, each priority on its own, a display of a date and of a count, and each project colour, named;
- **Molecules:** a panel's bar, with a name alone and with a date and a count; and rows on their own, one for each variation: no priority and nothing else, each priority, waiting with no one named, waiting on someone, owed to someone, a due date, an overdue due date, blocked by another issue, a pick carried over from an earlier day, a project and labels, a web link and a file link, notes, and a title long enough to wrap across two lines at the page's full width, with ids of one, two and three digits;
- **Organisms:** a Today panel holding made-up picks, a Today panel with nothing picked, and an error panel;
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
- **THEN** the response is status 200 with an HTML page holding each icon, each priority, a display of a date and of a count, each project colour, a bar with a name alone and with displays, a row for each variation above, a Today panel with picks, a Today panel saying nothing is picked, and an error panel, each on the background it sits on in the pages

#### Scenario: Nothing from the database
- **WHEN** the store cannot be read and `GET /design` is requested
- **THEN** the response is status 200 with the same page
