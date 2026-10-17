import { describe, expect, it } from "vitest";
import { issueTokens } from "../../src/issue/tokens";
import { relationTokens } from "../../src/relation/tokens";
import type { IssueId } from "../../src/shared/types";
import { inContainer, type Wired } from "../support/container";
import { fails } from "../support/errors";
import { changesetCount } from "../support/rows";

const id = (n: number) => n as IssueId;

// fourIssues adds issues 1 to 4, so a case can name them by number.
function fourIssues<T>(fn: (w: Wired) => T): Promise<T> {
  return inContainer((w) => {
    for (const title of [
      "Rebase the branch",
      "Deploy the branch",
      "Close the release",
      "Tidy the notes",
    ]) {
      w.c.get(issueTokens.addIssue).execute({ title });
    }
    return fn(w);
  });
}

const relate = (w: Wired, a: number, kind: string, b: number) => {
  w.c.get(relationTokens.addRelation).execute(id(a), kind, id(b));
};
const unrelate = (w: Wired, a: number, b: number) => {
  w.c.get(relationTokens.removeRelation).execute(id(a), id(b));
};
const detail = (w: Wired, n: number) => w.c.get(issueTokens.getIssue).execute(id(n));
const sides = (w: Wired, n: number) =>
  detail(w, n).relations.map((r) => `${r.kind} ${String(r.issue_id)}`);
const status = (w: Wired, n: number) => detail(w, n).status;
const update = (w: Wired, n: number, patch: Record<string, string>) =>
  w.c.get(issueTokens.updateIssue).execute(id(n), patch);
// relationChanges renders changes as "kind issue related relation".
const relationChanges = (w: Wired, where = "1 = 1") =>
  w.sql
    .all<{ kind: string; issue_id: number; related_id: number | null; fields: string }>(
      `SELECT kind, issue_id, related_id, fields FROM changes WHERE ${where} ORDER BY id`,
    )
    .map((c) => {
      const [before, after] =
        (JSON.parse(c.fields) as { relation?: [string | null, string | null] }).relation ?? [];
      return `${c.kind} ${String(c.issue_id)} ${String(c.related_id)} ${String(after ?? before)}`;
    });

// The Go app's TestAddRelation cases.
describe("adding a relation", () => {
  it.each([
    ["blocks", 1, "blocks", 2, ["blocks 2"], ["blocked_by 1"]],
    ["blocked by", 2, "blocked_by", 1, ["blocks 2"], ["blocked_by 1"]],
    ["related", 2, "related", 1, ["related 2"], ["related 1"]],
    ["duplicate of", 1, "duplicate_of", 2, ["duplicate_of 2"], ["duplicated_by 1"]],
  ])("reads %s from each side, and marks both updated", async (_name, a, kind, b, want1, want2) => {
    await fourIssues((w) => {
      w.clock.advance(3600);
      relate(w, a, kind, b);
      expect([sides(w, 1), sides(w, 2)]).toEqual([want1, want2]);
      expect([detail(w, 1).updated_at, detail(w, 2).updated_at]).toEqual([
        w.clock.now(),
        w.clock.now(),
      ]);
      expect(detail(w, 3).updated_at).toBe("2026-10-14T09:00:00Z");
    });
  });

  it.each<[string, [number, string, number], string, string[] | undefined]>([
    ["unknown kind", [1, "depends", 2], "invalid", undefined],
    ["duplicated_by, which is read only", [1, "duplicated_by", 2], "invalid", undefined],
    ["itself", [1, "related", 1], "invalid", undefined],
    ["missing issue", [1, "blocks", 99], "not_found", undefined],
    ["second relation between the same issues", [2, "related", 1], "conflict", ["blocks 2"]],
    ["same relation again", [1, "blocks", 2], "conflict", ["blocks 2"]],
  ])("refuses %s, changing nothing", async (name, args, code, want1) => {
    await fourIssues((w) => {
      if (want1 !== undefined) relate(w, 1, "blocks", 2);
      const before = changesetCount(w.sql);
      w.clock.advance(3600);
      const [a, kind, b] = args;
      expect(
        fails(() => {
          relate(w, a, kind, b);
        }),
        name,
      ).toMatchObject({ code });
      expect(sides(w, 1)).toEqual(want1 ?? []);
      expect(changesetCount(w.sql)).toBe(before);
      expect(detail(w, 1).updated_at).not.toBe(w.clock.now());
    });
  });

  it("refuses a deleted issue on either side", async () => {
    await fourIssues((w) => {
      w.c.get(issueTokens.deleteIssue).execute(id(2));
      for (const [a, b] of [
        [1, 2],
        [2, 1],
      ]) {
        expect(
          fails(() => {
            relate(w, a ?? 0, "related", b ?? 0);
          }),
        ).toMatchObject({
          code: "conflict",
          message: "Issue 2 is deleted.",
        });
      }
      expect(sides(w, 1)).toEqual([]);
    });
  });
});

