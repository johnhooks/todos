## MODIFIED Requirements

### Requirement: The four views
There SHALL be four views, in this order:

| View | Route | Locked filters | Default filters | Order |
|---|---|---|---|---|
| Today | `/today` | picked for today | none | Doing, then Next, as Today does now |
| Backlog | `/backlog` | status open, not picked | not snoozed | the store's default |
| Someday | `/someday` | status someday | not snoozed | the store's default |
| Issues | `/issues` | none | status open, doing, waiting or someday; snoozed or not | the store's default |

Today, Backlog and Someday SHALL keep the membership, order, grouping, paging, rows and actions they had before this change. Issues SHALL list snoozed issues as well as unsnoozed ones. Backlog's and Someday's "not snoozed" and Issues' "snoozed or not" SHALL be the defaults the Show snoozed toggle of `view-display` replaces; no other parameter SHALL reach them.

#### Scenario: Issues membership
- **WHEN** open, open and picked, doing, waiting, snoozed open, someday, done, dropped and deleted issues exist and `/issues` is requested
- **THEN** it lists the open, picked, doing, waiting, snoozed and someday issues and not the done, dropped or deleted ones

#### Scenario: Waiting without a pick is found
- **WHEN** a waiting issue is not picked for today
- **THEN** it is on no page but Issues, and Issues lists it

#### Scenario: Snoozed is a default
- **WHEN** an open issue snoozed until a later day exists and `/backlog` and `/backlog?snoozed=show` are requested
- **THEN** the first does not list it and the second does
