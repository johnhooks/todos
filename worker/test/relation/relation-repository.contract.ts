import { expect } from "vitest";
import type { RelationRepository } from "../../src/relation/domain/contracts/relation-repository";
import { Relation } from "../../src/relation/domain/relation";
import type { IssueId, Timestamp } from "../../src/shared/types";

const at = "2026-10-14T09:00:00Z" as Timestamp;
const id = (n: number) => n as IssueId;
const blocks = (a: number, b: number) => Relation.of(id(a), "blocks", id(b));

// The behaviour every RelationRepository must have, on issues 1 to 6.
export const relationRepositoryContract: Record<string, (repo: RelationRepository) => void> = {
  "finds a relation from either end": (repo) => {
    repo.add(Relation.of(id(2), "related", id(1)), at);
    for (const [a, b] of [
      [1, 2],
      [2, 1],
    ] as const) {
      expect(repo.between(id(a), id(b))).toMatchObject({ from: 1, to: 2, kind: "related" });
    }
    expect(repo.between(id(1), id(3))).toBeNull();
  },

  "removes a relation": (repo) => {
    repo.add(blocks(1, 2), at);
    const found = repo.between(id(1), id(2));
    if (found === null) throw new Error("expected the relation");
    repo.remove(found);
    expect(repo.between(id(1), id(2))).toBeNull();
  },

  "knows duplicates from either side": (repo) => {
    repo.add(Relation.of(id(1), "duplicate_of", id(2)), at);
    expect(repo.duplicateOf(id(1))).toBe(2);
    expect(repo.duplicateOf(id(2))).toBeNull();
    expect(repo.hasDuplicates(id(2))).toBe(true);
    expect(repo.hasDuplicates(id(1))).toBe(false);
  },

  "reaches along blocks relations only, in their direction": (repo) => {
    repo.add(blocks(1, 2), at);
    repo.add(blocks(2, 3), at);
    repo.add(Relation.of(id(3), "related", id(4)), at);
    expect(repo.reaches(id(1), id(3))).toBe(true);
    expect(repo.reaches(id(3), id(1))).toBe(false);
    expect(repo.reaches(id(1), id(4))).toBe(false);
  },

  "ends a walk through a loop": (repo) => {
    repo.add(blocks(1, 2), at);
    repo.add(blocks(2, 3), at);
    repo.add(Relation.stored(id(3), id(1), "blocks"), at);
    expect(repo.reaches(id(1), id(4))).toBe(false);
  },
};
