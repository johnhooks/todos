import { ConflictError } from "../../shared/domain/conflict-error";
import type { IssueId } from "../../shared/types";
import type { RelationRepository } from "./contracts/relation-repository";
import type { Relation } from "./relation";

// RelationRules are the checks on a new relation that look past its two
// issues: one relation per pair, duplicates one level deep, and no blocking
// loop.
export class RelationRules {
  readonly #relations: RelationRepository;

  constructor(relations: RelationRepository) {
    this.#relations = relations;
  }

  // check refuses rel, phrased from issue's side, as a conflict.
  check(rel: Relation, issue: IssueId): void {
    const existing = this.#relations.between(rel.from, rel.to);
    if (existing !== null) {
      throw new ConflictError(`${existing.phrase(issue)} already; remove that relation first.`);
    }
    if (rel.kind === "blocks") this.#noLoop(rel);
    if (rel.kind === "duplicate") this.#oneLevel(rel);
  }

  // The walk keeps deleted and closed issues on the path, so restoring or
  // reopening one cannot complete a loop.
  #noLoop(rel: Relation): void {
    if (this.#relations.reaches(rel.to, rel.from)) {
      throw new ConflictError(
        `Issue ${rel.to} already blocks issue ${rel.from} through other issues, so it cannot be blocked by it.`,
      );
    }
  }

  #oneLevel(rel: Relation): void {
    const own = this.#relations.duplicateOf(rel.from);
    if (own !== null) {
      throw new ConflictError(`Issue ${rel.from} is already a duplicate of issue ${own}.`);
    }
    const original = this.#relations.duplicateOf(rel.to);
    if (original !== null) {
      throw new ConflictError(
        `Issue ${rel.to} is a duplicate of issue ${original}; mark it a duplicate of ${original} instead.`,
      );
    }
    if (this.#relations.hasDuplicates(rel.from)) {
      throw new ConflictError(
        `Issue ${rel.from} has duplicates of its own, so it cannot be marked a duplicate.`,
      );
    }
  }
}