// The Go app's TestRelationChanges and TestChangesWithoutRelatedIssue cases.
describe("relation history", () => {
  it("records each side on adding, and on removing in either order", async () => {
    await fourIssues((w) => {
      relate(w, 1, "blocks", 2);
      expect(w.sql.one("SELECT op FROM changesets ORDER BY id DESC LIMIT 1")).toEqual({
        op: "add_relation",
      });
      expect(relationChanges(w, "kind LIKE 'relation%'")).toEqual([
        "relation_added 1 2 blocks",
        "relation_added 2 1 blocked_by",
      ]);
      unrelate(w, 2, 1);
      expect(sides(w, 1)).toEqual([]);
      expect(w.sql.one("SELECT op FROM changesets ORDER BY id DESC LIMIT 1")).toEqual({
        op: "remove_relation",
      });
      expect(
        w.sql.all(
          "SELECT issue_id, related_id, fields FROM changes WHERE kind = 'relation_removed' ORDER BY id",
        ),
      ).toEqual([
        { issue_id: 1, related_id: 2, fields: JSON.stringify({ relation: ["blocks", null] }) },
        { issue_id: 2, related_id: 1, fields: JSON.stringify({ relation: ["blocked_by", null] }) },
      ]);
    });
  });

  it("refuses removing a relation two issues lack, or one with a missing or deleted issue", async () => {
    await fourIssues((w) => {
      expect(
        fails(() => {
          unrelate(w, 1, 2);
        }),
      ).toMatchObject({
        code: "not_found",
        message: "Issues 1 and 2 are not related.",
      });
      expect(
        fails(() => {
          unrelate(w, 1, 99);
        }),
      ).toMatchObject({ code: "not_found" });
      relate(w, 1, "related", 2);
      w.c.get(issueTokens.deleteIssue).execute(id(1));
      expect(
        fails(() => {
          unrelate(w, 2, 1);
        }),
      ).toMatchObject({
        code: "conflict",
        message: "Issue 1 is deleted.",
      });
    });
  });

  it("names no related issue on other changes", async () => {
    await fourIssues((w) => {
      update(w, 1, { status: "done" });
      expect(w.sql.all("SELECT related_id FROM changes WHERE related_id IS NOT NULL")).toEqual([]);
    });
  });
});

