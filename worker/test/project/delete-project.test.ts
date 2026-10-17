import { describe, expect, it } from "vitest";
import { issueTokens } from "../../src/issue/tokens";
import { projectTokens } from "../../src/project/tokens";
import type { IssueId, ProjectId } from "../../src/shared/types";
import { inContainer, type Wired } from "../support/container";
import { fails } from "../support/errors";

const del = (w: Wired, id: ProjectId) => {
  w.c.get(projectTokens.deleteProject).execute(id);
};
const restore = (w: Wired, id: ProjectId) => {
  w.c.get(projectTokens.restoreProject).execute(id);
};
const purge = (w: Wired, id: ProjectId) => {
  w.c.get(projectTokens.purgeProject).execute(id);
};
const project = (w: Wired, id: ProjectId) => w.c.get(projectTokens.reader).get(id);
const issue = (w: Wired, id: IssueId) => w.c.get(issueTokens.getIssue).execute(id);
const addProject = (w: Wired, name: string) => w.c.get(projectTokens.addProject).execute({ name });

// setUp adds a project holding one issue and moves the clock on an hour.
function setUp<T>(fn: (w: Wired, p: ProjectId, i: IssueId) => T): Promise<T> {
  return inContainer((w) => {
    const p = addProject(w, "Billing migration");
    const i = w.c.get(issueTokens.addIssue).execute({ title: "a", projectId: p });
    w.clock.advance(3600);
    return fn(w, p, i);
  });
}

// The Go app's TestDeleteProject cases.
describe("deleting a project", () => {
  it("leaves its issues as they were", async () => {
    await setUp((w, p, i) => {
      const before = issue(w, i);
      del(w, p);
      expect(issue(w, i)).toEqual(before);
      expect(before).toMatchObject({ project_id: p, project: "Billing migration" });
    });
  });

  it("is undone by a restore", async () => {
    await setUp((w, p) => {
      const before = project(w, p);
      del(w, p);
      restore(w, p);
      expect(project(w, p)).toEqual(before);
    });
  });

  it("hides it from the list unless asked for, deleted ones in name order", async () => {
    await setUp((w, p) => {
      const older = addProject(w, "Older");
      const live = addProject(w, "Live");
      del(w, older);
      w.clock.advance(3600);
      del(w, p);
      const list = (filters: { field: string; operator: string; value: unknown }[]) =>
        w.c
          .get(projectTokens.listProjects)
          .execute({ filters })
          .items.map((x) => x.id);
      expect(
        list([
          { field: "status", operator: "isAny", value: ["active", "paused", "done", "dropped"] },
        ]),
      ).toEqual([live]);
      expect(list([{ field: "deleted", operator: "is", value: true }])).toEqual([p, older]);
      expect(project(w, p)?.deleted_at).toBe(w.clock.now());
    });
  });

  it.each<[string, (w: Wired, p: ProjectId, i: IssueId) => unknown, string]>([
    [
      "moving an issue into a deleted project",
      (w, p) => {
        const other = w.c.get(issueTokens.addIssue).execute({ title: "other" });
        del(w, p);
        return w.c.get(issueTokens.updateIssue).execute(other, { projectId: p });
      },
      "conflict",
    ],
    [
      "adding an issue to a deleted project",
      (w, p) => {
        del(w, p);
        return w.c.get(issueTokens.addIssue).execute({ title: "new", projectId: p });
      },
      "conflict",
    ],
    [
      "a sub-issue taking a deleted project from its parent",
      (w, p, i) => {
        del(w, p);
        return w.c.get(issueTokens.addIssue).execute({ title: "new", parentId: i });
      },
      "conflict",
    ],
    [
      "the name of a deleted project",
      (w, p) => {
        del(w, p);
        return addProject(w, "billing migration");
      },
      "conflict",
    ],
    [
      "deleting twice",
      (w, p) => {
        del(w, p);
        del(w, p);
      },
      "conflict",
    ],
    [
      "purging a live project",
      (w, p) => {
        purge(w, p);
      },
      "conflict",
    ],
    [
      "restoring a live project",
      (w, p) => {
        restore(w, p);
      },
      "conflict",
    ],
    [
      "a missing project",
      (w) => {
        del(w, 999 as ProjectId);
      },
      "not_found",
    ],
    [
      "purging a missing project",
      (w) => {
        purge(w, 999 as ProjectId);
      },
      "not_found",
    ],
    [
      "restoring a missing project",
      (w) => {
        restore(w, 999 as ProjectId);
      },
      "not_found",
    ],
  ])("refuses %s, leaving the project and its one issue", async (_name, write, code) => {
    await setUp((w, p, i) => {
      expect(fails(() => write(w, p, i)).code).toBe(code);
      expect(project(w, p)).toMatchObject({ name: "Billing migration", status: "active" });
      expect(w.sql.one("SELECT count(*) AS n FROM projects")).toEqual({ n: 1 });
      expect(w.sql.all("SELECT id FROM issues WHERE project_id = ?", p)).toEqual([{ id: i }]);
    });
  });

  it("names the deleted project that holds a name", async () => {
    await setUp((w, p) => {
      del(w, p);
      expect(fails(() => addProject(w, "BILLING MIGRATION"))).toMatchObject({
        field: "name",
        message: 'A deleted project is named "Billing migration"; restore or purge it.',
      });
    });
  });
});

