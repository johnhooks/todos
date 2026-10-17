import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { WriteMeta } from "../../../history/types";
import { ConflictError } from "../../../shared/domain/conflict-error";
import type { Clock } from "../../../shared/domain/contracts/clock";
import type { Transaction } from "../../../shared/domain/contracts/transaction";
import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { IssueId } from "../../../shared/types";
import type { IssueRepository } from "../../domain/contracts/issue-repository";

export class RestoreIssue {
  readonly #issues: IssueRepository;
  readonly #history: History;
  readonly #tx: Transaction;
  readonly #clock: Clock;

  constructor(issues: IssueRepository, history: History, tx: Transaction, clock: Clock) {
    this.#issues = issues;
    this.#history = history;
    this.#tx = tx;
    this.#clock = clock;
  }

  // execute brings back the issue and the sub-issues deleted with it, never
  // one under a parent that is still deleted.
  execute(id: IssueId, meta: WriteMeta = {}): void {
    const checked = checkMeta(meta);
    this.#tx.run(() => {
      const issue = this.#issues.find(id);
      if (issue === null) {
        throw new NotFoundError(`Issue ${id} does not exist.`);
      }
      issue.assertDeleted();
      if (issue.parentId !== null && this.#issues.find(issue.parentId)?.deleted === true) {
        throw new ConflictError(
          `Issue ${id} is under deleted issue ${issue.parentId}; restore that first.`,
        );
      }
      const restored = this.#issues.markRestored(this.#issues.subtree(id), id);
      this.#history.record(
        "restore_issue",
        this.#clock.now(),
        checked,
        restored.map((issueId) => ({ kind: "issue_restored", issueId })),
      );
    });
  }
}
