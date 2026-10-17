import { describe, expect, it } from "vitest";
import { issueTokens } from "../../src/issue/provider";
import { projectTokens } from "../../src/project/provider";
import type { ProjectId } from "../../src/shared/types";
import { inContainer } from "../support/container";
import { fails } from "../support/errors";
import { markIssueDeleted, markProjectDeleted } from "../support/rows";

describe("listing projects", () => {
  it("shows active and paused live projects, undated last, then by name", async () => {
    await inContainer(({ c, sql }) => {
      const add = c.get(projectTokens.addProject);
      add.execute({ name: "Zeta", targetOn: "2026-11-01" });
      add.execute({ name: "Beta" });
      add.execute({ name: "Alpha" });
      add.execute({ name: "Paused", status: "paused", targetOn: "2026-12-01" });
      add.execute({ name: "Done", status: "done" });
      markProjectDeleted(sql, add.execute({ name: "Deleted" }));

      const page = c.get(projectTokens.listProjects).execute();
      expect(page.items.map((p) => p.name)).toEqual(["Zeta", "Paused", "Alpha", "Beta"]);
      expect(page.total).toBe(4);
      expect(
        c
          .get(projectTokens.listProjects)
          .execute({ status: ["done"] })
          .items.map((p) => p.name),
      ).toEqual(["Done"]);
    });
  });

  it("shows every status for an empty status list", async () => {
    await inContainer(({ c }) => {
      c.get(projectTokens.addProject).execute({ name: "Live" });
      c.get(projectTokens.addProject).execute({ name: "Done", status: "done" });
      expect(c.get(projectTokens.listProjects).execute({ status: [] }).total).toBe(2);
    });
  });

  it("counts live open and closed issues", async () => {
    await inContainer(({ c, sql }) => {
      const project = c.get(projectTokens.addProject).execute({ name: "Launch" });
      const add = c.get(issueTokens.addIssue);
      add.execute({ title: "open", projectId: project });
      add.execute({ title: "waiting", status: "waiting", waitingOn: "Sam", projectId: project });
      add.execute({ title: "done", status: "done", projectId: project });
      markIssueDeleted(sql, add.execute({ title: "deleted", projectId: project }));
      expect(c.get(projectTokens.reader).get(project)).toMatchObject({
        open_issues: 2,
        closed_issues: 1,
      });
    });
  });

  it("pages, and returns no items past the last page with the same total", async () => {
    await inContainer(({ c }) => {
      for (const name of ["a", "b", "c"]) c.get(projectTokens.addProject).execute({ name });
      const list = c.get(projectTokens.listProjects);
      expect(list.execute({ perPage: 2, page: 2 })).toMatchObject({
        items: [{ name: "c" }],
        total: 3,
        total_pages: 2,
      });
      expect(list.execute({ perPage: 2, page: 5 })).toMatchObject({ items: [], total: 3 });
    });
  });

  it("gets a deleted project by id and nothing for an unknown one", async () => {
    await inContainer(({ c, sql }) => {
      const id = c.get(projectTokens.addProject).execute({ name: "x" });
      markProjectDeleted(sql, id);
      expect(c.get(projectTokens.reader).get(id)?.deleted_at).toBe("2026-10-14T12:00:00Z");
      expect(c.get(projectTokens.reader).get(404 as ProjectId)).toBeNull();
    });
  });

  it("rejects an unknown status", async () => {
    await inContainer(({ c }) => {
      expect(
        fails(() => c.get(projectTokens.listProjects).execute({ status: ["archived"] })),
      ).toMatchObject({ field: "status" });
    });
  });
});
