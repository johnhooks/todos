## ADDED Requirements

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
A page SHALL show an issue's priority as an icon. Low, medium and high SHALL be three rising bars, with one, two or all three solid and those above the level drawn faintly. Urgent SHALL be an exclamation mark in a square lit in the accent. The icon SHALL be drawn in the page itself, loading nothing, and hidden from a screen reader. The priority's name SHALL stay in the page as text, for a screen reader, and show on hover.

#### Scenario: Priority as an icon
- **WHEN** issues are picked with priority urgent, high, medium and low, and one with none, and `GET /today` is requested
- **THEN** each row with a priority holds one icon, the bars for low, medium and high and the exclamation mark for urgent, hidden from a screen reader, and the priority's name as text, and the row with none holds no icon