// The Go app's purge cases from TestDeleteProject, TestProjectChanges and
// TestPurgeErasesHistory.
describe("purging a project", () => {
  it("removes it and takes it off its issues, deleted ones included, moving their updated time", async () => {
    await setUp((w, p, i) => {
      const gone = w.c.get(issueTokens.addIssue).execute({ title: "deleted", projectId: p });
      w.c.get(issueTokens.deleteIssue).execute(gone);
      del(w, p);
      w.clock.advance(60);
      purge(w, p);
      expect(project(w, p)).toBeNull();
      expect(issue(w, i)).toMatchObject({
        project_id: null,
        project: null,
        updated_at: w.clock.now(),
      });
      expect(issue(w, gone)).toMatchObject({
        project_id: null,
        deleted_at: expect.any(String) as unknown,
      });
    });
  });

  it("records the change on each issue and erases only the project's own changes", async () => {
    await setUp((w, p, i) => {
      w.c.get(issueTokens.updateIssue).execute(i, { title: "renamed" });
      del(w, p);
      purge(w, p);
      expect(w.sql.all("SELECT * FROM changes WHERE project_id = ?", p)).toEqual([]);
      expect(
        w.sql.all(
          "SELECT s.op, c.kind, c.fields FROM changes c JOIN changesets s ON s.id = c.changeset_id WHERE c.issue_id = ? ORDER BY c.id",
          i,
        ),
      ).toEqual([
        { op: "add_issue", kind: "issue_created", fields: expect.any(String) as unknown },
        {
          op: "update_issue",
          kind: "issue_updated",
          fields: JSON.stringify({ title: ["a", "renamed"] }),
        },
        {
          op: "purge_project",
          kind: "issue_updated",
          fields: JSON.stringify({ project_id: [p, null] }),
        },
      ]);
      expect(
        w.sql.one(
          "SELECT count(*) AS n FROM changesets s WHERE NOT EXISTS (SELECT 1 FROM changes c WHERE c.changeset_id = s.id)",
        ),
      ).toEqual({ n: 0 });
    });
  });

  it("frees its name, and never gives its id to another project", async () => {
    await setUp((w, p) => {
      del(w, p);
      purge(w, p);
      expect(addProject(w, "Billing migration")).toBeGreaterThan(p);
    });
  });
});

describe("project history", () => {
  it("records deleting and restoring", async () => {
    await setUp((w, p) => {
      del(w, p);
      restore(w, p);
      expect(
        w.sql.all("SELECT kind, fields FROM changes WHERE project_id = ? ORDER BY id", p),
      ).toEqual([
        { kind: "project_created", fields: expect.any(String) as unknown },
        { kind: "project_deleted", fields: "{}" },
        { kind: "project_restored", fields: "{}" },
      ]);
    });
  });
});
