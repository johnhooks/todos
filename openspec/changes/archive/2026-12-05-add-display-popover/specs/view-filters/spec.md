## MODIFIED Requirements

### Requirement: Filter popover
Each view's header SHALL hold, at the right of its tools row, a Filter button, with a touch area at least 24 CSS pixels square and named "Filter" in visible or visually hidden text, that opens a popover (`popover` and `popovertarget`) listing, in the order of the table above, each field the view offers, by its name: Status, Priority, Project, Label, Person, Due date, Blocked. Each field SHALL open a submenu, a popover of its own, listing every value the field takes with its name as visible text, Status and Priority with their glyphs, Project with its colour; Project and Person SHALL list every project and person that is not deleted, however many there are, and Label every label. A value that is part of the current filter SHALL be marked by `aria-current` and a visible check, and SHALL NOT rely on colour. Each value SHALL be a link to the view's path with every other parameter of the request kept, that value toggled on or off, or for a field that takes one value, set or cleared, and no `page`. Opening and closing the popovers, by Escape or by activating elsewhere, and returning focus to their buttons SHALL need no script. The popovers SHALL be flat: a thin line, no shadow and no transition, from the colour roles, never the alert colour, with every row at least 24 CSS pixels tall.

#### Scenario: Fields per view
- **WHEN** Today, Backlog, Someday and Issues are requested
- **THEN** Today's and Issues' popovers list Status first and Backlog's and Someday's list no Status, each then listing Priority, Project, Label, Person, Due date and Blocked

#### Scenario: A value toggles
- **WHEN** `/backlog?priority=urgent&q=plan&page=2` is requested
- **THEN** the Priority submenu's Urgent is marked current and links to `/backlog?q=plan`, and its High links to `/backlog?priority=urgent,high&q=plan`

#### Scenario: One value replaces another
- **WHEN** `/issues?due=overdue` is requested
- **THEN** the Due date submenu's Overdue is marked current and links to `/issues`, and its No due date links to `/issues?due=none`

#### Scenario: Every person
- **WHEN** 40 people exist
- **THEN** the Person submenu lists all 40

### Requirement: Filter chips
In the header's tools row, each filter in effect that came from a parameter or a default filter SHALL show as a chip reading the field's name, "is" and its values by name, "Priority is urgent, high", "Project is Launch", with a remove link, with a touch area at least 24 CSS pixels square and named "Remove {field} filter". The remove link SHALL lead to the view's path without that parameter and with every other parameter kept but `page`, or, for Issues' status default, with `status=all`. A project or person that is deleted SHALL be named with "(deleted)", and an id that does not exist as "Project #{id}" or "Person #{id}". Locked filters SHALL NOT show as chips. When the filters differ from the view's defaults, a Reset link SHALL lead to the view's path without any filter parameter, `q` or `page`, every other parameter kept. Values SHALL be set as text.

#### Scenario: Chips on Backlog
- **WHEN** `/backlog?priority=urgent,high&project=2&q=plan` is requested and project 2 is Launch
- **THEN** chips read "Priority is urgent, high" and "Project is Launch", the first removes to `/backlog?project=2&q=plan`, and a Reset link leads to `/backlog`

#### Scenario: The default chip on Issues
- **WHEN** `/issues` is requested
- **THEN** a chip reads "Status is open, doing, waiting, someday", its remove link leads to `/issues?status=all`, and there is no Reset link

#### Scenario: No locked chips
- **WHEN** `/backlog` and `/someday` are requested with no parameters
- **THEN** neither shows a chip or a Reset link

### Requirement: Filters update the list in place
Each value's link SHALL be boosted, so with script following it SHALL replace the list panel and the header with those the server answers for the link, put the link's address in the address bar and the browser's history, so Back returns to the view as it was, and announce its name and count as a pick does. A value chosen in the popover SHALL leave the menu and its submenu open again after the swap, with focus on the value, as `htmx-extension` describes, so several values can be chosen in a row; a chip or Reset link SHALL move focus to the new panel. Without script, following it SHALL load the page at that address.

#### Scenario: A filter in a browser
- **WHEN** Priority, then Urgent, is chosen on Backlog in a browser that runs scripts
- **THEN** only the list panel and the header change, the address is `/backlog?priority=urgent`, a history entry is added, the menu and the Priority submenu are open again with focus on Urgent, and Back returns to `/backlog` with its list
