# web Specification

## Purpose

The pages `todos serve` serves to a browser over the store: what each page shows, the stylesheet they share, and how a page answers a path, a method or a failure it cannot serve.

## Requirements

### Requirement: Serving the pages
`todos serve` SHALL serve the pages on the address it serves the HTTP API, behind the local request protection `http-api` describes. Every path not under `/api/`, and other than `/healthz` and `/mcp`, SHALL belong to the pages. A page SHALL answer as HTML with the content type `text/html; charset=utf-8`, and with a Content-Security-Policy that allows only a stylesheet, a script and requests from the server itself and permits form submissions only to the server itself, and forbids the page being framed; an experiment's page SHALL instead forbid scripts and allow inline styles, and nothing more. A page SHALL load nothing from another address, and SHALL carry no inline script. `GET /` SHALL redirect to `/today`.

#### Scenario: Root goes to Today
- **WHEN** `GET /` is requested
- **THEN** the response is status 302 with `Location` `/today`

#### Scenario: Nothing from elsewhere
- **WHEN** `GET /today` is requested
- **THEN** the response is status 200 with content type `text/html; charset=utf-8`, and its Content-Security-Policy allows a stylesheet, a script and requests from the server, permits same-origin forms, forbids framing, and allows no other resource loads

#### Scenario: No inline script
- **WHEN** each page is requested
- **THEN** no `<script>` element in it holds code, no element carries an event-handler attribute, and every script it loads is from `/assets/`

### Requirement: Today page
`GET /today` SHALL list every issue picked for today, in the store's order, and SHALL NEVER page: every pick SHALL be listed at once. When any pick is `doing`, the page SHALL list the doing issues first, under the heading Doing, and then the other picks under the heading Next, each in the store's order; Next SHALL have no heading when every pick is doing. With nothing doing, the picks SHALL be listed with neither heading. The page SHALL say how many issues are picked. Across its row, its issue panel and its issue page each issue SHALL show its id, its priority unless it has none, and its title, and, when they apply, that it is waiting, the names of the people it waits on and is owed to, its due date, its project, its labels, the issues blocking it, and the day it was picked when that day is before today, so an issue carried over says since when. A doing issue SHALL say since when it has been doing: the time, with the date as well when it began before today. That it is waiting, and the people it waits on, SHALL be marked as waiting. A due date before today, and the issues blocking it, SHALL be marked as needing attention. Its project SHALL be shown with the project's colour. Each issue SHALL also show each of its links, as a link to its address opening in a new tab when the link is a web address, and as text otherwise, and its notes as text keeping their line breaks: on its row while Notes is shown, closed until opened, and in full on its issue page. Its row SHALL show what the properties in effect name, as `view-display` describes, its panel what `issue-panel` describes, and its issue page all of it, as `issue-page` describes. Today SHALL be the server's local date, as a pick's day is. With nothing picked, the page SHALL say so.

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
- **THEN** issue 4's page shows its notes on two lines, and issue 5's says it has no notes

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

### Requirement: Stored text on a page
A page SHALL show a stored value as text, never as markup, so a title, notes, name, project, label or link cannot add an element, an attribute or a script to the page.

#### Scenario: Markup in a title
- **WHEN** an issue titled `<img src=x onerror=alert(1)>`, with the notes `<script>alert(1)</script>`, is picked and `GET /today` is requested
- **THEN** the page shows the title and the notes as written, and holds no element from either

### Requirement: Stylesheet
The pages SHALL share one stylesheet, served by the server from the binary under `/assets/`, with a CSS content type. A path under `/assets/` the server does not have SHALL answer as any path that is not a page does.

#### Scenario: Stylesheet served
- **WHEN** the stylesheet the Today page links is requested
- **THEN** the response is status 200 with content type `text/css; charset=utf-8`

#### Scenario: Asset that does not exist
- **WHEN** `GET /assets/` or `GET /assets/missing.css` is requested
- **THEN** the response is the pages' 404, not a listing of files

