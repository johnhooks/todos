import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { WriteMeta } from "../../../history/types";
import type { IssueRepository } from "../../../issue/domain/contracts/issue-repository";
import type { Clock } from "../../../shared/domain/contracts/clock";
import type { Transaction } from "../../../shared/domain/contracts/transaction";
import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { IssueId } from "../../../shared/types";
import type { LabelRepository } from "../../domain/contracts/label-repository";
import { labelName } from "../../domain/label";

export class RemoveLabel {
  readonly #labels: LabelRepository;
  readonly #issues: IssueRepository;
  readonly #history: History;
  readonly #tx: Transaction;
  readonly #clock: Clock;

  constructor(
    labels: LabelRepository,
    issues: IssueRepository,
    history: History,
    tx: Transaction,
    clock: Clock,
  ) {
    this.#labels = labels;
    this.#issues = issues;
    this.#history = history;
    this.#tx = tx;
    this.#clock = clock;
  }

  // execute keeps the label for other issues. Removing a label the issue does
  // not have changes nothing and returns false.
  execute(issueId: IssueId, name: string, meta: WriteMeta = {}): boolean {
    const checked = checkMeta(meta);
    const wanted = labelName(name);
    return this.#tx.run(() => {
      const issue = this.#issues.find(issueId);
      if (issue === null) {
        throw new NotFoundError(`Issue ${issueId} does not exist.`);
      }
      const now = this.#clock.now();
      const touched = issue.touch(now);
      const label = this.#labels.findByName(wanted);
      if (label === null) {
        throw new NotFoundError(`Label "${wanted}" does not exist.`);
      }
      if (!this.#labels.detach(issueId, label.id)) {
        return false;
      }
      this.#issues.save(touched);
      this.#history.record("remove_label", now, checked, [
        { kind: "label_removed", issueId, fields: { label: [label.name, null] } },
      ]);
      return true;
    });
  }
}
