import { describe, expect, it } from "vitest";
import { Project } from "../../src/project/domain/project";
import { ConflictError } from "../../src/shared/domain/conflict-error";
import type { ProjectId, Timestamp } from "../../src/shared/types";
import { fails } from "../support/errors";

const t0 = "2026-10-14T09:00:00Z" as Timestamp;

describe("a new project", () => {
  it("is active, undated and open unless given", () => {
    expect(Project.draft({ name: "  Launch " }, t0)).toEqual({
      name: "Launch",
      description: "",
      status: "active",
      targetOn: null,
      createdAt: t0,
      updatedAt: t0,
      closedAt: null,
      deletedAt: null,
    });
  });

  it("records when it closed when added as done or dropped", () => {
    expect(Project.draft({ name: "Old", status: "done" }, t0).closedAt).toBe(t0);
    expect(Project.draft({ name: "Gone", status: "dropped" }, t0).closedAt).toBe(t0);
  });

  it("keeps a description's line breaks and stores \\r\\n as \\n", () => {
    expect(Project.draft({ name: "x", description: "one\r\ntwo" }, t0).description).toBe(
      "one\ntwo",
    );
  });

  it("refuses a name of digits alone, which would read as an id", () => {
    const err = fails(() => Project.draft({ name: "2026" }, t0));
    expect(err).toMatchObject({ code: "invalid", field: "name" });
    expect(Project.draft({ name: "2026 launch" }, t0).name).toBe("2026 launch");
  });

  it.each([
    ["name", { name: " " }],
    ["status", { name: "x", status: "archived" }],
    ["target_on", { name: "x", targetOn: "next week" }],
  ])("rejects a bad %s", (field, input) => {
    expect(fails(() => Project.draft(input, t0))).toMatchObject({ code: "invalid", field });
  });

  it("records every field set, an empty description as none", () => {
    const p = Project.fromState({
      ...Project.draft({ name: "Launch", targetOn: "2026-12-01" }, t0),
      id: 1 as ProjectId,
    });
    expect(p.createdFields()).toEqual({
      name: [null, "Launch"],
      status: [null, "active"],
      target_on: [null, "2026-12-01"],
    });
  });

  it("refuses work once deleted", () => {
    const p = Project.fromState({
      ...Project.draft({ name: "x" }, t0),
      id: 1 as ProjectId,
      deletedAt: t0,
    });
    expect(() => {
      p.assertLive();
    }).toThrow(ConflictError);
  });
});