### Requirement: Page errors
A path that is not a page SHALL answer status 404 with an HTML page naming the path. A page's path asked with a method the page does not take SHALL answer status 405 with an HTML page and an `Allow` header naming the methods it takes. An unexpected failure SHALL answer status 500 with an HTML page saying something went wrong and that the detail is in the server's log; the page SHALL NOT include the failure's cause, and the cause SHALL be logged.

#### Scenario: Path that is not a page
- **WHEN** `GET /nowhere` is requested
- **THEN** the response is status 404 with an HTML page naming `/nowhere`

#### Scenario: Wrong method on a page
- **WHEN** `POST /today` is requested from the server's own origin
- **THEN** the response is status 405 with an HTML page and `Allow` `GET, HEAD`

#### Scenario: Failure reading Today
- **WHEN** `GET /today` is requested and listing the picks fails with an unexpected error
- **THEN** the response is status 500 with an HTML page that does not contain the error's text, and the error is logged

### Requirement: Light and dark
The pages SHALL follow the browser's light or dark preference. They SHALL use the dark palette when the browser prefers a dark appearance, and the light palette otherwise. Choosing the mode SHALL need no script and SHALL store nothing. Every colour a page uses SHALL come from the palette of the mode it is in, so neither mode shows a colour of the other. A page SHALL declare that it supports both colour schemes, so the browser draws its own controls, its scrollbars and the page's first paint in the same mode.

#### Scenario: Dark preferred
- **WHEN** the browser prefers a dark appearance and `GET /today` is shown
- **THEN** every colour on the page comes from the dark palette

#### Scenario: Light otherwise
- **WHEN** the browser prefers a light appearance, or states no preference, and `GET /today` is shown
- **THEN** every colour on the page comes from the light palette

#### Scenario: Both schemes declared
- **WHEN** any page is requested
- **THEN** it declares that it supports the light and dark colour schemes

### Requirement: Readable text
In both light and dark, text on a page, muted text included, SHALL contrast by at least 4.5:1 with any background it is drawn on, as WCAG 2 measures contrast. A focusable element SHALL show a focus ring only when it has keyboard focus. That ring SHALL contrast by at least 3:1 with the list behind it.

#### Scenario: Muted text in dark
- **WHEN** a picked issue's details are shown in dark
- **THEN** they contrast by at least 4.5:1 with the row behind them

#### Scenario: Focus on a link
- **WHEN** a link on a row gets keyboard focus, in either mode
- **THEN** it shows a ring that contrasts by at least 3:1 with the row

### Requirement: Priority icons
A page SHALL show every issue's priority as an icon in a badge, which on Today, Backlog and Someday is the button `priority-actions` describes and on the design page and every experiment is not a button. Low, medium and high SHALL be three rising bars, with one, two or all three solid and those above the level drawn faintly. No priority SHALL be a minus icon labelled `No priority`. These four badges SHALL use a neutral control background and muted foreground; urgent SHALL be an exclamation mark in a square lit in the accent. All badges SHALL occupy the same space so issue IDs remain aligned.

The icon SHALL be drawn in the page itself, loading nothing, and hidden from a screen reader. The priority's name SHALL stay in the page as text, for a screen reader, and show on hover; where the badge is a button the text and the hover SHALL name the priority and say it can be changed. Badges SHALL remain readable in light and dark.

#### Scenario: Priority as an icon
- **WHEN** issues are picked with priority urgent, high, medium and low, and one with none, and `GET /today` is requested
- **THEN** each row holds one icon, the bars for low, medium and high, the exclamation mark for urgent and the minus for none, hidden from a screen reader, with the priority's name as text and on hover; none is named No priority, neutral backgrounds distinguish the nonurgent badges from the row, and urgent stays amber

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

### Requirement: Experiments
An experiment SHALL be a page for trying out a concept before it becomes a part, served at `/design/experiments/<name>` and linked from the design page. An experiment MAY carry its styles inline in the page and MAY break the design system's rules; it SHALL still run no script and load nothing from another address. A name with no experiment SHALL answer as any path that is not a page does.

