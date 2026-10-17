import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { WriteMeta } from "../../../history/types";
import type { IssueRepository } from "../../../issue/domain/contracts/issue-repository";
import type { Clock } from "../../../shared/domain/contracts/clock";
import type { Transaction } from "../../../shared/domain/contracts/transaction";
import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { IssueId } from "../../../shared/types";
import type { RelationRepository } from "../../domain/contracts/relation-repository";

export class RemoveRelation {
  readonly #relations: RelationRepository;
  readonly #issues: IssueRepository;
  readonly #history: History;
  readonly #tx: Transaction;
  readonly #clock: Clock;

  constructor(
    relations: RelationRepository,
    issues: IssueRepository,
    history: History,
    tx: Transaction,
    clock: Clock,
  ) {
    this.#relations = relations;
    this.#issues = issues;
    this.#history = history;
    this.#tx = tx;
    this.#clock = clock;
  }

  // execute removes whatever relation two issues have, given in either order.
  // Neither issue's status changes, so a dropped duplicate stays dropped.
  execute(a: IssueId, b: IssueId, meta: WriteMeta = {}): void {
    const checked = checkMeta(meta);
    this.#tx.run(() => {
      const now = this.#clock.now();
      const touched = [a, b].map((id) => {
        const issue = this.#issues.find(id);
        if (issue === null) {
          throw new NotFoundError(`Issue ${id} does not exist.`);
        }
        return issue.touch(now);
      });
      const rel = this.#relations.between(a, b);
      if (rel === null) {
        throw new NotFoundError(`Issues ${a} and ${b} are not related.`);
      }
      this.#relations.remove(rel);
      for (const issue of touched) this.#issues.save(issue);
      this.#history.record("remove_relation", now, checked, rel.changes("relation_removed"));
    });
  }
}
