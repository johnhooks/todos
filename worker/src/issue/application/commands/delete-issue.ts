import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { WriteMeta } from "../../../history/types";
import type { Clock } from "../../../shared/domain/contracts/clock";
import type { Transaction } from "../../../shared/domain/contracts/transaction";
import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { IssueId } from "../../../shared/types";
import type { IssueRepository } from "../../domain/contracts/issue-repository";

export class DeleteIssue {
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

  // execute marks the issue and its live sub-issues, at any depth, deleted at
  // one time. What they hold stays, for a restore.
  execute(id: IssueId, meta: WriteMeta = {}): void {
    const checked = checkMeta(meta);
    this.#tx.run(() => {
      const issue = this.#issues.find(id);
      if (issue === null) {
        throw new NotFoundError(`Issue ${id} does not exist.`);
      }
      issue.assertLive();
      const now = this.#clock.now();
      const marked = this.#issues.markDeleted(this.#issues.subtree(id), now, id);
      this.#history.record(
        "delete_issue",
        now,
        checked,
        marked.map((issueId) => ({ kind: "issue_deleted", issueId })),
      );
    });
  }
}