#### Scenario: Experiments listed and served
- **WHEN** `GET /design` is requested, and then each experiment it links
- **THEN** every experiment is linked, and each answers status 200 with an HTML page whose Content-Security-Policy allows inline styles and a stylesheet from the server, forbids framing, and allows nothing else

#### Scenario: No experiments yet
- **WHEN** no experiment exists and `GET /design` is requested
- **THEN** the design page says there are no experiments yet

#### Scenario: No such experiment
- **WHEN** `GET /design/experiments/nothing` is requested
- **THEN** the response is the pages' 404

### Requirement: Work-list navigation
Today, Backlog, Someday and Issues SHALL have shared, keyboard-accessible navigation to `/today`, `/backlog`, `/someday` and `/issues`, identifying the current page. Root SHALL continue to redirect to Today. Navigation SHALL NOT change records. The Today list's selection and grouping SHALL remain unchanged.

#### Scenario: Navigate the lists
- **WHEN** any of the four work-list pages is opened
- **THEN** all four destinations are available as links and the current destination is identified

### Requirement: Backlog page
`GET /backlog` SHALL show live open issues that are not snoozed and not picked for Today, in the store's default order. Blocked issues SHALL remain eligible and show their blockers. Waiting, doing, someday, done, dropped and deleted issues SHALL be excluded. Due dates SHALL NOT by themselves add an item to Today or remove it from Backlog. The page SHALL show the matching total and the current page of issues, with an empty state when none match.

Rows, the issue panel and the issue page SHALL show the same applicable issue details, external links and plain-text notes as Today's. Each row SHALL carry the pick action `pick-actions` describes and no other mutation control. The page SHALL NOT introduce a backlog status or change an issue merely by reading it.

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

### Requirement: Filtering and paging work lists
Today, Backlog, Someday and Issues SHALL accept the filter parameters `view-filters` describes, and Backlog, Someday and Issues SHALL also accept `q` and `page`. Search SHALL match title and notes using the store's search rules. An empty search SHALL mean no search. Missing page SHALL mean 1. Each page of Backlog, Someday and Issues SHALL contain at most 30 issues; Today SHALL NOT page. Filters SHALL combine with AND and SHALL never replace the view's locked filters that `views` describes. An issue without a project, labels, people or a due date SHALL remain visible when those filters are unset.

The page SHALL provide a labelled search input in the view header's tools row and the filter popover and chips `view-filters` describes. The search input SHALL submit by GET, keeping every other parameter of the request but `page`, and SHALL reset to page 1.

Filtering SHALL use GET and work without JavaScript. Filter links, chip links and paging links SHALL preserve every other parameter of the request; changing a filter or the search SHALL reset to page 1. Paging SHALL expose previous/next navigation where applicable and the matching total. A page beyond the last SHALL redirect, with status 302, to the last valid page, which is page 1 when nothing matches, keeping every filter. Unknown or repeated parameters, invalid filter values as `view-filters` describes, invalid page values, paging overflow and invalid search input SHALL return status 400 with an HTML explanation naming the input. User-provided values SHALL be escaped as text. Non-GET requests to a page route SHALL retain the existing method-not-allowed behavior, except the POST routes `pick-actions` describes. Reads SHALL record no mutation history.

#### Scenario: Combined filters
- **WHEN** `/backlog?q=review&project=2&person=3` is opened
- **THEN** only backlog issues matching all three filters appear, the search box holds "review", and chips show the project and the person

#### Scenario: Paging keeps the selection
- **WHEN** 35 someday issues match a search and the next-page link is followed
- **THEN** page 2 shows the remaining 5, retains the search and offers a previous-page link

#### Scenario: Invalid filter
- **WHEN** a work-list page receives a repeated parameter, unknown parameter, malformed ID, page 0, an overflowing page, or search text rejected by the store
- **THEN** it returns HTML status 400 naming the invalid input and changes no records

#### Scenario: Selector options beyond the default page
- **WHEN** more than 30 people or projects exist
- **THEN** the Person and Project submenus include those beyond the first service page