// The Go app's TestBlockingLoop, TestBlockingLoopAfterDelete and
// TestBlockingLoopPreservedPaths cases.
describe("blocking loops", () => {
  const chain = (w: Wired) => {
    relate(w, 1, "blocks", 2);
    relate(w, 2, "blocks", 3);
  };

  it("are refused from either side", async () => {
    await fourIssues((w) => {
      chain(w);
      expect(
        fails(() => {
          relate(w, 3, "blocks", 1);
        }),
      ).toMatchObject({
        code: "conflict",
        message:
          "Issue 1 already blocks issue 3 through other issues, so it cannot be blocked by it.",
      });
      expect(
        fails(() => {
          relate(w, 1, "blocked_by", 3);
        }).code,
      ).toBe("conflict");
    });
  });

  it("allow two blockers of one issue, and related across a chain", async () => {
    await fourIssues((w) => {
      relate(w, 1, "blocks", 3);
      relate(w, 2, "blocks", 3);
      relate(w, 3, "related", 4);
      expect(sides(w, 3)).toEqual(["blocked_by 1", "blocked_by 2", "related 4"]);
    });
  });

  it.each(["done", "dropped"])("are refused through a %s issue", async (closed) => {
    await fourIssues((w) => {
      chain(w);
      update(w, 2, { status: closed });
      expect(
        fails(() => {
          relate(w, 3, "blocks", 1);
        }).code,
      ).toBe("conflict");
    });
  });

  it.each([
    ["blocks", 3, 1],
    ["blocked_by", 1, 3],
  ])(
    "are refused through a deleted issue (%s), which restoring brings back whole",
    async (kind, a, b) => {
      await fourIssues((w) => {
        chain(w);
        w.c.get(issueTokens.deleteIssue).execute(id(2));
        const before = [detail(w, 1), detail(w, 3), changesetCount(w.sql)];
        expect(detail(w, 3)).toMatchObject({ blocked_by: [], relations: [] });
        w.clock.advance(3600);
        expect(
          fails(() => {
            relate(w, a, kind, b);
          }).code,
        ).toBe("conflict");
        expect([detail(w, 1), detail(w, 3), changesetCount(w.sql)]).toEqual(before);
        w.c.get(issueTokens.restoreIssue).execute(id(2));
        expect([sides(w, 1), sides(w, 2), sides(w, 3)]).toEqual([
          ["blocks 2"],
          ["blocks 3", "blocked_by 1"],
          ["blocked_by 2"],
        ]);
        expect(detail(w, 3).blocked_by).toEqual([2]);
      });
    },
  );

  it("allow a block with no path back past a deleted issue", async () => {
    await fourIssues((w) => {
      chain(w);
      w.c.get(issueTokens.deleteIssue).execute(id(2));
      relate(w, 3, "blocks", 4);
      expect(sides(w, 4)).toEqual(["blocked_by 3"]);
    });
  });

  it("end their walk at a loop an older version left", async () => {
    await fourIssues((w) => {
      chain(w);
      w.sql.run(
        "INSERT INTO issue_relations (issue_id, related_id, kind, created_at) VALUES (3, 1, 'blocks', ?)",
        w.clock.now(),
      );
      relate(w, 4, "blocks", 1);
      expect(sides(w, 4)).toEqual(["blocks 1"]);
    });
  });
});

// The Go app's TestDuplicates cases.
describe("duplicates", () => {
  it.each([
    ["an open issue is dropped", undefined, "dropped"],
    ["a waiting issue is dropped", { status: "waiting", waitingOn: "QA" }, "dropped"],
    ["a done issue stays done", { status: "done" }, "done"],
  ] as const)("%s, with a closed time", async (_name, patch, want) => {
    await fourIssues((w) => {
      if (patch !== undefined) update(w, 1, patch);
      w.clock.advance(60);
      relate(w, 1, "duplicate_of", 2);
      expect(detail(w, 1)).toMatchObject({
        status: want,
        closed_at: expect.any(String) as unknown,
      });
      expect(status(w, 2)).toBe("open");
    });
  });

  it.each([
    ["a duplicate of a duplicate", [1, 2], [3, 1], "issue 2", 3, "open"],
    ["a second original", [1, 2], [1, 3], "issue 2", 1, "dropped"],
    ["an issue with duplicates", [3, 1], [1, 2], "duplicates of its own", 1, "open"],
  ] as const)("refuse %s", async (_name, first, second, message, checked, want) => {
    await fourIssues((w) => {
      relate(w, first[0], "duplicate_of", first[1]);
      const err = fails(() => {
        relate(w, second[0], "duplicate_of", second[1]);
      });
      expect(err.code).toBe("conflict");
      expect(err.message).toContain(message);
      expect(status(w, checked)).toBe(want);
    });
  });

  it("drop in the same changeset as the relation", async () => {
    await fourIssues((w) => {
      relate(w, 1, "duplicate_of", 2);
      const last = w.sql.one<{ id: number }>("SELECT max(id) AS id FROM changesets")?.id ?? 0;
      expect(relationChanges(w, `changeset_id = ${String(last)}`)).toEqual([
        "relation_added 1 2 duplicate_of",
        "relation_added 2 1 duplicated_by",
        "issue_updated 1 null undefined",
      ]);
      const dropped = w.sql.one<{ fields: string }>(
        `SELECT fields FROM changes WHERE changeset_id = ${String(last)} AND kind = 'issue_updated'`,
      );
      expect(JSON.parse(dropped?.fields ?? "{}")).toMatchObject({ status: ["open", "dropped"] });
    });
  });

  it("stay dropped when the relation is removed", async () => {
    await fourIssues((w) => {
      relate(w, 1, "duplicate_of", 2);
      unrelate(w, 1, 2);
      expect(status(w, 1)).toBe("dropped");
    });
  });
});

