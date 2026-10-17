import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { WriteMeta } from "../../../history/types";
import type { ProjectRepository } from "../../../project/domain/contracts/project-repository";
import type { Clock } from "../../../shared/domain/contracts/clock";
import type { Transaction } from "../../../shared/domain/contracts/transaction";
import { InvalidError } from "../../../shared/domain/invalid-error";
import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { IssueId } from "../../../shared/types";
import type { IssueRepository } from "../../domain/contracts/issue-repository";
import type { IssuePatch } from "../../types";

export class UpdateIssue {
  readonly #issues: IssueRepository;
  readonly #projects: ProjectRepository;
  readonly #history: History;
  readonly #tx: Transaction;
  readonly #clock: Clock;

  constructor(
    issues: IssueRepository,
    projects: ProjectRepository,
    history: History,
    tx: Transaction,
    clock: Clock,
  ) {
    this.#issues = issues;
    this.#projects = projects;
    this.#history = history;
    this.#tx = tx;
    this.#clock = clock;
  }

  // execute returns whether anything changed; a patch that changes nothing
  // writes nothing, not even the updated time.
  execute(id: IssueId, patch: IssuePatch, meta: WriteMeta = {}): boolean {
    const checked = checkMeta(meta);
    return this.#tx.run(() => {
      const issue = this.#issues.find(id);
      if (issue === null) {
        throw new NotFoundError(`Issue ${id} does not exist.`);
      }
      const now = this.#clock.now();
      const change = issue.update(patch, now);
      if (change === null) {
        return false;
      }
      if (patch.parentId != null && patch.parentId !== issue.parentId) {
        this.#checkParent(id, patch.parentId);
      }
      if (patch.projectId != null && patch.projectId !== issue.projectId) {
        const project = this.#projects.find(patch.projectId);
        if (project === null) {
          throw new InvalidError("project_id", `Project ${patch.projectId} does not exist.`);
        }
        project.assertLive();
      }
      this.#issues.save(change.issue);
      this.#history.record("update_issue", now, checked, [
        { kind: "issue_updated", issueId: id, fields: change.fields },
      ]);
      return true;
    });
  }

  // #checkParent refuses a parent that is missing, deleted, or the issue
  // itself or one of its sub-issues, which would make the issue its own
  // ancestor.
  #checkParent(id: IssueId, parentId: IssueId): void {
    if (parentId === id) {
      throw new InvalidError("parent_id", "An issue cannot be its own parent.");
    }
    const parent = this.#issues.find(parentId);
    if (parent === null) {
      throw new InvalidError("parent_id", `Parent issue ${parentId} does not exist.`);
    }
    parent.assertLive();
    if (this.#issues.subtree(id).includes(parentId)) {
      throw new InvalidError(
        "parent_id",
        `Issue ${parentId} is a sub-issue of issue ${id}, so it cannot be its parent.`,
      );
    }
  }
}