#### Scenario: Missing selection and empty page
- **WHEN** a valid unknown project id is filtered on
- **THEN** the page returns status 200 with no matching rows, shows a chip naming the id and offers a Reset link

#### Scenario: Searching keeps the filters
- **WHEN** the search box on `/issues?status=all&priority=high&page=3` submits "plan"
- **THEN** the request is `/issues?priority=high&q=plan&status=all`, with no page

#### Scenario: Page beyond the last
- **WHEN** 35 someday issues match a search and `/someday?q=maybe&page=99` is requested
- **THEN** the response is status 302 with `Location` `/someday?page=2&q=maybe`, which shows the remaining 5 with the search kept

#### Scenario: Page past an empty list
- **WHEN** nothing matches and `/backlog?page=3` is requested
- **THEN** the response is status 302 with `Location` `/backlog?page=1`, which shows the empty state

### Requirement: Work-list design examples
The design page SHALL show the actual navigation, filter controls, paging controls, Backlog and Someday panels using made-up data, including empty, filtered, paged and blocking-dependency states. They SHALL follow the existing design system in light and dark, work at narrow widths, preserve keyboard focus visibility, and read or write no real records. New parts SHALL first be tried in an experiment before adoption.

#### Scenario: Review the new work-list parts
- **WHEN** the design page is opened in light or dark at desktop or narrow width
- **THEN** the new controls and panels are visible using the same parts as the real pages, with readable labels and keyboard focus

### Requirement: Application shell
Successful Today, Backlog, Someday and Issues pages SHALL share an application shell comprising application identity, work-list navigation and the selected view's content. On desktop, navigation SHALL occupy a left menu and the issue list SHALL occupy the main area beside it. Each page SHALL identify the selected view with a visible heading and retain its existing counts and controls within that view. The shell SHALL provide one main content landmark and a keyboard-accessible skip link to it.

The menu SHALL follow the design system's Ableton Live look: a header bar carrying the application name whose height matches a view's header bar, a section label reading "Views", and compact, flat destination rows without boxes or separators, the current destination distinguished by weight and the view colour. The section label MAY be hidden when the menu reflows above the content.

The menu SHALL offer Today, Backlog, Someday and Issues, in that order, as ordinary links to their routes, with exactly one current destination identified, including when the URL has filters or a page number. The menu SHALL NOT display unimplemented destinations, capture or mutation controls, or counts requiring additional queries. Switching destinations SHALL open that destination's base URL; query state SHALL remain in the URL and browser history rather than being remembered independently by the shell.

#### Scenario: Desktop shell
- **WHEN** any work-list page is opened at a desktop width
- **THEN** the left menu and main issue list appear beside each other, with the view heading, count and applicable controls in the main area

#### Scenario: Menu in the design language
- **WHEN** any work-list page is opened at a desktop width in light or dark
- **THEN** the menu's header bar lines up with the view's header bar, destinations are dense flat rows, and the current destination is bold on the view colour, using only existing colour and size roles

#### Scenario: Navigate from a filtered list
- **WHEN** a filtered page of Someday is displayed and Backlog is selected in the menu
- **THEN** Someday is identified as current before navigation, the link opens `/backlog` without carrying Someday's filters, and Backlog is identified as current afterward

#### Scenario: Skip repeated navigation
- **WHEN** the page is navigated by keyboard
- **THEN** a visible-on-focus skip link lets the user move directly to the single main content region, and navigation links retain visible focus

### Requirement: Shell layout and reflow
The shell SHALL own the work pages' outer geometry. At the same viewport width, Today, Backlog, Someday and Issues SHALL use the same menu width, main-area boundaries and content inset regardless of the selected view, empty results or the presence of a vertical scrollbar. The issue list SHALL fill the main area's available width instead of independently centering a fixed-width panel within it.

At narrow widths, the left menu SHALL reflow above the content into compact, labelled navigation with all four destinations available. Navigation SHALL NOT depend on hover, an icon-only rail, JavaScript, or a stored preference. At 360 CSS pixels wide, long titles, dependency details, notes, selectors and paging controls SHALL wrap without horizontal page scrolling or obscured controls. Pages SHALL use normal document scrolling, without a separately scrolling issue-list pane, and retain the existing light/dark palette and contrast requirements.

