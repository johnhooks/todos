import { describe, expect, it } from "vitest";
import { issueTokens } from "../../src/issue/provider";
import { projectTokens } from "../../src/project/provider";
import type { IssueId, ProjectId } from "../../src/shared/types";
import { inContainer } from "../support/container";
import { fails } from "../support/errors";
import { changesetCount, markIssueDeleted, markProjectDeleted } from "../support/rows";

describe("AddIssue with storage", () => {
  it("refuses a project that does not exist", async () => {
    await inContainer(({ c, sql }) => {
      expect(
        fails(() => c.get(issueTokens.addIssue).execute({ title: "a", projectId: 9 as ProjectId })),
      ).toMatchObject({
        code: "invalid",
        field: "project_id",
        message: "Project 9 does not exist.",
      });
      expect(changesetCount(sql)).toBe(0);
    });
  });
});

describe("UpdateIssue", () => {
  it("saves the change, moves the updated time and records the changed fields", async () => {
    await inContainer(({ c, clock, sql }) => {
      const id = c.get(issueTokens.addIssue).execute({ title: "a" });
      clock.advance(3600);
      expect(
        c.get(issueTokens.updateIssue).execute(id, { status: "done" }, { reason: "shipped" }),
      ).toBe(true);
      expect(c.get(issueTokens.getIssue).execute(id)).toMatchObject({
        status: "done",
        updated_at: "2026-10-14T10:00:00Z",
        closed_at: "2026-10-14T10:00:00Z",
      });
      expect(
        sql.one(
          "SELECT s.op, s.reason, c.kind, c.fields FROM changes c JOIN changesets s ON s.id = c.changeset_id ORDER BY c.id DESC LIMIT 1",
        ),
      ).toEqual({
        op: "update_issue",
        reason: "shipped",
        kind: "issue_updated",
        fields: JSON.stringify({
          status: ["open", "done"],
          closed_at: [null, "2026-10-14T10:00:00Z"],
        }),
      });
    });
  });

  it("writes nothing for a patch that changes nothing, not even the updated time", async () => {
    await inContainer(({ c, clock, sql }) => {
      const id = c.get(issueTokens.addIssue).execute({ title: "a", priority: "high" });
      clock.advance(3600);
      expect(c.get(issueTokens.updateIssue).execute(id, { priority: "high", title: "a" })).toBe(
        false,
      );
      expect(c.get(issueTokens.getIssue).execute(id).updated_at).toBe("2026-10-14T09:00:00Z");
      expect(changesetCount(sql)).toBe(1);
    });
  });

  it("moves an issue between projects, and out of one", async () => {
    await inContainer(({ c }) => {
      const project = c.get(projectTokens.addProject).execute({ name: "Launch" });
      const id = c.get(issueTokens.addIssue).execute({ title: "a" });
      c.get(issueTokens.updateIssue).execute(id, { projectId: project });
      expect(c.get(issueTokens.getIssue).execute(id).project).toBe("Launch");
      c.get(issueTokens.updateIssue).execute(id, { projectId: null });
      expect(c.get(issueTokens.getIssue).execute(id).project_id).toBeNull();
    });
  });

  it("refuses a missing project and a deleted one", async () => {
    await inContainer(({ c, sql }) => {
      const id = c.get(issueTokens.addIssue).execute({ title: "a" });
      const update = c.get(issueTokens.updateIssue);
      expect(fails(() => update.execute(id, { projectId: 9 as ProjectId }))).toMatchObject({
        code: "invalid",
        field: "project_id",
      });
      const project = c.get(projectTokens.addProject).execute({ name: "Launch" });
      markProjectDeleted(sql, project);
      expect(fails(() => update.execute(id, { projectId: project }))).toMatchObject({
        code: "conflict",
      });
      expect(changesetCount(sql)).toBe(2);
    });
  });

  it("refuses a missing issue and a deleted one", async () => {
    await inContainer(({ c, sql }) => {
      const update = c.get(issueTokens.updateIssue);
      expect(fails(() => update.execute(404 as IssueId, { title: "x" }))).toMatchObject({
        code: "not_found",
        message: "Issue 404 does not exist.",
      });
      const id = c.get(issueTokens.addIssue).execute({ title: "a" });
      markIssueDeleted(sql, id);
      expect(fails(() => update.execute(id, { title: "x" }))).toMatchObject({
        code: "conflict",
        message: `Issue ${id} is deleted.`,
      });
    });
  });
});
