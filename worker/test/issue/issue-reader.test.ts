import { describe, expect, it } from "vitest";
import { commentTokens } from "../../src/comment/tokens";
import { issueTokens } from "../../src/issue/tokens";
import { labelTokens } from "../../src/label/tokens";
import type { IssueId } from "../../src/shared/types";
import { inContainer } from "../support/container";
import { fails } from "../support/errors";

describe("getting an issue", () => {
  it("carries its parent, live sub-issues with their counts, labels in order and live comments", async () => {
    await inContainer((w) => {
      const add = w.c.get(issueTokens.addIssue);
      const parent = add.execute({ title: "parent" });
      const id = add.execute({ title: "issue", parentId: parent });
      add.execute({ title: "open child", parentId: id });
      add.execute({ title: "done child", parentId: id, status: "done" });
      w.c
        .get(issueTokens.deleteIssue)
        .execute(add.execute({ title: "deleted child", parentId: id }));
      w.c.get(labelTokens.addLabel).execute(id, "zeta");
      w.c.get(labelTokens.addLabel).execute(id, "alpha");
      w.c
        .get(commentTokens.deleteComment)
        .execute(w.c.get(commentTokens.addComment).execute(id, "gone"));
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
