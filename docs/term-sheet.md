# Term sheet: Todos vocabulary

Shared meanings for business logic, interfaces, agents, and future plans. Use these
terms consistently when discussing or proposing behavior.

The [OpenSpec specifications](../openspec/specs/) define implemented contracts.
This document explains the vocabulary; it does not introduce new fields or
features. Terms marked **planned** or **future** are not implemented behavior.
Change proposals should update these definitions when their meaning changes.

## 1. Commitments and work

**Owner**: the single person whose commitments this application manages. People
recorded in the app are contacts, not additional application users.

**Issue**: the application's record of an action, follow-up, or outcome the owner
intends to do or see through, or is considering as a Someday possibility. Also
called an item, task, or todo in conversation.
Use issue in schema and API discussions. It can track the owner's work or the
owner's responsibility to help someone else's work progress.

**Commitment**: the action or outcome the owner has accepted responsibility for.
Its scope determines completion. Reviewing a PR, getting it queued for QA, and
seeing it through delivery are different commitments even when they reference
the same PR. Commitment is a domain meaning, not a separate stored entity.

**Next action**: the next concrete step that advances a commitment. It can change
while the issue remains the same. There is no dedicated next-action field today.

**Completion condition**: what would satisfy the commitment. It may require the
owner's judgment or verifiable external evidence. There is no structured
completion-condition field or general automatic-completion engine today.

**Linked work**: a PR, ticket, thread, or other external work referenced by an
issue. It provides context and evidence; it does not define the personal
commitment by itself. A merged PR does not finish an outstanding verification
task, and a submitted review can finish a review task before the PR merges.

**External stage**: where linked work is in its own process, such as awaiting
review or in QA. It is distinct from the issue's status. Automatic stage refresh
and workflow transitions are future capabilities, not current guarantees.

## 2. People and responsibility

**Person**: a contact associated with work. A person can have multiple service
identities, such as email addresses or GitHub accounts.

**Identity**: a service-specific identifier belonging to one person. Several
identities can identify the same person across or within services.

**Owed to** (`owed_to`): the people to whom the owner owes the action or outcome.
They need not be the authors, assignees, or people doing the next step. This
relationship is independent of status and remains when the issue closes.

**Waiting on** (`waiting_on`): the people whose next move the owner is waiting
for. A waiting issue must name at least one person. Moving out of waiting clears
this relationship. An issue can be owed to one person and wait on another, or be
owed to and wait on the same person.

**Assignee**: someone assigned work in an external system. Do not use this as a
synonym for owed-to or waiting-on. Todos currently has no general issue-assignee
field; an external assignment does not automatically establish either role.

## 3. Status and availability

**Open** (`open`): unfinished work that has not started or has been put back
into the queue, distinct from doing and waiting. Open does not guarantee it is
actionable: it may be blocked or snoozed.

**Doing** (`doing`): work currently in hand, whether performed by the owner or
an agent on the owner's behalf. Setting doing picks the issue for Today, retains
an existing pick's original date, and clears snooze. A doing issue cannot be
unpicked or snoozed while remaining doing. Moving to open or waiting stops doing
but keeps the pick; closing or moving to someday clears it. Multiple issues may be doing at once.
An external PR's stage alone does not establish that this commitment is doing.

**Time doing**: elapsed wall-clock time derived from history while an issue is
doing and not deleted. It includes the current stretch through the time of the
read. Deleting ends a stretch; restoring an issue still doing starts another.
This is not a measured effort estimate: leaving an issue doing overnight counts
that time, and simultaneous doing issues each accumulate time independently.

**Waiting** (`waiting`): an unfinished commitment whose next move belongs to the
named people. The owner may still choose to follow up on it today.

**Done** (`done`): the commitment has been satisfied. Agents mark it done only
when the owner says so, or linked work verifiably fulfills the entire commitment
with nothing further required.

**Dropped** (`dropped`): the commitment is no longer being pursued. Dropped does
not claim that the work was completed successfully.

**Closed**: the collective term for done or dropped. It is not another status.
Closing clears a Today pick and snooze. Reopening does not restore the old pick;
reopening directly into doing creates a new pick.

**Deleted**: a record hidden through soft deletion, normally because it should
not have existed. Deletion is separate from status and can be restored. Use
dropped for valid commitments that no longer matter. **Purge** permanently
removes a deleted record under the store's deletion rules.

**Blocked**: derived from a dependency on another live issue that is open, doing, or
waiting, or someday. It is not a status. Waiting names people; blocked names prerequisite
issues. Neither should be inferred solely from the other.

**Priority**: relative importance: urgent, high, medium, low, or none. Priority
does not select an item for Today or assign a deadline.

## 4. Lists and attention

**View**: a query over records, with filters, sorting, and pagination. Lists show
the same underlying issues; moving between views does not copy an issue.