// The Go app's TestBlockedIssues and TestReadingRelations cases.
describe("reading relations", () => {
  const blocked = (w: Wired, value: boolean) =>
    w.c
      .get(issueTokens.listIssues)
      .execute({
        filters: [{ field: "blocked", operator: "is", value }],
        sort: { field: "id", direction: "asc" },
      })
      .items.map((i) => `${String(i.id)} [${i.blocked_by.join(" ")}]`);

  it.each([
    [
      "one blocker",
      (w: Wired) => {
        relate(w, 1, "blocks", 2);
      },
      ["2 [1]"],
      ["1 []", "3 []", "4 []"],
    ],
    [
      "two blockers",
      (w: Wired) => {
        relate(w, 3, "blocks", 2);
        relate(w, 1, "blocks", 2);
      },
      ["2 [1 3]"],
      ["1 []", "3 []", "4 []"],
    ],
    [
      "a closed blocker",
      (w: Wired) => {
        relate(w, 1, "blocks", 2);
        update(w, 1, { status: "done" });
      },
      [],
      ["2 []", "3 []", "4 []"],
    ],
    [
      "a waiting blocker",
      (w: Wired) => {
        relate(w, 1, "blocks", 2);
        update(w, 1, { status: "waiting", waitingOn: "QA" });
      },
      ["2 [1]"],
      ["1 []", "3 []", "4 []"],
    ],
    [
      "a deleted blocker",
      (w: Wired) => {
        relate(w, 1, "blocks", 2);
        w.c.get(issueTokens.deleteIssue).execute(id(1));
      },
      [],
      ["2 []", "3 []", "4 []"],
    ],
    [
      "a related issue, which does not block",
      (w: Wired) => {
        relate(w, 1, "related", 2);
      },
      [],
      ["1 []", "2 []", "3 []", "4 []"],
    ],
  ])("finds blocked issues with %s", async (_name, setUp, wantBlocked, wantFree) => {
    await fourIssues((w) => {
      setUp(w);
      expect(blocked(w, true)).toEqual(wantBlocked);
      expect(blocked(w, false)).toEqual(wantFree);
    });
  });

  it("gives a detail its blockers and its relations from its own side", async () => {
    await fourIssues((w) => {
      relate(w, 1, "blocks", 2);
      expect(detail(w, 2)).toMatchObject({
        blocked_by: [1],
        relations: [
          { kind: "blocked_by", issue_id: 1, title: "Rebase the branch", status: "open" },
        ],
      });
    });
  });

  it("lists every kind in order, then by the other issue", async () => {
    await fourIssues((w) => {
      w.c.get(issueTokens.addIssue).execute({ title: "more" });
      w.c.get(issueTokens.addIssue).execute({ title: "more" });
      // An issue with duplicates cannot be one, so duplicate_of is read from 6.
      relate(w, 3, "blocks", 4);
      relate(w, 1, "blocks", 3);
      relate(w, 5, "related", 3);
      relate(w, 6, "duplicate_of", 3);
      relate(w, 3, "related", 2);
      expect(sides(w, 3)).toEqual([
        "blocks 4",
        "blocked_by 1",
        "related 2",
        "related 5",
        "duplicated_by 6",
      ]);
      expect(sides(w, 6)).toEqual(["duplicate_of 3"]);
    });
  });

  it("leaves out a deleted issue until it is restored", async () => {
    await fourIssues((w) => {
      relate(w, 1, "related", 2);
      w.c.get(issueTokens.deleteIssue).execute(id(1));
      expect(sides(w, 2)).toEqual([]);
      w.c.get(issueTokens.restoreIssue).execute(id(1));
      expect(sides(w, 2)).toEqual(["related 1"]);
    });
  });
});
