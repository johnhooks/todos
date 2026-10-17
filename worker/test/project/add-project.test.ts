import { describe, expect, it } from "vitest";
import { projectTokens } from "../../src/project/tokens";
import { inContainer } from "../support/container";
import { fails } from "../support/errors";
import { changesetCount, markProjectDeleted } from "../support/rows";

describe("AddProject", () => {
  it("adds a project and records it with where it came from", async () => {
    await inContainer(({ c, sql }) => {
      const id = c
        .get(projectTokens.addProject)
        .execute({ name: "Launch" }, { via: "cli", reason: "kickoff" });
      expect(c.get(projectTokens.reader).get(id)).toMatchObject({
        name: "Launch",
        status: "active",
      });
      const row = sql.one(
        "SELECT s.op, s.via, s.reason, c.kind, c.project_id, c.issue_id, c.fields FROM changes c JOIN changesets s ON s.id = c.changeset_id",
      );
      expect(row).toEqual({
        op: "add_project",
        via: "cli",
        reason: "kickoff",
        kind: "project_created",
        project_id: id,
        issue_id: null,
        fields: JSON.stringify({ name: [null, "Launch"], status: [null, "active"] }),
      });
    });
  });

  it("refuses a name in use ignoring case, naming the stored spelling", async () => {
    await inContainer(({ c, sql }) => {
      const add = c.get(projectTokens.addProject);
      add.execute({ name: "Launch" });
      expect(fails(() => add.execute({ name: "LAUNCH" }))).toMatchObject({
        code: "conflict",
        field: "name",
        message: 'A project named "Launch" already exists.',
      });
      expect(changesetCount(sql)).toBe(1);
    });
  });

  it("keeps names differing only in letters outside ASCII apart", async () => {
    await inContainer(({ c }) => {
      const add = c.get(projectTokens.addProject);
      add.execute({ name: "Équipe" });
      expect(() => add.execute({ name: "équipe" })).not.toThrow();
      expect(
        c
          .get(projectTokens.listProjects)
          .execute({ sort: { field: "name" } })
          .items.map((p) => p.name),
      ).toEqual(["Équipe", "équipe"]);
    });
  });

  it("refuses the name of a deleted project until it is purged", async () => {
    await inContainer(({ c, sql }) => {
      const add = c.get(projectTokens.addProject);
      markProjectDeleted(sql, add.execute({ name: "Launch" }));
      expect(fails(() => add.execute({ name: "launch" }))).toMatchObject({
        code: "conflict",
        message: 'A deleted project is named "Launch"; restore or purge it.',
      });
    });
  });
});
