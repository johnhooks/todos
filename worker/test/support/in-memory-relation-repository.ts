import type { RelationRepository } from "../../src/relation/domain/contracts/relation-repository";
import type { Relation } from "../../src/relation/domain/relation";
import type { IssueId } from "../../src/shared/types";

export class InMemoryRelationRepository implements RelationRepository {
  readonly relations: Relation[] = [];

  between(a: IssueId, b: IssueId): Relation | null {
    return (
      this.relations.find((r) => (r.from === a && r.to === b) || (r.from === b && r.to === a)) ??
      null
    );
  }

  duplicateOf(id: IssueId): IssueId | null {
    return this.relations.find((r) => r.kind === "duplicate" && r.from === id)?.to ?? null;
  }

  hasDuplicates(id: IssueId): boolean {
    return this.relations.some((r) => r.kind === "duplicate" && r.to === id);
  }

  reaches(from: IssueId, to: IssueId): boolean {
    const seen = new Set([from]);
    const queue = [from];
    for (let id = queue.shift(); id !== undefined; id = queue.shift()) {
      if (id === to) return true;
      for (const r of this.relations) {
        if (r.kind === "blocks" && r.from === id && !seen.has(r.to)) {
          seen.add(r.to);
          queue.push(r.to);
        }
      }
    }
    return false;
  }

  add(relation: Relation): void {
    this.relations.push(relation);
  }

  remove(relation: Relation): void {
    this.relations.splice(this.relations.indexOf(relation), 1);
  }

  purgeIssues(issueIds: readonly IssueId[]): void {
    const kept = this.relations.filter(
      (r) => !issueIds.includes(r.from) && !issueIds.includes(r.to),
    );
    this.relations.splice(0, this.relations.length, ...kept);
  }
}
