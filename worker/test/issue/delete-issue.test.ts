import { describe, expect, it } from "vitest";
import { commentTokens } from "../../src/comment/tokens";
import { historyTokens } from "../../src/history/tokens";
import { issueTokens } from "../../src/issue/tokens";
import { labelTokens } from "../../src/label/tokens";
import { linkTokens } from "../../src/link/tokens";
import { projectTokens } from "../../src/project/tokens";
import type { Filter } from "../../src/query/types";
import { relationTokens } from "../../src/relation/tokens";
import type { IssueId } from "../../src/shared/types";
import { inContainer, type Wired } from "../support/container";
import { fails } from "../support/errors";
import { changesetCount } from "../support/rows";

const pr = "https://github.com/acme/repo/pull/12";

const add = (w: Wired, title: string, parentId?: IssueId) =>
  w.c.get(issueTokens.addIssue).execute({ title, ...(parentId === undefined ? {} : { parentId }) });
const del = (w: Wired, id: IssueId) => {
  w.c.get(issueTokens.deleteIssue).execute(id);
};
const restore = (w: Wired, id: IssueId) => {
  w.c.get(issueTokens.restoreIssue).execute(id);
};
const purge = (w: Wired, id: IssueId) => {
  w.c.get(issueTokens.purgeIssue).execute(id);
};
const detail = (w: Wired, id: IssueId) => w.c.get(issueTokens.getIssue).execute(id);
const count = (w: Wired, sql: string) => w.sql.one<{ n: number }>(sql)?.n ?? 0;
const emptyChangesets =
  "SELECT count(*) AS n FROM changesets s WHERE NOT EXISTS (SELECT 1 FROM changes c WHERE c.changeset_id = s.id)";

// tree adds issue a with sub-issue b, which has sub-issue c. a carries a
// comment, a link and the label review.
function tree(w: Wired): [IssueId, IssueId, IssueId] {
  const a = add(w, "a");
  const b = add(w, "b", a);
  const c = add(w, "c", b);
  w.c.get(commentTokens.addComment).execute(a, "first");
  w.c.get(linkTokens.addLink).execute(a, pr);
  w.c.get(labelTokens.addLabel).execute(a, "review");
  return [a, b, c];
}

// The Go app's TestDeleteIssue cases.
describe("deleting an issue", () => {
  it("marks its sub-tree at one time, keeping what each holds", async () => {
    await inContainer((w) => {
      const [a, b, c] = tree(w);
      w.clock.advance(3600);
      del(w, a);
      expect([a, b, c].map((id) => detail(w, id).deleted_at)).toEqual(Array(3).fill(w.clock.now()));
      expect(detail(w, a)).toMatchObject({
        title: "a",
        comments: [{ body: "first" }],
        links: [{ ref: "acme/repo#12" }],
        labels: ["review"],
        sub_issues: [{ id: b }],
        updated_at: "2026-10-14T09:00:00Z",
      });
    });
  });

  it("refuses a deleted issue, keeping its deleted time, and a missing one", async () => {
    await inContainer((w) => {
      const [a] = tree(w);
      del(w, a);
      const first = w.clock.now();
      w.clock.advance(3600);
      expect(
        fails(() => {
          del(w, a);
        }),
      ).toMatchObject({ code: "conflict", message: "Issue 1 is deleted." });
      expect(detail(w, a).deleted_at).toBe(first);
      expect(
        fails(() => {
          del(w, 999 as IssueId);
        }),
      ).toMatchObject({ code: "not_found" });
    });
  });

  it("records one changeset with each issue it marked", async () => {
    await inContainer((w) => {
      const [a, b, c] = tree(w);
      del(w, a);
      expect(
        w.sql.all(
          "SELECT s.op, c.kind, c.issue_id, c.fields FROM changes c JOIN changesets s ON s.id = c.changeset_id WHERE s.id = (SELECT max(id) FROM changesets) ORDER BY c.id",
        ),
      ).toEqual(
        [a, b, c].map((id) => ({
          op: "delete_issue",
          kind: "issue_deleted",
          issue_id: id,
          fields: "{}",
        })),
      );
    });
  });
});

