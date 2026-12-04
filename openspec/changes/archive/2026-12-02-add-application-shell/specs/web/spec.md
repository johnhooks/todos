## ADDED Requirements

### Requirement: Application shell
Successful Today, Backlog and Someday pages SHALL share an application shell comprising application identity, work-list navigation and the selected view's content. On desktop, navigation SHALL occupy a left menu and the issue list SHALL occupy the main area beside it. Each page SHALL identify the selected view with a visible heading and retain its existing counts and controls within that view. The shell SHALL provide one main content landmark and a keyboard-accessible skip link to it.

The menu SHALL follow the design system's Ableton Live look: a header bar carrying the application name whose height matches a view's header bar, a section label, and compact, flat destination rows without boxes or separators, the current destination distinguished by weight and the view colour. The section label MAY be hidden when the menu reflows above the content.

The menu SHALL offer Today, Backlog and Someday as ordinary links to their existing routes, with exactly one current destination identified, including when the URL has filters or a page number. The menu SHALL NOT display unimplemented destinations, capture or mutation controls, or counts requiring additional queries. Switching destinations SHALL open that destination's base URL; query state SHALL remain in the URL and browser history rather than being remembered independently by the shell.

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
The shell SHALL own the work pages' outer geometry. At the same viewport width, Today, Backlog and Someday SHALL use the same menu width, main-area boundaries and content inset regardless of the selected view, empty results or the presence of a vertical scrollbar. The issue list SHALL fill the main area's available width instead of independently centering a fixed-width panel within it.

At narrow widths, the left menu SHALL reflow above the content into compact, labelled navigation with all three destinations available. Navigation SHALL NOT depend on hover, an icon-only rail, JavaScript, or a stored preference. At 360 CSS pixels wide, long titles, dependency details, notes, selectors and paging controls SHALL wrap without horizontal page scrolling or obscured controls. Pages SHALL use normal document scrolling, without a separately scrolling issue-list pane, and retain the existing light/dark palette and contrast requirements.

#### Scenario: Stable list geometry
- **WHEN** the same desktop viewport displays a short Today list, an empty Backlog and a Someday page long enough to scroll
- **THEN** the menu and main-area boundaries remain consistent and the rows fill the main area

#### Scenario: Narrow shell
- **WHEN** a work-list page is opened at 360 CSS pixels wide
- **THEN** labelled navigation appears above the list, all destinations and list controls remain usable by keyboard, and the page has no horizontal overflow

### Requirement: Shell preserves issue-list behavior
The shell SHALL present the existing lists without changing their membership, sorting, queries or mutations. Today SHALL remain unpaged with Doing and Next grouping. Backlog and Someday SHALL retain their fixed membership, GET filters, selections, 30-row paging, error handling and empty states. Issue rows SHALL retain priority badges, details, external links and expandable plain-text notes; Someday SHALL retain its direct live blocks targets. There SHALL be no new issue-selection state or detail pane.

The shell SHALL add no database reads or writes of its own. Routes, page titles, root redirect, request protection and content security policy SHALL remain compatible. Design pages and generic error pages SHALL remain usable standalone; embedding shell examples SHALL NOT introduce nested main landmarks.

#### Scenario: Existing lists inside the shell
- **WHEN** Today, Backlog or Someday is displayed inside the shell
- **THEN** the list's existing rows, grouping, details, filters and paging remain available and no mutation history is recorded

#### Scenario: Standalone utility pages
- **WHEN** the design catalogue, an experiment or a generic error page is opened
- **THEN** it retains its standalone document structure without nested main landmarks or menu data queries

### Requirement: Shell design examples
The design catalogue SHALL show the actual shell and its issue-list content using made-up data, including current-menu variations, a populated list, a filtered and paged list, an empty list, mixed priority badges and long text. Examples SHALL read and write no records. A shell experiment SHALL precede adoption of the new parts, and the adopted parts SHALL be reviewed in both colour modes at desktop and narrow widths.

#### Scenario: Review the shell
- **WHEN** `/design` is opened with the database unavailable
- **THEN** shell examples remain visible with the same components used by work-list pages, including populated, filtered/paged and empty states

## MODIFIED Requirements

### Requirement: Priority icons
A page SHALL show every issue's priority as an icon in a badge. Low, medium and high SHALL be three rising bars, with one, two or all three solid and those above the level drawn faintly. No priority SHALL be a minus icon labelled `No priority`. These four badges SHALL use a neutral control background and muted foreground; urgent SHALL be an exclamation mark in a square lit in the accent. All badges SHALL occupy the same space so issue IDs remain aligned.

The icon SHALL be drawn in the page itself, loading nothing, and hidden from a screen reader. The priority's name SHALL stay in the page as text, for a screen reader, and show on hover. Badges SHALL remain readable in light and dark.

#### Scenario: Priority as an icon
- **WHEN** issues are picked with priority urgent, high, medium and low, and one with none, and `GET /today` is requested
- **THEN** each row holds one icon, the bars for low, medium and high, the exclamation mark for urgent and the minus for none, hidden from a screen reader, with the priority's name as text and on hover; none is named No priority, neutral backgrounds distinguish the nonurgent badges from the row, and urgent stays amber
