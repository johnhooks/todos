## ADDED Requirements

### Requirement: The selected issue
With the extension active on a view's page, choosing an issue to select, a row's title or the issue panel's parent, sub-issue or relation, SHALL mark that issue's row as the selected one, and take the mark from the row that had it, in the same task, before the request is sent; if the request gets no answer or an error answer, the marks SHALL return to the rows that had them. The extension SHALL know which issue is selected from the page's own panel, which names its issue only when it was selected on the page, and SHALL send it as the header `Todos-Issue` on every request from the page, so the server draws the panel and the row's mark on it; with none selected, as after a page load, it SHALL send none. While a selection's answer is outstanding past 150 ms, the extension SHALL mark the panel as waiting, which the stylesheet dims without motion. It SHALL NOT find either by a styling class.

#### Scenario: Marked at once
- **WHEN** issue 7 is selected on Backlog and issue 12's title is chosen in a browser that runs scripts
- **THEN** issue 12's row is marked and issue 7's is not before the answer arrives, and they stay so once it arrives

#### Scenario: A choice that fails
- **WHEN** issue 7 is selected and issue 12's title is chosen while the server does not answer
- **THEN** the notice opens and issue 7's row is marked again, issue 12's not

#### Scenario: Named on a list request
- **WHEN** issue 7 is selected and a filter is chosen
- **THEN** the filter's request carries `Todos-Issue: 7`