// The Go app's TestRestoreIssue cases, with the Delete and restore a sub-tree
// scenario.
describe("restoring an issue", () => {
  it("brings back its sub-tree as it was", async () => {
    await inContainer((w) => {
      const ids = tree(w);
      const before = ids.map((id) => detail(w, id));
      w.clock.advance(3600);
      del(w, ids[0]);
      w.clock.advance(3600);
      restore(w, ids[0]);
      expect(ids.map((id) => detail(w, id))).toEqual(before);
    });
  });

  it("leaves a sub-issue deleted earlier, even in the same second, and records only what it brought back", async () => {
    await inContainer((w) => {
      const [a, b, c] = tree(w);
      const second = add(w, "second", a);
      del(w, second);
      del(w, a);
      w.clock.advance(3600);
      restore(w, a);
      expect([a, b, c, second].map((id) => detail(w, id).deleted_at !== null)).toEqual([
        false,
        false,
        false,
        true,
      ]);
      expect(
        w.sql.all(
          "SELECT kind, issue_id FROM changes WHERE changeset_id = (SELECT max(id) FROM changesets) ORDER BY id",
        ),
      ).toEqual([a, b, c].map((id) => ({ kind: "issue_restored", issue_id: id })));
    });
  });

  it("refuses one under a deleted parent, a live one and a missing one", async () => {
    await inContainer((w) => {
      const [a, b] = tree(w);
      expect(
        fails(() => {
          restore(w, b);
        }),
      ).toMatchObject({ code: "conflict", message: "Issue 2 is not deleted." });
      del(w, a);
      expect(
        fails(() => {
          restore(w, b);
        }),
      ).toMatchObject({
        code: "conflict",
        message: "Issue 2 is under deleted issue 1; restore that first.",
      });
      expect(detail(w, b).deleted_at).not.toBeNull();
      expect(
        fails(() => {
          restore(w, 999 as IssueId);
        }),
      ).toMatchObject({ code: "not_found" });
    });
  });
});

// The Go app's TestPurgeIssue, TestPurgeRelations and TestPurgeErasesHistory
// cases, with the Purge erases history scenario.
describe("purging an issue", () => {
  it("removes its sub-tree with everything it holds, keeping other issues and the label", async () => {
    await inContainer((w) => {
      const [a, b, c] = tree(w);
      const keep = add(w, "keep");
      w.c.get(commentTokens.addComment).execute(a, "second");
      w.c.get(commentTokens.addComment).execute(keep, "kept");
      w.c.get(relationTokens.addRelation).execute(c, "blocks", keep);
      del(w, a);
      purge(w, a);
      for (const id of [a, b, c]) {
        expect(fails(() => detail(w, id))).toMatchObject({ code: "not_found" });
      }
      expect(count(w, "SELECT count(*) AS n FROM comments")).toBe(1);
      expect(
        count(w, "SELECT count(*) AS n FROM links") +
          count(w, "SELECT count(*) AS n FROM issue_labels"),
      ).toBe(0);
      expect(count(w, "SELECT count(*) AS n FROM issue_relations")).toBe(0);
      expect(w.sql.all("SELECT name FROM labels")).toEqual([{ name: "review" }]);
      expect(detail(w, keep)).toMatchObject({
        relations: [],
        blocked_by: [],
        comments: [{ body: "kept" }],
      });
    });
  });

  it("erases their changes, a relation's other end included, and leaves no changeset empty", async () => {
    await inContainer((w) => {
      const [a, b, c] = tree(w);
      const keep = add(w, "keep");
      w.c.get(relationTokens.addRelation).execute(a, "blocks", keep);
      w.c.get(issueTokens.updateIssue).execute(keep, { title: "Deploy it" });
      del(w, a);
      purge(w, a);
      expect(
        count(
          w,
          `SELECT count(*) AS n FROM changes WHERE issue_id IN (${[a, b, c].join(", ")}) OR related_id IN (${[a, b, c].join(", ")}) OR comment_id IS NOT NULL`,
        ),
      ).toBe(0);
      expect(count(w, emptyChangesets)).toBe(0);
      for (const id of [a, b, c]) {
        expect(
          fails(() =>
            w.c
              .get(historyTokens.listHistory)
              .execute({ filters: [{ field: "issue_id", operator: "is", value: id }] }),
          ),
        ).toMatchObject({ code: "not_found" });
      }
      expect(w.sql.all("SELECT kind FROM changes WHERE issue_id = ? ORDER BY id", keep)).toEqual([
        { kind: "issue_created" },
        { kind: "issue_updated" },
      ]);
    });
  });

  it("removes a sub-issue under a live parent, leaving the parent and its other sub-issues", async () => {
    await inContainer((w) => {
      const [a, b, c] = tree(w);
      const sibling = add(w, "sibling", a);
      del(w, b);
      purge(w, b);
      for (const id of [b, c]) {
        expect(fails(() => detail(w, id)).code).toBe("not_found");
      }
      expect(detail(w, a)).toMatchObject({
        deleted_at: null,
        sub_issues: [{ id: sibling }],
        comments: [{}],
      });
    });
  });

  it("refuses a live issue, changing nothing, and a missing one", async () => {
    await inContainer((w) => {
      const [a] = tree(w);
      const before = [detail(w, a), changesetCount(w.sql)];
      expect(
        fails(() => {
          purge(w, a);
        }),
      ).toMatchObject({ code: "conflict", message: "Issue 1 is not deleted." });
      expect([detail(w, a), changesetCount(w.sql)]).toEqual(before);
      expect(
        fails(() => {
          purge(w, 999 as IssueId);
        }),
      ).toMatchObject({ code: "not_found" });
    });
  });

  it("takes a sub-tree of more than 100 issues", async () => {
    await inContainer((w) => {
      const root = add(w, "root");
      let parent = root;
      for (let i = 0; i < 120; i++) {
        const id = add(w, `sub ${String(i)}`, i % 2 === 0 ? root : parent);
        w.c.get(commentTokens.addComment).execute(id, "note");
        parent = id;
      }
      const keep = add(w, "keep");
      del(w, root);
      purge(w, root);
      expect(count(w, "SELECT count(*) AS n FROM issues")).toBe(1);
      expect(count(w, "SELECT count(*) AS n FROM comments")).toBe(0);
      expect(w.sql.all("SELECT DISTINCT issue_id FROM changes")).toEqual([{ issue_id: keep }]);
      expect(count(w, emptyChangesets)).toBe(0);
    });
  });
});

