import { describe, expect, it } from "vitest";
import { issueTokens } from "../../src/issue/tokens";
import { projectTokens } from "../../src/project/tokens";
import type { Filter, View } from "../../src/query/types";
import type { ProjectId } from "../../src/shared/types";
import { inContainer, type Wired } from "../support/container";
import { fails } from "../support/errors";

const f = (field: string, operator: string, value: unknown): Filter => ({ field, operator, value });
const names = (w: Wired, view: View = {}) =>
  w.c
    .get(projectTokens.listProjects)
    .execute(view)
    .items.map((p) => p.name);

describe("listing projects", () => {
  const setUp = (w: Wired) => {
    const add = w.c.get(projectTokens.addProject);
    add.execute({ name: "Zeta", targetOn: "2026-11-01" });
    add.execute({ name: "beta", description: "The second launch." });
    add.execute({ name: "Alpha" });
    add.execute({ name: "Paused", status: "paused", targetOn: "2026-12-01" });
    add.execute({ name: "Done", status: "done" });
    w.c
      .get(projectTokens.deleteProject)
      .execute(add.execute({ name: "Deleted", status: "dropped" }));
  };

  it("shows active and paused live projects, undated last, then by name ignoring ASCII case", async () => {
    await inContainer((w) => {
      setUp(w);
      expect(names(w)).toEqual(["Zeta", "Paused", "Alpha", "beta"]);
      expect(w.c.get(projectTokens.listProjects).execute().view).toEqual({
        filters: [f("status", "isAny", ["active", "paused"]), f("deleted", "is", false)],
        sort: { field: "target_on", direction: "asc" },
        page: 1,
      });
    });
  });

  it("replaces a default with a filter on its field", async () => {
    await inContainer((w) => {
      setUp(w);
      expect(names(w, { filters: [f("status", "is", "done")] })).toEqual(["Done"]);
    });
  });

  it("lists every deleted project, whatever its status, with no other default", async () => {
    await inContainer((w) => {
      setUp(w);
      const page = w.c
        .get(projectTokens.listProjects)
        .execute({ filters: [f("deleted", "is", true)] });
      expect(page.items.map((p) => p.name)).toEqual(["Deleted"]);
      expect(page.view.filters).toEqual([f("deleted", "is", true)]);
    });
  });

  it("sorts by name ignoring ASCII case, and by target date", async () => {
    await inContainer((w) => {
      setUp(w);
      expect(names(w, { sort: { field: "name" } })).toEqual(["Alpha", "beta", "Paused", "Zeta"]);
      expect(names(w, { sort: { field: "target_on", direction: "desc" } })).toEqual([
        "Paused",
        "Zeta",
        "Alpha",
        "beta",
      ]);
    });
  });

  it("searches names and descriptions ignoring ASCII case", async () => {
    await inContainer((w) => {
      setUp(w);
      expect(names(w, { search: "LAUNCH" })).toEqual(["beta"]);
      expect(names(w, { search: "zet" })).toEqual(["Zeta"]);
    });
  });

  it("filters by target date, undated ones only with null", async () => {
    await inContainer((w) => {
      setUp(w);
      expect(names(w, { filters: [f("target_on", "before", "2026-11-15")] })).toEqual(["Zeta"]);
      expect(names(w, { filters: [f("target_on", "is", null)] })).toEqual(["Alpha", "beta"]);
    });
  });

  it("counts live open and closed issues", async () => {
    await inContainer(({ c }) => {
      const project = c.get(projectTokens.addProject).execute({ name: "Launch" });
      const add = c.get(issueTokens.addIssue);
      add.execute({ title: "open", projectId: project });
      add.execute({ title: "waiting", status: "waiting", waitingOn: "Sam", projectId: project });
      add.execute({ title: "done", status: "done", projectId: project });
      c.get(issueTokens.deleteIssue).execute(add.execute({ title: "deleted", projectId: project }));
      expect(c.get(projectTokens.reader).get(project)).toMatchObject({
        open_issues: 2,
        closed_issues: 1,
      });
      expect(c.get(projectTokens.listProjects).execute().items[0]).toMatchObject({
        open_issues: 2,
        closed_issues: 1,
      });
    });
  });

  it("pages, and returns no items past the last page with the same total", async () => {
    await inContainer((w) => {
      for (const name of ["a", "b", "c"]) w.c.get(projectTokens.addProject).execute({ name });
      const list = w.c.get(projectTokens.listProjects);
      expect(list.execute({ perPage: 2, page: 2 })).toMatchObject({
        items: [{ name: "c" }],
        total: 3,
        total_pages: 2,
      });
      expect(list.execute({ perPage: 2, page: 5 })).toMatchObject({ items: [], total: 3 });
    });
  });

  it("gets a deleted project by id and nothing for an unknown one", async () => {
    await inContainer(({ c, clock }) => {
      const id = c.get(projectTokens.addProject).execute({ name: "x" });
      clock.advance(3 * 3600);
      c.get(projectTokens.deleteProject).execute(id);
      expect(c.get(projectTokens.reader).get(id)?.deleted_at).toBe("2026-10-14T12:00:00Z");
      expect(c.get(projectTokens.reader).get(404 as ProjectId)).toBeNull();
    });
  });

  it("refuses an unknown status and a field projects do not have", async () => {
    await inContainer((w) => {
      const list = w.c.get(projectTokens.listProjects);
      expect(fails(() => list.execute({ filters: [f("status", "is", "archived")] }))).toMatchObject(
        { field: "filters[0]" },
      );
      expect(fails(() => list.execute({ filters: [f("labels", "isAny", ["x"])] }))).toMatchObject({
        field: "filters[0]",
      });
    });
  });
});
