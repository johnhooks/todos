import { describe, expect, it } from "vitest";
import { Relation } from "../../src/relation/domain/relation";
import { RelationRules } from "../../src/relation/domain/relation-rules";
import type { IssueId } from "../../src/shared/types";
import { fails } from "../support/errors";
import { InMemoryRelationRepository } from "../support/in-memory-relation-repository";

const id = (n: number) => n as IssueId;
const rel = (a: number, kind: string, b: number) => Relation.of(id(a), kind, id(b));

describe("a relation", () => {
  it.each([
    [2, "blocks", 1, { from: 2, to: 1, kind: "blocks" }],
    [2, "blocked_by", 1, { from: 1, to: 2, kind: "blocks" }],
    [2, "related", 1, { from: 1, to: 2, kind: "related" }],
    [2, "duplicate_of", 1, { from: 2, to: 1, kind: "duplicate" }],
  ])("is stored in one spelling: %i %s %i", (a, kind, b, want) => {
    expect(rel(a, kind, b)).toMatchObject(want);
  });

  it("reads from each side", () => {
    const r = rel(1, "duplicate_of", 2);
    expect([r.side(id(1)), r.side(id(2))]).toEqual(["duplicate_of", "duplicated_by"]);
    expect(r.phrase(id(2))).toBe("Issue 2 is duplicated by issue 1");
    expect(rel(1, "blocked_by", 2).phrase(id(1))).toBe("Issue 1 is blocked by issue 2");
    expect(rel(4, "related", 3).phrase(id(4))).toBe("Issue 4 is related to issue 3");
  });

  it("records a change on each issue, from its own side", () => {
    expect(rel(1, "blocks", 2).changes("relation_removed")).toEqual([
      {
        kind: "relation_removed",
        issueId: 1,
        relatedId: 2,
        fields: { relation: ["blocks", null] },
      },
      {
        kind: "relation_removed",
        issueId: 2,
        relatedId: 1,
        fields: { relation: ["blocked_by", null] },
      },
    ]);
  });

  it.each(["depends", "duplicated_by", ""])("refuses the kind %j", (kind) => {
    expect(fails(() => rel(1, kind, 2))).toMatchObject({
      code: "invalid",
      field: "kind",
      message: "A relation must be blocks, blocked_by, related or duplicate_of.",
    });
  });

  it("refuses an issue related to itself", () => {
    expect(fails(() => rel(1, "related", 1))).toMatchObject({
      code: "invalid",
      field: "related_id",
      message: "An issue cannot be related to itself.",
    });
  });
});

describe("the relation rules", () => {
  const rules = (...existing: Relation[]) => {
    const repo = new InMemoryRelationRepository();
    for (const r of existing) repo.add(r);
    return new RelationRules(repo);
  };

  it("allow one relation per pair, phrased from the asking side", () => {
    const r = rules(rel(1, "blocks", 2));
    expect(
      fails(() => {
        r.check(rel(2, "related", 1), id(2));
      }),
    ).toMatchObject({
      code: "conflict",
      message: "Issue 2 is blocked by issue 1 already; remove that relation first.",
    });
    expect(
      fails(() => {
        r.check(rel(1, "blocks", 2), id(1));
      }).message,
    ).toBe("Issue 1 blocks issue 2 already; remove that relation first.");
  });

  it("refuse a blocking loop, from either side", () => {
    const r = rules(rel(1, "blocks", 2), rel(2, "blocks", 3));
    expect(
      fails(() => {
        r.check(rel(3, "blocks", 1), id(3));
      }),
    ).toMatchObject({
      code: "conflict",
      message:
        "Issue 1 already blocks issue 3 through other issues, so it cannot be blocked by it.",
    });
    expect(
      fails(() => {
        r.check(rel(1, "blocked_by", 3), id(1));
      }).code,
    ).toBe("conflict");
  });

  it("allow two blockers of one issue, and a related pair across a chain", () => {
    expect(() => {
      rules(rel(1, "blocks", 3)).check(rel(2, "blocks", 3), id(2));
    }).not.toThrow();
    const chain = rules(rel(1, "blocks", 2), rel(2, "blocks", 3));
    expect(() => {
      chain.check(rel(3, "related", 1), id(3));
    }).not.toThrow();
  });

  it("keep duplicates one level deep", () => {
    expect(
      fails(() => {
        rules(rel(1, "duplicate_of", 2)).check(rel(3, "duplicate_of", 1), id(3));
      }).message,
    ).toBe("Issue 1 is a duplicate of issue 2; mark it a duplicate of 2 instead.");
    expect(
      fails(() => {
        rules(rel(1, "duplicate_of", 2)).check(rel(1, "duplicate_of", 3), id(1));
      }).message,
    ).toBe("Issue 1 is already a duplicate of issue 2.");
    expect(
      fails(() => {
        rules(rel(3, "duplicate_of", 1)).check(rel(1, "duplicate_of", 2), id(1));
      }).message,
    ).toBe("Issue 1 has duplicates of its own, so it cannot be marked a duplicate.");
  });

  it("let a relation with no rule of its own through", () => {
    expect(() => {
      rules().check(rel(1, "related", 2), id(1));
    }).not.toThrow();
    expect(() => {
      rules().check(rel(1, "duplicate_of", 2), id(1));
    }).not.toThrow();
  });
});