// The Go app's TestDeletedIssueRefusesWrites cases.
describe("a deleted issue", () => {
  it.each<[string, (w: Wired, a: IssueId) => unknown]>([
    ["an update", (w, a) => w.c.get(issueTokens.updateIssue).execute(a, { status: "done" })],
    ["a comment", (w, a) => w.c.get(commentTokens.addComment).execute(a, "late")],
    ["a new label", (w, a) => w.c.get(labelTokens.addLabel).execute(a, "later")],
    ["removing a label", (w, a) => w.c.get(labelTokens.removeLabel).execute(a, "review")],
    [
      "a new link",
      (w, a) => w.c.get(linkTokens.addLink).execute(a, "https://github.com/acme/repo/pull/13"),
    ],
    ["removing a link", (w, a) => w.c.get(linkTokens.removeLink).execute(a, "acme/repo#12")],
    ["a new sub-issue", (w, a) => add(w, "child", a)],
  ])("refuses %s, changing nothing", async (_name, write) => {
    await inContainer((w) => {
      const [a] = tree(w);
      del(w, a);
      const before = detail(w, a);
      w.clock.advance(3600);
      expect(fails(() => write(w, a)).code).toBe("conflict");
      expect(detail(w, a)).toEqual(before);
      expect(count(w, `SELECT count(*) AS n FROM issues WHERE parent_id = ${String(a)}`)).toBe(1);
    });
  });
});

// The Go app's TestDeletedIssuesInReads cases; the label counts are with the
// label list.
describe("deleted issues in reads", () => {
  it("are hidden from lists and counts unless asked for, and keep their detail", async () => {
    await inContainer((w) => {
      const project = w.c.get(projectTokens.addProject).execute({ name: "Billing migration" });
      const parent = w.c.get(issueTokens.addIssue).execute({ title: "parent", projectId: project });
      const subs = ["one", "two", "three"].map((t) => add(w, t, parent));
      const done = w.c.get(issueTokens.addIssue).execute({ title: "done", status: "done" });
      for (const id of [parent, subs[0] ?? parent]) w.c.get(linkTokens.addLink).execute(id, pr);
      del(w, subs[0] ?? parent);
      del(w, done);
      const list = (filters: Filter[]) =>
        w.c
          .get(issueTokens.listIssues)
          .execute({ filters, sort: { field: "id", direction: "asc" } }).items;
      const every = {
        field: "status",
        operator: "isAny",
        value: ["open", "waiting", "done", "dropped"],
      };
      expect(list([every]).map((i) => i.id)).toEqual([parent, subs[1], subs[2]]);
      expect(list([{ field: "link", operator: "is", value: pr }]).map((i) => i.id)).toEqual([
        parent,
      ]);
      const deleted = list([{ field: "deleted", operator: "is", value: true }]);
      expect(deleted.map((i) => [i.id, i.deleted_at !== null])).toEqual([
        [subs[0], true],
        [done, true],
      ]);
      expect(list([{ field: "parent_id", operator: "is", value: null }])).toMatchObject([
        { id: parent, sub_issue_count: 2 },
      ]);
      // The sub-issues took the project, so four were in it before the delete.
      expect(w.c.get(projectTokens.reader).get(project)?.open_issues).toBe(3);
      expect(detail(w, done).deleted_at).not.toBeNull();
      expect(detail(w, parent).sub_issues.map((i) => i.id)).toEqual([subs[1], subs[2]]);
    });
  });
});