**Default issue list**: currently includes live open, doing, and waiting issues
that are not snoozed. It includes Today picks. It is not a dedicated Backlog view.

**Today**: issues selected for attention, either by an explicit pick or by
starting work with doing. It can contain open, doing, and waiting issues. A
Today pick alone does not mean work has started. A deadline or snooze return does
not automatically select an item. Picking and snoozing clear each other, but a
doing issue must leave doing before it can be snoozed or unpicked.

**Next**: the Today page's group of picked issues that are not doing, including
waiting picks. When something is doing, the page groups Doing before Next. Next
is not a status or the backlog, and membership does not guarantee readiness.

**Carry-over**: a Today pick retained from an earlier day. It remains selected
until unpicked, snoozed, set aside as someday, or closed; midnight does not silently reset the list.
Doing must stop before unpicking or snoozing. Carry-over does not itself mean
overdue.

**Backlog**: committed work not selected for Today. `/backlog` shows live open,
unsnoozed issues not picked for Today, including blocked issues. Waiting, doing,
someday and closed work are excluded. Backlog is a view, not a status, and
membership does not guarantee readiness to act.

**Someday** (`someday`): possible work the owner has not committed to doing.
`/someday` shows these issues and their direct live blocks targets. Setting work
aside clears its pick, snooze, waiting-on and closed time, but retains its deadline,
owed-to people and other context. It remains unfinished and can block other work.
Promotion to open does not pick it. Related issues never move automatically.
An undated issue is not automatically Someday, and snooze is a different concept.

Both pages support search, project and person filters and 30 rows per page. Today
remains unpaged. Navigation, filters and paging are read-only; browser actions and
scheduling remain future work.

**Upcoming (planned view)**: attention across future days, potentially including
deadlines, snooze returns, and project targets. Future planned work should remain
visibly distinct from those existing dates.

**Logbook (planned view)**: a view of closed commitments over time, distinguishing
done from dropped. It is not the same as the full change history.

## 5. Dates and scheduling

| Term | Meaning | Current representation |
|---|---|---|
| Due date / hard deadline | The date by which the commitment needs to be satisfied | Optional issue `due_on`, a date without a time |
| Planned day | The day the owner intends to work on something; an intention that can change | Future concept; no dedicated field |
| Snooze until | Hide an unfinished item from ordinary lists until a date | `snoozed_until`; on that date it becomes visible without becoming a Today pick |
| Today pick date | When the current selection for Today was made | `today_since`; supports carry-over, not general future scheduling |
| Project target | The project's intended target date | Optional project `target_on`; does not assign deadlines to its issues |
| Scheduled block | A reserved start and end for a work session | Future concept; an issue could have several sessions |

**Overdue**: an unfinished commitment whose due date has passed. Reserve this term
for missed deadlines, not an old Today pick or a missed intended work session.
Due dates currently have day precision, not an hour-level cutoff.

**Calendar event (future)**: an event managed in a calendar service that may be
associated with an issue. The discussed relationship is one issue to many
events, with each associated event belonging to at most one issue. An event's end
does not complete the issue, and moving it does not change the issue's deadline.
Calendar integration is deferred while the core todo workflow is evaluated.

## 6. Organization and context

**Project**: a grouping of issues with its own status and optional target date.
Project progress and issue status are separate concepts.

**Sub-issue**: an issue with a parent, used to break work into independently
tracked parts. Parent and child statuses do not automatically cascade.

**Link**: a reference to external context, such as a URL or file path. Linking a
PR does not promise that its state is synchronized or establish completion rules.

**Relation**: a connection between issues: blocks, related, or duplicate-of.
Use this term for issue-to-issue relationships, distinct from external links.

**Notes**: editable context on a record, the owner's description of it.
**Comments** are separate timestamped entries on an issue: what happened, such as
a pull request merging. A comment added with an update is **attached** to that
change and explains it; any other is **free**. Comments can be edited, and history
keeps the old text. **History** records application mutations and their origin;
it is not an external PR activity feed. An issue's **trail** is its history read
as one list, with its comments.

## 7. Where definitions become behavior

Use this term sheet when writing plans, UI text, tool descriptions, and change
proposals. Put exploration in `docs/plans/`, ordering in the
[roadmap](roadmap.md), and scoped near-term implementation in OpenSpec changes.
Main OpenSpec specs remain the authority for implemented behavior. A future term
here does not authorize implementation or assert that a feature already exists.

Relevant contracts: [issues](../openspec/specs/todo-store/spec.md),
[people](../openspec/specs/people/spec.md),
[projects](../openspec/specs/projects/spec.md),
[relations](../openspec/specs/issue-relations/spec.md), and
[views](../openspec/specs/list-query/spec.md).
