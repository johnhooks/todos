## Context

One template body, `issueBody`, draws an issue whole for both the panel beside a list (`issuePanel`, an `aside`) and the issue page (`issueSection`, a `section#issue` in the shell, centred at `--page-width`). It draws the head (priority and status menus, id, title), the actions, the properties list, then boxes for links, notes, parent, sub-issues, relations and comments. Both are built from one `panelData` by `newPanel`, which already holds the notes, sub-issues and comments. The page's actions target `#issue` and an htmx request for the page answers the section alone.

## Goals / Non-Goals

**Goals:**
- One properties part shared by the panel and the page, so they cannot drift apart.
- A panel short enough to scan beside a list.

**Non-Goals:**
- Editing notes or adding comments on the page; that is `add-web-actions`.
- History on the page.
- Moving sub-issues into the panel; the proposal keeps them on the page.

## Decisions

### Two parts from one body

`issueBody` splits into `issueProperties` (head, actions, the carried-over day, the properties list, links, parent, the sub-issue count, relations, and, beside a list, the notes-and-comments line) and `issueMain` (the title as the page's heading, the notes as its body, the sub-issue list, the comments). The panel draws `issueProperties` alone. The page draws `issueMain` and `issueProperties` side by side inside `section#issue`, so an action's answer, which replaces that section, refreshes both columns. On the page, `issueProperties` leaves out the links, which the main column holds under the notes, the id and title, which the header and the main column carry, and the notes-and-comments line and Open link, which point at the page itself. A flag on `panelData`, already `Page`, picks these; no second data type.

### The notes-and-comments line

`panelData` gains nothing new: the line is built from `Notes != ""` and `len(Comments)`, worded "Notes and 2 comments", "Notes", "1 comment", and links to the issue page as a plain link, a page load, not a selection. Keeping the notes and comments on `panelData` costs nothing: `GetIssue` already returns them for the row and the panel.

### The page's layout

`section#issue` opens on a header bar in the view header's classes, a trail to the issue (Issues, the project, the id and title) and nothing else. A second row holding a copy of the actions was tried, to give the header a view's full height, and dropped: the actions twice on one page read as a mistake, and the panel keeps them, drawn as beside a list. So the page's content starts a bar's height higher than a list's. Under the header, a grid: the main column taking the room, opening on the title at `--text-xl` with the notes read under it as the body and the links under them, and the properties panel `--panel-width` wide on its right, level with the main column's top, as the panel sits beside a list. The section keeps the page's surface and the panel keeps its own flat look, so the properties read as the same part in both places. Below the width where both fit, the grid is one column: the header, then the properties panel, then the main column, as a selected issue's panel stands above a list on a phone. The main column's boxes keep the panel's box headings, so the two read alike.

### Opening from a row

A row reads priority, id, status, a preview, then the title. The title opens the issue's page, a plain link, as Linear's rows do; the preview, an eye icon beside it, shows the issue in the side panel, the quick look, carrying what selecting needs (`data-select`, the panel route, `Todos-View-Choice`). Two earlier arrangements were tried and dropped: the title selecting with an Open link in the panel, which took two clicks on opposite sides of the screen, and the title selecting with an open icon beside it, which made the most obvious click the less common act. The id sits in a column four digits wide (`min-width: 4ch` with tabular digits, right-aligned), so the status, the preview and the title stay put across ids up to 9999. The preview is a link to the page too; htmx would catch a Cmd-click on it and select, so the extension stops a click with a modifier key or the middle button on a selecting link before htmx sees it, and the browser opens the page in a new tab.

## Risks / Trade-offs

- [Notes and comments are a click away from a list] → the line says they exist and how many, and the page is one step; the row can still show notes with the Notes property.
- [The panel's sub-issues stop being links] → the count stays; the page lists them, each linking to its page.

## Tests

The web package tests this through its routes over a real store; the store's issue read is not tested again.

- `issue-panel`: Everything about an issue and What does not apply, rewritten for the lighter panel in `TestIssuePanel`: no notes, sub-issue titles or comment in the panel, the line and its link, the count; a line for notes alone and for comments alone.
- `issue-page`: Everything on its page in `TestIssuePage`, checking each column holds its parts and the side panel holds neither the title nor the line; A phone checked by hand at 360 CSS pixels.
- `web`: Notes on a row in `TestToday` moves from the panel to the page; the work-list test's panel checks for notes move to the page.
- `htmx-extension`: the selecting entries are the existing attribute test in `TestBoostedForms`, now finding the child link on the page, not in the panel.
