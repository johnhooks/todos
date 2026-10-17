import { describe, expect, it } from "vitest";
import { issueTokens } from "../../src/issue/tokens";
import { projectTokens } from "../../src/project/tokens";
import type { ProjectPatch } from "../../src/project/types";
import type { IssueId, ProjectId } from "../../src/shared/types";
import { inContainer, type Wired } from "../support/container";
import { fails } from "../support/errors";
import { changesetCount } from "../support/rows";

const get = (w: Wired, id: ProjectId) => w.c.get(projectTokens.getProject).execute(id);
const update = (w: Wired, id: ProjectId, patch: ProjectPatch) =>
  w.c.get(projectTokens.updateProject).execute(id, patch);
const addProject = (w: Wired, name: string, extra: { status?: string; targetOn?: string } = {}) =>
  w.c.get(projectTokens.addProject).execute({ name, ...extra });
const addIssue = (
  w: Wired,
  title: string,
  extra: {
    projectId?: ProjectId | null;
    parentId?: IssueId;
    status?: string;
    waitingOn?: string;
  } = {},
) => w.c.get(issueTokens.addIssue).execute({ title, ...extra });
const issue = (w: Wired, id: IssueId) => w.c.get(issueTokens.getIssue).execute(id);

// The Go app's TestUpdateProject cases: a project beside one named Other,
// updated an hour after it was added.
describe("updating a project", () => {
  const setUp = <T>(fn: (w: Wired, id: ProjectId) => T, status?: string) =>
    inContainer((w) => {
      addProject(w, "Other");
      const id = addProject(w, "Billing migration", status === undefined ? {} : { status });
      w.clock.advance(3600);
      return fn(w, id);
    });

  it.each<[string, ProjectPatch, string, string]>([
    ["an unknown status", { status: "archived" }, "invalid", "status"],
    ["renaming onto another project", { name: "OTHER" }, "conflict", "name"],
    ["a name of digits", { name: "2026" }, "invalid", "name"],
    ["a bad target date", { targetOn: "soon" }, "invalid", "target_on"],
  ])("refuses %s, changing nothing", async (_name, patch, code, field) => {
    await setUp((w, id) => {
      const before = get(w, id);
      expect(fails(() => update(w, id, patch))).toMatchObject({ code, field });
      expect(get(w, id)).toEqual(before);
    });
  });

  it("renames to a new case of its own name", async () => {
    await setUp((w, id) => {
      update(w, id, { name: "BILLING MIGRATION" });
      expect(get(w, id).name).toBe("BILLING MIGRATION");
    });
  });

  it("sets the closed time on completing, and records what changed", async () => {
    await setUp((w, id) => {
      expect(update(w, id, { status: "done", description: "Move every invoice." })).toBe(true);
      expect(get(w, id)).toMatchObject({ closed_at: w.clock.now(), updated_at: w.clock.now() });
      expect(w.sql.one("SELECT kind, fields FROM changes ORDER BY id DESC LIMIT 1")).toEqual({
        kind: "project_updated",
        fields: JSON.stringify({
          description: [null, "Move every invoice."],
          status: ["active", "done"],
          closed_at: [null, w.clock.now()],
        }),
      });
    });
  });

  it("clears the closed time on reactivating", async () => {
    await setUp((w, id) => {
      update(w, id, { status: "active" });
      expect(get(w, id).closed_at).toBeNull();
    }, "done");
  });

  it("keeps the closed time from done to dropped", async () => {
    await setUp((w, id) => {
      const before = get(w, id).closed_at;
      update(w, id, { status: "dropped" });
      expect(get(w, id).closed_at).toBe(before);
    }, "done");
  });

  it("sets and clears the target date", async () => {
    await setUp((w, id) => {
      update(w, id, { targetOn: " 2026-12-01 " });
      expect(get(w, id).target_on).toBe("2026-12-01");
      update(w, id, { targetOn: null });
      expect(get(w, id).target_on).toBeNull();
    });
  });

  it("writes nothing for a patch that changes nothing", async () => {
    await setUp((w, id) => {
      const before = [get(w, id), changesetCount(w.sql)];
      expect(update(w, id, { name: " Billing migration ", status: "active" })).toBe(false);
      expect([get(w, id), changesetCount(w.sql)]).toEqual(before);
    });
  });

  it("refuses a missing project and a deleted one", async () => {
    await setUp((w, id) => {
      expect(fails(() => update(w, 999 as ProjectId, { status: "done" }))).toMatchObject({
        code: "not_found",
      });
      w.c.get(projectTokens.deleteProject).execute(id);
      expect(fails(() => update(w, id, { status: "done" }))).toMatchObject({
        code: "conflict",
        message: "Project 2 is deleted.",
      });
      expect(get(w, id).status).toBe("active");
    });
  });

  it("names the deleted project a rename would clash with", async () => {
    await setUp((w, id) => {
      const gone = addProject(w, "Gone");
      w.c.get(projectTokens.deleteProject).execute(gone);
      expect(fails(() => update(w, id, { name: "gone" }))).toMatchObject({
        code: "conflict",
        field: "name",
        message: 'A deleted project is named "Gone"; restore or purge it.',
      });
    });
  });
});

