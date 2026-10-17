import { describe, expect, it } from "vitest";
import { issueTokens } from "../../src/issue/tokens";
import type { IssuePatch } from "../../src/issue/types";
import { projectTokens } from "../../src/project/tokens";
import type { IssueId } from "../../src/shared/types";
import { inContainer, type Wired } from "../support/container";
import { fails } from "../support/errors";
import { changesetCount } from "../support/rows";

// threeDeep adds a with sub-issue b, which has sub-issue c.
function threeDeep<T>(fn: (w: Wired, a: IssueId, b: IssueId, c: IssueId) => T): Promise<T> {
  return inContainer((w) => {
    const add = w.c.get(issueTokens.addIssue);
    const a = add.execute({ title: "A" });
    const b = add.execute({ title: "B", parentId: a });
    const c = add.execute({ title: "C", parentId: b });
    return fn(w, a, b, c);
  });
}

const update = (w: Wired, id: IssueId, patch: IssuePatch) =>
  w.c.get(issueTokens.updateIssue).execute(id, patch);
const detail = (w: Wired, id: IssueId) => w.c.get(issueTokens.getIssue).execute(id);

// The Go app's TestSubIssues cases.
describe("moving an issue", () => {
  it("to another parent, recording the change and taking no project from it", async () => {
    await threeDeep((w, a, _b, c) => {
      const p = w.c.get(projectTokens.addProject).execute({ name: "Launch" });
      const other = w.c.get(issueTokens.addIssue).execute({ title: "Other", projectId: p });
      expect(update(w, c, { parentId: other })).toBe(true);
      expect(detail(w, c)).toMatchObject({
        parent_id: other,
        project_id: null,
        parent: { id: other },
      });
      expect(detail(w, other).sub_issues.map((i) => i.id)).toEqual([c]);
      expect(w.sql.one("SELECT fields FROM changes ORDER BY id DESC LIMIT 1")).toEqual({
        fields: JSON.stringify({ parent_id: [2, other] }),
      });
      expect(detail(w, a).sub_issue_count).toBe(1);
    });
  });

  it("back to the top level", async () => {
    await threeDeep((w, _a, b) => {
      update(w, b, { parentId: null });
      expect(detail(w, b)).toMatchObject({ parent_id: null, parent: null });
    });
  });

  it("to the parent it has changes nothing", async () => {
    await threeDeep((w, a, b) => {
      const before = changesetCount(w.sql);
      expect(update(w, b, { parentId: a })).toBe(false);
      expect(changesetCount(w.sql)).toBe(before);
    });
  });

  it.each<[string, (a: IssueId, b: IssueId, c: IssueId) => [IssueId, IssueId], string, string]>([
    [
      "under its own sub-issue",
      (a, _b, c) => [a, c],
      "invalid",
      "Issue 3 is a sub-issue of issue 1, so it cannot be its parent.",
    ],
    ["under itself", (a) => [a, a], "invalid", "An issue cannot be its own parent."],
    [
      "under a missing issue",
      (a) => [a, 999 as IssueId],
      "invalid",
      "Parent issue 999 does not exist.",
    ],
  ])("refuses a move %s, leaving its parent", async (_name, pick, code, message) => {
    await threeDeep((w, a, b, c) => {
      const [id, parent] = pick(a, b, c);
      const before = detail(w, id).parent_id;
      expect(fails(() => update(w, id, { parentId: parent }))).toMatchObject({
        code,
        field: "parent_id",
        message,
      });
      expect(detail(w, id).parent_id).toBe(before);
    });
  });

  it("refuses a move under a deleted issue", async () => {
    await threeDeep((w, a) => {
      const other = w.c.get(issueTokens.addIssue).execute({ title: "Other" });
      w.c.get(issueTokens.deleteIssue).execute(a);
      expect(fails(() => update(w, other, { parentId: a }))).toMatchObject({
        code: "conflict",
        message: "Issue 1 is deleted.",
      });
      expect(detail(w, other).parent_id).toBeNull();
    });
  });

  it("leaves sub-issues open when the parent closes", async () => {
    await threeDeep((w, a, b) => {
      update(w, a, { status: "done" });
      expect(detail(w, b).status).toBe("open");
    });
  });

  it("leaves the parent open when every sub-issue finishes", async () => {
    await threeDeep((w, a, b, c) => {
      update(w, b, { status: "done" });
      update(w, c, { status: "done" });
      expect(detail(w, a).status).toBe("open");
    });
  });
});
