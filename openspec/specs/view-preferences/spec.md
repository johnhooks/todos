# view-preferences Specification

## Purpose

Each view opening the way it was last left on the page: its state saved when chosen on the page and restored from its plain address, while a link with a query always shows exactly what it names.

## Requirements

### Requirement: A view's preference
Each view SHALL have at most one saved state: the parameters of its address that `view-filters` and `view-display` describe (filters, ordering, toggles and properties), without `q` or `page`, kept as the store preference `view:` followed by the view's path (`view:/backlog`) and written with sorted keys as the view's own links are. The defaults SHALL be saved as no preference.

#### Scenario: What is saved
- **WHEN** `/backlog?q=plan&page=2&priority=high&order=due` is requested with `HX-Request: true` and `Todos-View-Choice: true`
- **THEN** Backlog's saved state is `order=due&priority=high`

### Requirement: Saved when chosen on the page
A `GET` of a view made with script by one of its header's controls (a filter value, a chip's remove link, Reset, an ordering, a toggle or a property) SHALL carry the request header `Todos-View-Choice: true` beside `HX-Request: true`, and when its parameters read without error SHALL save that view's state from them before answering, replacing the one saved before; parameters that are the view's defaults, as after Reset, SHALL remove it. Any other request SHALL save nothing: a page load, a request htmx made without that header (as when an action's redirect returns to the view), and a request whose parameters are refused. Saving SHALL record no history and SHALL NOT change the answer.

#### Scenario: A filter saves
- **WHEN** Priority, then High, is chosen on Backlog in a browser that runs scripts
- **THEN** Backlog's saved state is `priority=high`, and Issues' saved state is unchanged

#### Scenario: Reset saves the defaults
- **WHEN** Backlog has a saved state and Reset is chosen on it in a browser that runs scripts
- **THEN** Backlog has no saved state

#### Scenario: A link saves nothing
- **WHEN** Backlog has the saved state `priority=high` and `/backlog?label=review` is loaded as a page
- **THEN** the page lists Backlog filtered by the label review and Backlog's saved state is still `priority=high`

#### Scenario: An action saves nothing
- **WHEN** Backlog has the saved state `priority=high`, `/backlog?label=review` is loaded as a page, and an issue on it is picked in a browser that runs scripts
- **THEN** the panel returns to `/backlog?label=review` and Backlog's saved state is still `priority=high`

#### Scenario: A refused request saves nothing
- **WHEN** `/backlog?priority=soon` is requested with `HX-Request: true` and `Todos-View-Choice: true`
- **THEN** it answers status 400 and Backlog's saved state is unchanged

### Requirement: Restored from a plain address
A page load of a view whose address has no query at all, without `HX-Request: true`, SHALL redirect with status 302 to the view's path with its saved state when it has one, and SHALL show the view with its defaults when it has none. A saved state whose parameters no longer read SHALL be removed and the view shown with its defaults, with status 200. The redirect's address SHALL read without error, so following it never redirects again.

#### Scenario: Back to the last state
- **WHEN** Backlog's saved state is `order=due&priority=high` and `/backlog` is loaded, as from the menu
- **THEN** the answer is status 302 with `Location` `/backlog?order=due&priority=high`

#### Scenario: Nothing saved
- **WHEN** Someday has no saved state and `/someday` is loaded
- **THEN** it shows Someday with its defaults, status 200

#### Scenario: A saved state that no longer reads
- **WHEN** Backlog's saved state is `props=gone` and `/backlog` is loaded
- **THEN** it shows Backlog with its defaults, status 200, and Backlog has no saved state

#### Scenario: Back keeps the address
- **WHEN** a view was filtered in place twice and Back is used in a browser that runs scripts
- **THEN** the page shows the earlier address's state and the saved state is still the last one chosen