// The Go app's TestIssuesInProjects cases.
describe("issues in projects", () => {
  const setUp = <T>(fn: (w: Wired, p: ProjectId, other: ProjectId) => T) =>
    inContainer((w) => fn(w, addProject(w, "Billing migration"), addProject(w, "Release")));

  it("give a sub-issue its parent's project unless it names another or none", async () => {
    await setUp((w, p, other) => {
      const parent = addIssue(w, "Parent", { projectId: p });
      expect(issue(w, addIssue(w, "Child", { parentId: parent }))).toMatchObject({
        project_id: p,
        project: "Billing migration",
      });
      expect(
        issue(w, addIssue(w, "Child", { parentId: parent, projectId: other })).project_id,
      ).toBe(other);
      expect(
        issue(w, addIssue(w, "Child", { parentId: parent, projectId: null })).project_id,
      ).toBeNull();
    });
  });

  it("leave sub-issues where they are when the parent moves", async () => {
    await setUp((w, p, other) => {
      const parent = addIssue(w, "Parent", { projectId: p });
      const child = addIssue(w, "Child", { parentId: parent });
      w.c.get(issueTokens.updateIssue).execute(parent, { projectId: other });
      expect(issue(w, child).project_id).toBe(p);
    });
  });

  it("can leave their project", async () => {
    await setUp((w, p) => {
      const id = addIssue(w, "x", { projectId: p });
      w.c.get(issueTokens.updateIssue).execute(id, { projectId: null });
      expect(issue(w, id).project_id).toBeNull();
    });
  });

  it("stay open when their project closes, and leave it active when they close", async () => {
    await setUp((w, p, other) => {
      const id = addIssue(w, "x", { projectId: p });
      update(w, p, { status: "done" });
      expect(issue(w, id).status).toBe("open");
      const second = addIssue(w, "y", { projectId: other });
      w.c.get(issueTokens.updateIssue).execute(second, { status: "done" });
      expect(get(w, other).status).toBe("active");
    });
  });

  it("refuse a missing project", async () => {
    await setUp((w) => {
      const id = addIssue(w, "x");
      expect(
        fails(() => w.c.get(issueTokens.updateIssue).execute(id, { projectId: 999 as ProjectId })),
      ).toMatchObject({
        code: "invalid",
        field: "project_id",
      });
    });
  });
});

// The Go app's TestReadingProjects cases, with the Project by name and
// Project found by name ignoring case scenarios.
describe("reading projects", () => {
  it("gets one by id with its live issue counts", async () => {
    await inContainer((w) => {
      const soon = addProject(w, "Soon", { targetOn: "2026-11-01" });
      addIssue(w, "open", { projectId: soon });
      addIssue(w, "waiting", { projectId: soon, status: "waiting", waitingOn: "QA" });
      addIssue(w, "done", { projectId: soon, status: "done" });
      w.c.get(issueTokens.deleteIssue).execute(addIssue(w, "deleted", { projectId: soon }));
      expect(get(w, soon)).toMatchObject({ name: "Soon", open_issues: 2, closed_issues: 1 });
      expect(fails(() => get(w, 999 as ProjectId))).toMatchObject({
        code: "not_found",
        message: "Project 999 does not exist.",
      });
    });
  });

  it("lists active and paused ones by target date, then name", async () => {
    await inContainer((w) => {
      const later = addProject(w, "Later");
      update(w, later, { targetOn: "2026-12-01" });
      addProject(w, "Soon", { targetOn: "2026-11-01" });
      addProject(w, "Alpha undated");
      addProject(w, "Paused", { status: "paused" });
      addProject(w, "Finished", { status: "done" });
      expect(
        w.c
          .get(projectTokens.listProjects)
          .execute({})
          .items.map((p) => p.name),
      ).toEqual(["Soon", "Later", "Alpha undated", "Paused"]);
    });
  });

  it("finds one by name ignoring ASCII case, deleted or not", async () => {
    await inContainer((w) => {
      const id = addProject(w, "Launch");
      const byName = w.c.get(projectTokens.projectByName);
      expect(byName.execute("LAUNCH").id).toBe(id);
      expect(byName.execute(" launch ").id).toBe(id);
      w.c.get(projectTokens.deleteProject).execute(id);
      expect(byName.execute("launch")).toMatchObject({ id, deleted_at: w.clock.now() });
      expect(fails(() => byName.execute(" Lunch "))).toMatchObject({
        code: "not_found",
        message: 'Project "Lunch" does not exist.',
      });
    });
  });
});
