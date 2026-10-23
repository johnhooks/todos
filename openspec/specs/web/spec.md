# web Specification

## Purpose

The pages `todos serve` serves to a browser over the store: what each page shows, the stylesheet they share, and how a page answers a path, a method or a failure it cannot serve.

## Requirements

### Requirement: Serving the pages
`todos serve` SHALL serve the pages on the address it serves the HTTP API, behind the local request protection `http-api` describes. Every path not under `/api/`, and other than `/healthz` and `/mcp`, SHALL belong to the pages. A page SHALL answer as HTML with the content type `text/html; charset=utf-8`, and with a Content-Security-Policy that allows only a stylesheet from the server itself and forbids the page being framed. A page SHALL load nothing from another address. `GET /` SHALL redirect to `/today`.

#### Scenario: Root goes to Today
- **WHEN** `GET /` is requested
- **THEN** the response is status 302 with `Location` `/today`

#### Scenario: Nothing from elsewhere
- **WHEN** `GET /today` is requested
- **THEN** the response is status 200 with content type `text/html; charset=utf-8`, and its Content-Security-Policy allows a stylesheet from the server, forbids framing, and allows nothing else

### Requirement: Today page
`GET /today` SHALL list every issue picked for today, in the store's order, and SHALL NEVER page: every pick SHALL be listed at once. The page SHALL say how many issues are picked. Each issue SHALL show its id, its priority unless it has none, and its title, and, when they apply, that it is waiting, the names of the people it waits on and is owed to, its due date, its project, its labels, and the day it was picked when that day is before today, so an issue carried over says since when. Each issue SHALL also show each of its links, as a link to its address opening in a new tab when the link is a web address, and as text otherwise, and its notes as text keeping their line breaks, closed until opened. Today SHALL be the server's local date, as a pick's day is. With nothing picked, the page SHALL say so.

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
- **THEN** its row on the page names `Sam Lee`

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
