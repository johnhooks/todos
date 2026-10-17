import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { Change, WriteMeta } from "../../../history/types";
import type { IssueRepository } from "../../../issue/domain/contracts/issue-repository";
import type { Issue } from "../../../issue/domain/issue";
import { isClosed } from "../../../issue/domain/status";
import type { Clock } from "../../../shared/domain/contracts/clock";
import type { Transaction } from "../../../shared/domain/contracts/transaction";
import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { IssueId, Timestamp } from "../../../shared/types";
import type { RelationRepository } from "../../domain/contracts/relation-repository";
import { Relation } from "../../domain/relation";
import { RelationRules } from "../../domain/relation-rules";

export class AddRelation {
  readonly #relations: RelationRepository;
  readonly #rules: RelationRules;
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
    this.#rules = new RelationRules(relations);
    this.#issues = issues;
    this.#history = history;
    this.#tx = tx;
    this.#clock = clock;
  }

  // execute relates issueId to otherId as kind, read from issueId's side:
  // blocks, blocked_by, related or duplicate_of. Marking an open or waiting
  // issue a duplicate drops it in the same write.
  execute(issueId: IssueId, kind: string, otherId: IssueId, meta: WriteMeta = {}): void {
    const checked = checkMeta(meta);
    const rel = Relation.of(issueId, kind, otherId);
    this.#tx.run(() => {
      const now = this.#clock.now();
      const [issue, other] = [this.#live(issueId, now), this.#live(otherId, now)];
      this.#rules.check(rel, issueId);
      this.#relations.add(rel, now);
      this.#issues.save(issue);
      this.#issues.save(other);
      const changes: Change[] = rel.changes("relation_added");
      // A duplicate is marked from its own side, so it is always issue.
      if (rel.kind === "duplicate") {
        const dropped = this.#drop(issue, now);
        if (dropped !== null) changes.push(dropped);
      }
      this.#history.record("add_relation", now, checked, changes);
    });
  }

  // #live loads the issue touched, refusing a missing or deleted one.
  #live(id: IssueId, now: Timestamp): Issue {
    const issue = this.#issues.find(id);
    if (issue === null) {
      throw new NotFoundError(`Issue ${id} does not exist.`);
    }
    return issue.touch(now);
  }

  // #drop drops an open or waiting duplicate as an update would, so its closed
  // time and snooze follow the same rules.
  #drop(duplicate: Issue, now: Timestamp): Change | null {
    if (isClosed(duplicate.status)) return null;
    const changed = duplicate.update({ status: "dropped" }, now);
    if (changed === null) return null;
    this.#issues.save(changed.issue);
    return { kind: "issue_updated", issueId: duplicate.id, fields: changed.fields };
  }
}
