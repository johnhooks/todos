# Todos

John's personal todo list: the commitments, follow-ups and loose ends that come out of
reviews, investigations and conversations, each linked to the PR, ticket or thread it
came from. It is a work queue, not a document store.

The plan, phases and next change are in `docs/roadmap.md`; each change is tracked with
OpenSpec under `openspec/`.

The real list is the database at `~/.local/share/todos/todos.db`. Set `TODOS_DB` to a
scratch file on every `./todos` call when trying the binary; unset, it opens and
migrates the real one.

`tmp/` is not in source control and holds personal context: notes, the original design
(`tmp/todos-design.md`), `tmp/HANDOFF.md`, and `tmp/demo/`, whose `seed.sh` builds the
made-up list the screenshots in `docs/images` are taken from. Read the handoff first if
it exists. Nothing with real tasks, names, tickets or PRs goes outside `tmp/`.

## Relation to ../ideas

`~/Projects/ideas` holds documents: plans, proposals, meeting notes, task drafts and the
`visible/` digests. This project holds actions.

- An item may link to a file in `ideas/` (for example a plan or a task draft). Link to
  it; never copy its content here.
- A plan in `ideas/` that grows a checklist of personal actions should have those
  actions here, with a link back to the plan.
- `ideas/` rules still apply to anything done in that repo: Slack and GitHub are
  read-only there, and `visible/` is read-only everywhere.

## Testing

Run `make check` before committing, with Go's test cache on. The cache reruns a
package whenever its code or a dependency changes, so a cached pass is a real
pass. Do not clear it or pass `-count=1` to make sure; only to time a cold run
or chase a flaky test.

Before writing, changing or deleting a test, read `docs/testing.md`. These rules
always apply:

- Test behaviour through a package's surface, against real SQLite and our own
  server. Fake only what we do not own (GitHub, Linear, sign-in), the clock, or a
  failure the real thing cannot produce on demand.
- Test each behaviour once, in the layer that owns it. The command line and the API
  never test a store rule again.
- A test must catch a regression nothing else catches. Break the code it guards to
  check; fix or delete a test that still passes.
- Coverage is not a goal. No tests of trivial getters, the standard library or a
  dependency.

## Errors

Before adding an error or an error code, read `docs/errors.md`.

## Pages

Before changing a template (a `.templ` file) or the stylesheet in `internal/web`,
read `docs/design-system.md`, and check the change on `/design` in light and dark.
Try a new part as an experiment (`experiment_<name>.templ`) before building it.

## Rules for agents

- Add an item when John commits to a follow-up, or when a session leaves something he
  must do later. Link the source (PR, Linear issue, Slack thread, file) and keep the
  title to one line that says what to do.
- Use `Waiting on: <person>` when the next move belongs to someone else.
- Do not mark an item done unless John says so, or the linked work is verifiably
  finished (PR merged, ticket closed) and the item said nothing more was needed.
- Refreshing status reads Linear, Slack and GitHub; it never writes to them. Writes to
  Linear still need John to ask, as in `ideas/`.
- No em dashes; write "section 11.3", not `§`. Keep entries short.
