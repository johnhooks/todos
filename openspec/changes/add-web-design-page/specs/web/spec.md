## ADDED Requirements

### Requirement: Design page
`GET /design` SHALL show the blocks the pages are built from, each drawn exactly as the page that uses it draws it, and filled with made-up issues rather than anything in the database. It SHALL show:
- a Today panel holding an issue of each priority and one with none, a title long enough to wrap across two lines at the page's full width, a pick carried over from an earlier day, an issue waiting on someone, a due date, a project and labels, a web link, a file link and notes, with ids of one, two and three digits;
- a Today panel with nothing picked;
- an error panel.

The page SHALL read nothing from the database and change nothing, so it shows the same over any database. It SHALL be served whenever the pages are.

#### Scenario: Every state on one page
- **WHEN** `GET /design` is requested
- **THEN** the response is status 200 with an HTML page holding a Today panel with each of the issues above, a Today panel saying nothing is picked, and an error panel

#### Scenario: Nothing from the database
- **WHEN** the store cannot be read and `GET /design` is requested
- **THEN** the response is status 200 with the same page
