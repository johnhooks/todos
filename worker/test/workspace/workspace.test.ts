import { env } from "cloudflare:workers";
import { afterEach, describe, expect, it, vi } from "vitest";
import { InvalidError } from "../../src/shared/domain/invalid-error";
import { outcome } from "../../src/workspace/outcome";

afterEach(() => {
  vi.restoreAllMocks();
});

describe("outcome", () => {
  it("returns a domain error as its code, message and field", () => {
    expect(
      outcome("add_issue", () => {
        throw new InvalidError("title", "Title is required.");
      }),
    ).toEqual({
      ok: false,
      error: { code: "invalid", message: "Title is required.", field: "title" },
    });
  });

  it("hides anything else behind an internal error and logs its detail", () => {
    const log = vi.spyOn(console, "error").mockImplementation(() => undefined);
    const result = outcome("add_issue", () => {
      throw new Error("SQLITE_CONSTRAINT: UNIQUE constraint failed: labels.name");
    });
    expect(result).toEqual({
      ok: false,
      error: { code: "internal", message: "Something went wrong; details are in the log." },
    });
    expect(log).toHaveBeenCalledWith(
      expect.objectContaining({
        op: "add_issue",
        error: expect.stringContaining("UNIQUE constraint") as unknown,
      }),
    );
  });
});

describe("the Workspace RPC methods", () => {
  const stub = () => env.WORKSPACE.getByName(`rpc-${crypto.randomUUID()}`);

  it("check ids on arrival, naming the field", async () => {
    const ws = stub();
    expect(await ws.getIssue(0)).toMatchObject({
      ok: false,
      error: { code: "invalid", field: "id" },
    });
    expect(await ws.getIssue(1.5)).toMatchObject({
      ok: false,
      error: { code: "invalid", field: "id" },
    });
    expect(await ws.addIssue({ title: "x", parentId: -1 })).toMatchObject({
      ok: false,
      error: { field: "parent_id" },
    });
    expect(await ws.listIssues({ projectId: 0 })).toMatchObject({
      ok: false,
      error: { field: "project_id" },
    });
  });

  it("return plain views that survive the RPC boundary", async () => {
    const ws = stub();
    const added = await ws.addIssue({ title: "x", priority: "low" });
    expect(added).toMatchObject({
      ok: true,
      value: { title: "x", priority: "low", comments: [], sub_issues: [] },
    });
    const listed = await ws.listIssues({ status: ["open"] });
    expect(listed).toMatchObject({ ok: true, value: { total: 1 } });
  });
});