#### Scenario: Stable list geometry
- **WHEN** the same desktop viewport displays a short Today list, an empty Backlog and a Someday page long enough to scroll
- **THEN** the menu and main-area boundaries remain consistent and the rows fill the main area

#### Scenario: Narrow shell
- **WHEN** a work-list page is opened at 360 CSS pixels wide
- **THEN** labelled navigation appears above the list, all destinations and list controls remain usable by keyboard, and the page has no horizontal overflow

### Requirement: Shell preserves issue-list behavior
The shell SHALL present the existing lists without changing their membership, sorting, queries or mutations. Today SHALL remain unpaged with Doing and Next grouping. Backlog and Someday SHALL retain their fixed membership, GET filters, selections, 30-row paging, error handling and empty states, and Issues SHALL behave as `views` describes. Issue rows SHALL retain priority badges, details, external links and expandable plain-text notes; Someday SHALL retain its direct live blocks targets. There SHALL be no new issue-selection state or detail pane.

The shell SHALL add no database reads or writes of its own. Routes, page titles, root redirect, request protection and content security policy SHALL remain compatible. Design pages and generic error pages SHALL remain usable standalone; embedding shell examples SHALL NOT introduce nested main landmarks.

#### Scenario: Existing lists inside the shell
- **WHEN** Today, Backlog, Someday or Issues is displayed inside the shell
- **THEN** the list's existing rows, grouping, details, filters and paging remain available and no mutation history is recorded

#### Scenario: Standalone utility pages
- **WHEN** the design catalogue, an experiment or a generic error page is opened
- **THEN** it retains its standalone document structure without nested main landmarks or menu data queries

### Requirement: Shell design examples
The design catalogue SHALL show the actual shell and its issue-list content using made-up data, including current-menu variations, a populated list, a filtered and paged list, an empty list, mixed priority badges and long text. Examples SHALL read and write no records. A shell experiment SHALL precede adoption of the new parts, and the adopted parts SHALL be reviewed in both colour modes at desktop and narrow widths.

#### Scenario: Review the shell
- **WHEN** `/design` is opened with the database unavailable
- **THEN** shell examples remain visible with the same components used by work-list pages, including populated, filtered/paged and empty states

### Requirement: Issue actions and copy context
Every issue on the Today, Backlog and Someday pages and on the design page's issue example SHALL end with an actions area, which holds copy context, a link to that issue's `/issues/{id}/context`, and, where `pick-actions` says they apply, pick and unpick. An action SHALL be an icon with no visible label in a flat button with a thin outline and the row's own background, SHALL carry an accessible name and a title ("Copy context" for this one), SHALL be visible without hover, reachable and activated by keyboard, have a touch area at least 24 CSS pixels square, and SHALL follow the light and dark palettes with enough contrast against the row. With script, activating copy context SHALL write the text that address serves to the clipboard, without leaving the page, show a check in place of the icon for a moment and announce "Copied" to assistive technology; when the text cannot be fetched or written, it SHALL do nothing but follow the link, so the text is shown. Without script it SHALL be that link.

#### Scenario: Actions on every issue
- **WHEN** `GET /today`, `GET /backlog` and `GET /someday` are requested with issues on each
- **THEN** every issue ends with an actions area holding a link named "Copy context" whose address is `/issues/{id}/context` for that issue, with no visible text label, and each page loads the copy script from `/assets/copy.js`

#### Scenario: Works without script
- **WHEN** the copy-context action is followed in a browser that runs no script
- **THEN** the browser shows the issue's context text

#### Scenario: Copying
- **WHEN** the copy-context action is activated in a browser that runs scripts
- **THEN** the clipboard holds exactly the text `/issues/{id}/context` serves, the page has not navigated, the icon shows a check until it reverts, and "Copied" is announced

