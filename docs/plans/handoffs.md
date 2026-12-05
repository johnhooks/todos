# Hand-offs

How a piece of work that moves between people is tracked. Worked out on 2026-12-05.
No code changes are needed to start; the one open question is at the end.

## What we want

A ticket has a due date and a chain of people who each hold the next move. The list
should show who holds it now and by when, and keep the trail of who held it before,
without anyone rewriting a row by hand each time the ball moves.

## The model

- **One todo per live ticket.** It links to the ticket and stays open until the ticket
  is done. It does not track the ticket's status; it is a pointer with a date.
- **A parent date.** When a group of tickets shares a deadline (a cycle, a release),
  each ticket's todo carries that date as `due_on`.
- **A hand-off is a sub-issue of the ticket's todo.** One line says what is asked of
  whom ("Justin: plan for X"). It is closed when the answer arrives, so the closed
  sub-issues are the trail. Nothing is overwritten.

Three kinds of sub-issue sit under a ticket:

| Kind | Status | Field | Meaning |
|---|---|---|---|
| Mine | open | none | Work the owner does |
| Theirs | waiting | `waiting_on` | Someone else holds the move |
| Owed | any | `owed_to` | The owner promised it to someone |

The parent answers "is this on track for the date?" by what is still open beneath it.
Statuses do not cascade, so a parent is closed by the owner, never by its children.

## Dates

A sub-issue has its own `due_on` only when someone commits to one. The list never
guesses a date: with none, a hand-off shows who holds it and nothing about when.

## What a run may do

Runs read Slack, Linear and GitHub and never write to them.

- Update `waiting_on` on a todo that already has one, when a thread shows the ball
  moved to someone else.
- Propose a `due_on` and a new hand-off, with the message that suggests it linked.
  The owner accepts. A run never sets a date or opens a hand-off on its own.
- Propose closing a hand-off when the reply lands. The owner confirms, as with any
  item.

## Why sub-issues and not fields on the ticket's todo

Rewriting `waiting_on` and `due_on` on one row loses who held the move before and
whether each hand-off was late; only comments would remember. A sub-issue per
hand-off keeps both, and keeps the ticket's todo a stable pointer.

## Open question

Whether a group deadline can be set on everything with a label, such as a cycle label.
Until the list supports that, a run applies it when the owner names the label and the
date. If the app should do it, it becomes an OpenSpec change and a roadmap row.
