## MODIFIED Requirements

### Requirement: Priority icons
A page SHALL show every issue's priority as an icon in a badge, which on Today, Backlog and Someday is the button `priority-actions` describes and on the design page and every experiment is not a button. Low, medium and high SHALL be three rising bars, with one, two or all three solid and those above the level drawn faintly. No priority SHALL be a minus icon labelled `No priority`. These four badges SHALL use a neutral control background and muted foreground; urgent SHALL be an exclamation mark in a square lit in the accent. All badges SHALL occupy the same space so issue IDs remain aligned.

The icon SHALL be drawn in the page itself, loading nothing, and hidden from a screen reader. The priority's name SHALL stay in the page as text, for a screen reader, and show on hover; where the badge is a button the text and the hover SHALL name the priority and say it can be changed. Badges SHALL remain readable in light and dark.

#### Scenario: Priority as an icon
- **WHEN** issues are picked with priority urgent, high, medium and low, and one with none, and `GET /today` is requested
- **THEN** each row holds one icon, the bars for low, medium and high, the exclamation mark for urgent and the minus for none, hidden from a screen reader, with the priority's name as text and on hover; none is named No priority, neutral backgrounds distinguish the nonurgent badges from the row, and urgent stays amber

### Requirement: Page scripts
A page that draws issues SHALL load exactly three scripts, `/assets/htmx.min.js`, `/assets/copy.js` and `/assets/swap.js`, in that order, all from the server itself, and no other. The htmx script SHALL be the release the server records as pinned, byte for byte, with its version, SHA-256 and licence recorded beside it. Such a page SHALL carry a `htmx-config` meta tag whose JSON turns off `eval`, scripts in swapped content, the inline indicator styles, the history cache, scrolling on a boosted swap and sending a history restore as an htmx request, restricts requests to the server itself, sets a request timeout of 15000 milliseconds, and has a response of status 4xx or 5xx swapped like any other, so an error section is shown. Only an element that opts in with `hx-boost` SHALL be handled by htmx; links, filter forms and every other form SHALL behave as without it. A page that draws no issues, and every experiment, SHALL load none of the scripts.

#### Scenario: Scripts on a page with rows
- **WHEN** `GET /today`, `GET /backlog` and `GET /someday` are requested
- **THEN** each loads `/assets/htmx.min.js`, `/assets/copy.js` and `/assets/swap.js` in that order and no other script, and carries a `htmx-config` whose JSON sets `allowEval`, `allowScriptTags`, `includeIndicatorStyles`, `scrollIntoViewOnBoost` and `historyRestoreAsHxRequest` to false, `historyCacheSize` to 0, `selfRequestsOnly` to true and `timeout` to 15000, and has 4xx and 5xx responses swapped

#### Scenario: The pinned release
- **WHEN** `/assets/htmx.min.js` is requested
- **THEN** it is served as JavaScript and its SHA-256 equals the pinned release's recorded SHA-256

#### Scenario: Pages without rows
- **WHEN** the error page and an experiment are requested
- **THEN** neither loads a script

#### Scenario: Only opt-in forms
- **WHEN** a work page is requested
- **THEN** the only elements carrying an `hx-` attribute are the pick, unpick and priority forms

#### Scenario: The swap script is served
- **WHEN** `/assets/swap.js` is requested
- **THEN** it is served as JavaScript

### Requirement: Design page
`GET /design` SHALL show the palette and the parts the pages are built from, grouped by level, each part drawn exactly as the page that uses it draws it, and filled with made-up issues rather than anything in the database. The page SHALL take the whole window, on a background of its own that no part uses, with the colours beside the other tokens and atoms beside molecules when both fit, and organisms across its whole width, and SHALL show each part on the background it sits on in the pages: rows, icons, priorities and project colours on the list's background, bars and displays on a panel's, and whole panels on the frame. It SHALL show:
- **Tokens:** a swatch of each colour role, named, with what the role is for, in the mode the page is shown in; and a sample of each type, spacing, size and border token, drawn with that token, named, with its value and what it is for;
- **Atoms:** each icon, each priority on its own, a display of a date and of a count, and each project colour, named;
- **Molecules:** a panel's bar, with a name alone and with a date and a count; a priority menu, drawn open in the flow with its choices disabled and outside any form; and rows on their own, one for each variation: no priority and nothing else, each priority, waiting with no one named, waiting on someone, owed to someone, a due date, an overdue due date, blocked by another issue, a pick carried over from an earlier day, doing since a time today, doing since an earlier day, a project and labels, a web link and a file link, notes, and a title long enough to wrap across two lines at the page's full width, with ids of one, two and three digits;
- **Organisms:** a Today panel holding made-up picks, a Today panel with picks doing and next, a Today panel with nothing picked, an error panel, and a notice, drawn open and not modal so the page stays usable;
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
- **THEN** the response is status 200 with an HTML page holding each icon, each priority, a display of a date and of a count, each project colour, a bar with a name alone and with displays, a priority menu with its five choices and the current one marked, a row for each variation above, a Today panel with picks, a Today panel with picks doing and next, a Today panel saying nothing is picked, an error panel, and an open notice, each on the background it sits on in the pages

#### Scenario: Nothing from the database
- **WHEN** the store cannot be read and `GET /design` is requested
- **THEN** the response is status 200 with the same page
