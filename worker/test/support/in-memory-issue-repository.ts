import type { IssueRepository } from "../../src/issue/domain/contracts/issue-repository";
import { Issue } from "../../src/issue/domain/issue";
import type { IssueData, IssueState } from "../../src/issue/types";
import type { IssueId, ProjectId, Timestamp } from "../../src/shared/types";

// In-memory adapters for testing use cases without storage. This one passes
// the same contract suite as the SQLite repository, so the two cannot drift
// apart unnoticed.

export class InMemoryIssueRepository implements IssueRepository {
  readonly #rows = new Map<IssueId, IssueState>();
  readonly #deletedWith = new Map<IssueId, IssueId>();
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

  subtree(root: IssueId): IssueId[] {
    const out = [root];
    for (let i = 0; i < out.length; i++) {
      for (const row of this.#rows.values()) {
        if (row.parentId === out[i] && !out.includes(row.id)) out.push(row.id);
      }
    }
    return out.sort((a, b) => a - b);
  }

  markDeleted(ids: readonly IssueId[], at: Timestamp, root: IssueId): IssueId[] {
    const marked = ids.filter((id) => this.#rows.get(id)?.deletedAt === null);
    for (const id of marked) {
      this.#set(id, { deletedAt: at });
      this.#deletedWith.set(id, root);
    }
    return [...marked].sort((a, b) => a - b);
  }

  markRestored(ids: readonly IssueId[], root: IssueId): IssueId[] {
    const deletedWith = this.#deletedWith.get(root);
    const restored = ids.filter(
      (id) => deletedWith !== undefined && this.#deletedWith.get(id) === deletedWith,
    );
    for (const id of restored) {
      this.#set(id, { deletedAt: null });
      this.#deletedWith.delete(id);
    }
    return [...restored].sort((a, b) => a - b);
  }

  clearProject(projectId: ProjectId, at: Timestamp): IssueId[] {
    const held = [...this.#rows.values()].filter((r) => r.projectId === projectId).map((r) => r.id);
    for (const id of held) this.#set(id, { projectId: null, updatedAt: at });
    return held.sort((a, b) => a - b);
  }

  purge(ids: readonly IssueId[]): void {
    for (const id of ids) {
      this.#rows.delete(id);
      this.#deletedWith.delete(id);
    }
  }

  #set(id: IssueId, change: Partial<IssueState>): void {
    const row = this.#rows.get(id);
    if (row !== undefined) this.#rows.set(id, { ...row, ...change });
  }
}
