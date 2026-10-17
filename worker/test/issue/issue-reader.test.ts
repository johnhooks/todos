import { describe, expect, it } from "vitest";
import { commentTokens } from "../../src/comment/provider";
import type { ListIssuesInput } from "../../src/issue/application/queries/list-issues";
import { issueTokens } from "../../src/issue/provider";
import { labelTokens } from "../../src/label/provider";
import { projectTokens } from "../../src/project/provider";
import type { IssueId } from "../../src/shared/types";
import { inContainer, type Wired } from "../support/container";
import { fails } from "../support/errors";
import { markCommentDeleted, markIssueDeleted } from "../support/rows";

const titles = (w: Wired, input: ListIssuesInput = {}) =>
  w.c
    .get(issueTokens.listIssues)
    .execute(input)
    .items.map((i) => i.title);

describe("listing issues", () => {
  it("shows live open and waiting issues unless asked for others", async () => {
    await inContainer((w) => {
      const add = w.c.get(issueTokens.addIssue);
      add.execute({ title: "open" });
      add.execute({ title: "waiting", status: "waiting", waitingOn: "Sam" });
      add.execute({ title: "done", status: "done" });
      markIssueDeleted(w.sql, add.execute({ title: "deleted" }));
      expect(titles(w).sort()).toEqual(["open", "waiting"]);
      expect(titles(w, { status: ["done"] })).toEqual(["done"]);
    });
  });

  it("shows every status for an empty status list", async () => {
    await inContainer((w) => {
      w.c.get(issueTokens.addIssue).execute({ title: "open" });
      w.c.get(issueTokens.addIssue).execute({ title: "dropped", status: "dropped" });
      expect(titles(w, { status: [] }).sort()).toEqual(["dropped", "open"]);
    });
  });

  it("rejects an unknown status", async () => {
    await inContainer((w) => {
      expect(
        fails(() => w.c.get(issueTokens.listIssues).execute({ status: ["later"] })),
      ).toMatchObject({ field: "status" });
    });
  });

  it("filters by project", async () => {
    await inContainer((w) => {
      const project = w.c.get(projectTokens.addProject).execute({ name: "Launch" });
      w.c.get(issueTokens.addIssue).execute({ title: "in", projectId: project });
      w.c.get(issueTokens.addIssue).execute({ title: "out" });
      expect(titles(w, { projectId: project })).toEqual(["in"]);
    });
  });

  it("leaves a snoozed issue out until its date", async () => {
    await inContainer((w) => {
      const add = w.c.get(issueTokens.addIssue);
      add.execute({ title: "due back today", snoozedUntil: "2026-10-14" });
      add.execute({ title: "tomorrow", snoozedUntil: "2026-10-15" });
      expect(titles(w)).toEqual(["due back today"]);
      w.clock.advance(24 * 3600);
      expect(titles(w).sort()).toEqual(["due back today", "tomorrow"]);
    });
  });

  it("orders urgent first and no priority last, then dated before undated, then oldest first", async () => {
    await inContainer((w) => {
      const add = w.c.get(issueTokens.addIssue);
      add.execute({ title: "none" });
      w.clock.advance(1);
      add.execute({ title: "high, older" });
      w.clock.advance(1);
      add.execute({ title: "high, newer" });
      add.execute({ title: "high, due", priority: "high", dueOn: "2026-10-20" });
      add.execute({ title: "urgent", priority: "urgent" });
      w.c.get(issueTokens.updateIssue).execute(2 as IssueId, { priority: "high" });
      w.c.get(issueTokens.updateIssue).execute(3 as IssueId, { priority: "high" });
      expect(titles(w)).toEqual(["urgent", "high, due", "high, older", "high, newer", "none"]);
    });
  });

  it("pages, with no items past the last page and the same total", async () => {
    await inContainer((w) => {
      for (const title of ["a", "b", "c"]) {
        w.c.get(issueTokens.addIssue).execute({ title });
        w.clock.advance(1);
      }
      const list = w.c.get(issueTokens.listIssues);
      expect(list.execute({ perPage: 2, page: 2 })).toMatchObject({
        items: [{ title: "c" }],
        page: 2,
        per_page: 2,
        total: 3,
        total_pages: 2,
      });
      expect(list.execute({ perPage: 2, page: 9 })).toMatchObject({ items: [], total: 3 });
      expect(list.execute({ page: 2 })).toMatchObject({ items: [], total: 3, total_pages: 1 });
      expect(fails(() => list.execute({ page: -1 }))).toMatchObject({ field: "page" });
    });
  });
});

describe("getting an issue", () => {
  it("carries its parent, live sub-issues with their counts, labels in order and live comments", async () => {
    await inContainer((w) => {
      const add = w.c.get(issueTokens.addIssue);
      const parent = add.execute({ title: "parent" });
      const id = add.execute({ title: "issue", parentId: parent });
      add.execute({ title: "open child", parentId: id });
      add.execute({ title: "done child", parentId: id, status: "done" });
      markIssueDeleted(w.sql, add.execute({ title: "deleted child", parentId: id }));
      w.c.get(labelTokens.addLabel).execute(id, "zeta");
      w.c.get(labelTokens.addLabel).execute(id, "alpha");
      markCommentDeleted(w.sql, w.c.get(commentTokens.addComment).execute(id, "gone"));
      w.c.get(commentTokens.addComment).execute(id, "kept");

      const issue = w.c.get(issueTokens.getIssue).execute(id);
      expect(issue).toMatchObject({
        parent: { id: parent, title: "parent", sub_issue_count: 1 },
        sub_issue_count: 2,
        sub_issue_closed_count: 1,
        labels: ["alpha", "zeta"],
      });
      expect(issue.sub_issues.map((s) => s.title)).toEqual(["open child", "done child"]);
      expect(issue.comments.map((x) => x.body)).toEqual(["kept"]);
    });
  });

  it("shows a deleted issue with its deleted time and the sub-issues that went with it", async () => {
    await inContainer((w) => {
      const add = w.c.get(issueTokens.addIssue);
      const id = add.execute({ title: "issue" });
      add.execute({ title: "child", parentId: id });
      w.sql.run("UPDATE issues SET deleted_at = '2026-10-14T12:00:00Z'");
      const issue = w.c.get(issueTokens.getIssue).execute(id);
      expect(issue.deleted_at).toBe("2026-10-14T12:00:00Z");
      expect(issue.sub_issues.map((s) => s.title)).toEqual(["child"]);
    });
  });

  it("is not found by an unknown id", async () => {
    await inContainer((w) => {
      expect(fails(() => w.c.get(issueTokens.getIssue).execute(404 as IssueId))).toMatchObject({
        code: "not_found",
      });
    });
  });
});
