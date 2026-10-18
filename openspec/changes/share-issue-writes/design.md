## Context

See proposal.md for why. Each of the eight commands today runs, in order: check the write's meta; check its own input where it has any (a label name, a comment body); in a transaction, find the issue (not found), touch it, which refuses a deleted issue (conflict); make its change; save the touched issue; record one changeset. The comment commands first find the comment (not found) and take its issue. `AddLabel` and `RemoveLabel` stop without saving or recording when the issue already has, or lacks, the label. `PurgeComment` saves the touched issue but records nothing, since that change would name the comment it erases.

Constraints: the Workspace runs each RPC method synchronously, with no other request interleaved; transactions are synchronous and have no savepoints; ESLint lets application code import application code but never infrastructure.

## Goals / Non-Goals

**Goals:**
- One place for "find the live issue, touch it, save it if anything changed, record the changes".
- Every refusal and its order, every result, updated time and changeset exactly as now.

**Non-Goals:**
- Moving the commands proposal.md leaves out, or bundling the transaction, clock and history for every command.
- The `HOME` threading through link refs, and the in-memory test doubles: separate follow-ups.

## Decisions

### One callback, and what it returns

```ts
// issue/application/issue-writes.ts
run<T>(op: string, issueId: IssueId, meta: CheckedMeta,
       change: (issue: Issue, now: Timestamp) => IssueWrite<T>): T

// issue/types.ts
interface IssueWrite<T> {
  readonly result: T;
  // null: nothing changed, so nothing is saved or recorded. Otherwise the
  // touched issue is saved and the changes recorded as one changeset; an
  // empty list records nothing.
  readonly changes: readonly Change[] | null;
}
```

`run` opens the transaction, finds the issue, touches it with the clock's time, calls `change`, then saves and records as `changes` says, and returns `result`. `null` and `[]` differ because `RemoveLabel` of a label the issue lacks must leave the updated time alone, while `PurgeComment` must move it. `History.record` already records nothing for an empty list, so the helper needs no third case.

Alternative: separate methods for "save and record" and "save only". Rejected: the command would choose by which method it called rather than by what happened, and `AddLabel` only knows after trying.

### Meta arrives checked

`run` takes `CheckedMeta`, and each command keeps `checkMeta(meta)` as its first line, then its input checks, then `run`. Today a bad reason is refused before a bad label name, and a bad label name before a missing issue; checking meta inside `run` would put the label name first.

### The comment is found before `run`

The three comment commands find the comment, refusing a missing one, and pass its issue id to `run`. Reading before the transaction is safe because nothing else runs during the method, and it keeps "comment not found" ahead of the issue checks, as now.

Alternative: let `run` take a function that resolves the issue id inside the transaction. Rejected: a second callback for three commands, for no change in behaviour.

### Where it lives

`issue/application/issue-writes.ts`, one class, bound as `issueTokens.writes` with the issue repository, history, transaction and clock. Label, link and comment commands take it in place of those four. It belongs to `issue/` because its rules are the issue's: live, touched, saved.

### What stays out, and why

- `AddRelation` saves a dropped duplicate derived from a touched issue; a helper saving the touched copy afterwards would undo the drop. `RemoveRelation` touches two issues. Neither fits one issue id.
- `UpdateIssue` saves the updated issue, not a touched one, and refuses a deleted issue through `update`.
- Delete, restore and purge of issues touch nothing; project commands have no issue.

### Alternatives considered for the whole change

- **An `Issue` aggregate** owning links, labels, comments and relations, loaded and saved whole. Rejected: relations and sub-trees span issues, so the hardest rules would stay outside it; every write would load and diff collections to change one row; reads gain nothing.
- **A write unit for all commands** bundling transaction, clock, history and meta. Deferred: wider, touches every command, and carries no domain rule; this change takes the part that does.

## Risks / Trade-offs

- [A refusal moves ahead of another] → Tests pin the current order for each command before any moves: bad meta, bad input, missing issue, deleted issue, and the command's own refusals.
- [The callback hides the transaction from the command] → `run`'s comment states what happens around the callback; commands still read top to bottom.
- [`null` and `[]` are easy to confuse] → The field's comment names both, and `IssueWrites`' tests cover each.

## Migration Plan

None: no schema, API or spec change. Reverting is reverting the commit.
