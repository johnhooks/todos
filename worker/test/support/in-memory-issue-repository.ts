import type { IssueRepository } from "../../src/issue/domain/contracts/issue-repository";
import { Issue } from "../../src/issue/domain/issue";
import type { IssueData, IssueState } from "../../src/issue/types";
import type { IssueId, Timestamp } from "../../src/shared/types";

// In-memory adapters for testing use cases without storage. This one passes
// the same contract suite as the SQLite repository, so the two cannot drift
// apart unnoticed.

export class InMemoryIssueRepository implements IssueRepository {
  readonly #rows = new Map<IssueId, IssueState>();
  #next = 1;

  find(id: IssueId): Issue | null {
    const row = this.#rows.get(id);
    return row === undefined ? null : Issue.fromState(row);
  }

  add(data: IssueData): Issue {
    const issue = Issue.fromState({ ...data, id: this.#next++ as IssueId });
    this.#rows.set(issue.id, { ...data, id: issue.id });
    return issue;
  }

  save(issue: Issue): void {
    const { id } = issue;
    const before = this.#rows.get(id);
    if (before === undefined) {
      throw new Error(`no issue ${id} to save`);
    }
    this.#rows.set(id, {
      ...before,
      parentId: issue.parentId,
      projectId: issue.projectId,
      title: issue.title,
      notes: issue.notes,
      status: issue.status,
      priority: issue.priority,
      waitingOn: issue.waitingOn,
      owedTo: issue.owedTo,
      dueOn: issue.dueOn,
      snoozedUntil: issue.snoozedUntil,
      source: issue.source,
      updatedAt: issue.updatedAt,
      closedAt: issue.closedAt,
      deletedAt: issue.deletedAt,
    });
  }

  // markDeleted stands in for the delete use case, which is not ported yet.
  markDeleted(id: IssueId, at: Timestamp): void {
    const row = this.#rows.get(id);
    if (row !== undefined) {
      this.#rows.set(id, { ...row, deletedAt: at });
    }
  }
}
