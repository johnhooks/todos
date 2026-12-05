## ADDED Requirements

### Requirement: The Done and dropped fold stays open across a swap
When a request htmx made is answered with Today's list panel, and the Done and dropped fold was open before the swap, it SHALL be open in the new panel, before the page is next drawn, so a pick, a status or priority change or a filter does not fold it. A fold that was closed SHALL stay closed, and a page loaded without script SHALL draw it folded.

#### Scenario: Open across a pick
- **WHEN** the Done and dropped fold is opened on Today and an issue is then picked or unpicked in a browser that runs scripts
- **THEN** the new panel's fold is open

#### Scenario: Closed stays closed
- **WHEN** the fold is closed and an issue is marked done from Today in a browser that runs scripts
- **THEN** the new panel's fold is closed and its count has grown by one