### Requirement: Page scripts
A page that draws issues SHALL load exactly three scripts, `/assets/htmx.min.js`, `/assets/copy.js` and `/assets/htmx-todos.js`, in that order, all from the server itself, and no other. The htmx script SHALL be the release the server records as pinned, byte for byte, with its version, SHA-256 and licence recorded beside it. Such a page SHALL carry a `htmx-config` meta tag whose JSON turns off `eval`, scripts in swapped content, the inline indicator styles, the history cache, scrolling on a boosted swap and sending a history restore as an htmx request, restricts requests to the server itself, sets a request timeout of 15000 milliseconds, and has a response of status 4xx or 5xx swapped like any other, so an error section is shown, and its `body` SHALL carry `hx-ext="todos"` as `htmx-extension` says. Only an element that opts in with `hx-boost`, or the status menu's buttons that load a confirm with `hx-get`, SHALL be handled by htmx; links, filter forms and every other form SHALL behave as without it. A page that draws no issues, and every experiment, SHALL load none of the scripts.

#### Scenario: Scripts on a page with rows
- **WHEN** `GET /today`, `GET /backlog` and `GET /someday` are requested
- **THEN** each loads `/assets/htmx.min.js`, `/assets/copy.js` and `/assets/htmx-todos.js` in that order and no other script, and carries a `htmx-config` whose JSON sets `allowEval`, `allowScriptTags`, `includeIndicatorStyles`, `scrollIntoViewOnBoost` and `historyRestoreAsHxRequest` to false, `historyCacheSize` to 0, `selfRequestsOnly` to true and `timeout` to 15000, and has 4xx and 5xx responses swapped

#### Scenario: The pinned release
- **WHEN** `/assets/htmx.min.js` is requested
- **THEN** it is served as JavaScript and its SHA-256 equals the pinned release's recorded SHA-256

#### Scenario: Pages without rows
- **WHEN** the error page and an experiment are requested
- **THEN** neither loads a script

#### Scenario: Only opt-in forms
- **WHEN** a work page is requested
- **THEN** the only elements carrying an `hx-` attribute are the pick, unpick, priority and status forms, the status menu's done and dropped buttons, and the `body`'s `hx-ext`

#### Scenario: The swap script is served
- **WHEN** `/assets/htmx-todos.js` and `/assets/swap.js` are requested
- **THEN** the first is served as JavaScript and the second is not served, since the extension replaced it

### Requirement: List fragments
A request with the header `HX-Request: true` to `GET /today`, `GET /backlog`, `GET /someday` or `GET /issues` SHALL be answered, with the status and content type the full page has, with only the list panel: the one `section` that holds the view's count, its rows and its paging, as the full page contains it but for the `autofocus` attribute, followed by the view header out of band as `view-filters` describes and the status update `htmx-extension` describes, with no document, head, menu or other layout around them. The same request without the header SHALL be answered with the full page. An error answered to a request with that header, whatever page route it was made to, SHALL be the error section, with `autofocus` and its status update, and nothing else, with the status the full error page has. Every page answer SHALL carry `Vary: HX-Request`. A fragment SHALL carry the same Content-Security-Policy as a page, and reading one SHALL record no history.

#### Scenario: Panel only
- **WHEN** `GET /backlog?q=review` is requested with `HX-Request: true`
- **THEN** the response is status 200 with content type `text/html; charset=utf-8`, begins with the work-list section, holds no `<html`, `<head` or menu, and, once its `autofocus` attribute and the out-of-band header and status update that follow are removed, appears verbatim inside the full page answer to the same request without the header

#### Scenario: Each list
- **WHEN** `/today`, `/backlog`, `/someday` and `/issues` are requested with `HX-Request: true`
- **THEN** each answers its own panel, and a row's pick or unpick form in it posts with a `next` naming that request's path and query

#### Scenario: Errors are sections
- **WHEN** a pick of a doing issue's unpick, an unknown issue's pick and a malformed id are posted with `HX-Request: true`
- **THEN** each answers its page's status with the problem section and its status update alone, and without the header answers the full error page

#### Scenario: Cached apart
- **WHEN** any page route is requested, with and without `HX-Request`
- **THEN** both answers carry `Vary: HX-Request`
