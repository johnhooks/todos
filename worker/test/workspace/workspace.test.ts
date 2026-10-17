import { env } from "cloudflare:workers";
import { describe, expect, it } from "vitest";
import { InvalidError } from "../../src/shared/domain/invalid-error";
import { outcome } from "../../src/workspace/outcome";
import { RecordingLogger } from "../support/recording-logger";

describe("outcome", () => {
  it("returns a domain error as its code, message and field", () => {
    const log = new RecordingLogger();
    expect(
      outcome(
        "add_issue",
        () => {
          throw new InvalidError("title", "Title is required.");
        },
        log,
      ),
    ).toEqual({
      ok: false,
      error: { code: "invalid", message: "Title is required.", field: "title" },
    });
    expect(log.entries).toEqual([]);
  });

  it("hides anything else behind an internal error and logs its detail", () => {
    const log = new RecordingLogger();
    const cause = new Error("SQLITE_CONSTRAINT: UNIQUE constraint failed: labels.name");
    const result = outcome(
      "add_issue",
      () => {
        throw cause;
      },
      log,
    );
    expect(result).toEqual({
      ok: false,
      error: { code: "internal", message: "Something went wrong; details are in the log." },
    });
    expect(log.entries).toEqual([
      {
        level: "error",
        message: "operation failed",
        context: { op: "add_issue", exception: cause },
      },
    ]);
  });
});

describe("the Workspace list methods", () => {
  const stub = () => env.WORKSPACE.getByName(`list-${crypto.randomUUID()}`);

  it("refuse a key in another case in a view object", async () => {
    expect(await stub().listIssues({ PERPAGE: 1 })).toMatchObject({
      ok: false,
      error: { code: "invalid", field: "PERPAGE" },
    });
  });

  it("show the defaults of no view", async () => {
    const result = await stub().listIssues();
    expect(result).toMatchObject({
      ok: true,
      value: {
        items: [],
        view: {
          filters: [
            { field: "status", operator: "isAny", value: ["open", "waiting"] },
            { field: "snoozed", operator: "is", value: false },
            { field: "deleted", operator: "is", value: false },
          ],
          sort: { field: "priority", direction: "asc" },
          page: 1,
        },
      },
    });
  });

  it("list projects and history through views", async () => {
    const ws = stub();
    const added = await ws.addIssue({ title: "x" });
    if (!added.ok) throw new Error("expected the issue to be added");
    expect(await ws.listProjects()).toMatchObject({ ok: true, value: { total: 0 } });
    expect(
      await ws.listHistory({
        filters: [{ field: "issue_id", operator: "is", value: added.value.id }],
      }),
    ).toMatchObject({
      ok: true,
      value: { total: 1, items: [{ op: "add_issue" }] },
    });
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
    expect(
      await ws.listIssues({ filters: [{ field: "project_id", operator: "is", value: 0 }] }),
    ).toMatchObject({
      ok: false,
      error: { field: "filters[0]" },
    });
  });

  it("return plain views that survive the RPC boundary", async () => {
    const ws = stub();
    const added = await ws.addIssue({ title: "x", priority: "low" });
    expect(added).toMatchObject({
      ok: true,
      value: { title: "x", priority: "low", comments: [], sub_issues: [] },
    });
    const listed = await ws.listIssues({
      filters: [{ field: "status", operator: "is", value: "open" }],
    });
    expect(listed).toMatchObject({ ok: true, value: { total: 1 } });
  });
});

describe("the Workspace RPC inputs", () => {
  const stub = () => env.WORKSPACE.getByName(`inputs-${crypto.randomUUID()}`);
  const refused = (field: string) => ({ ok: false, error: { code: "invalid", field } });

  it("refuse a wrong type, naming the field in snake_case", async () => {
    const ws = stub();
    expect(await ws.addIssue({ title: 5 } as never)).toMatchObject(refused("title"));
    expect(await ws.addIssue({ title: "x", waitingOn: 3 } as never)).toMatchObject(
      refused("waiting_on"),
    );
    expect(await ws.addIssue({ title: "x", projectId: "1" } as never)).toMatchObject(
      refused("project_id"),
    );
    expect(await ws.addIssue("x" as never)).toMatchObject(refused("input"));
    expect(await ws.addProject({ name: 5 } as never)).toMatchObject(refused("name"));
    expect(await ws.addProject({ name: "x", targetOn: 20261201 } as never)).toMatchObject(
      refused("target_on"),
    );
  });

  it("refuse an unknown or unsupported key", async () => {
    const ws = stub();
    expect(await ws.addIssue({ title: "x", titel: "y" } as never)).toMatchObject(refused("titel"));
    const added = await ws.addIssue({ title: "x" });
    if (!added.ok) throw new Error("expected the issue to be added");
    expect(await ws.updateIssue(added.value.id, { source: "y" } as never)).toMatchObject(
      refused("source"),
    );
    expect(await ws.updateIssue(added.value.id, { notes: 5 } as never)).toMatchObject(
      refused("notes"),
    );
  });

  it("check a comment body, a label name and where a write came from", async () => {
    const ws = stub();
    const added = await ws.addIssue({ title: "x" });
    if (!added.ok) throw new Error("expected the issue to be added");
    const id = added.value.id;
    expect(await ws.addComment(id, 5 as never)).toMatchObject(refused("body"));
    expect(await ws.addLabel(id, null as never)).toMatchObject(refused("label"));
    expect(await ws.removeLabel(id, [] as never)).toMatchObject(refused("label"));
    expect(await ws.addComment(id, "ok", { via: 5 } as never)).toMatchObject(refused("via"));
    expect(await ws.addComment(id, "ok", "api" as never)).toMatchObject(refused("meta"));
    expect(await ws.addComment(id, "ok", { reason: "checked" })).toMatchObject({ ok: true });
  });
});

describe("an issue's history over RPC", () => {
  it("takes a view, with the issue added to its filters", async () => {
    const ws = env.WORKSPACE.getByName(`history-${crypto.randomUUID()}`);
    const added = await ws.addIssue({ title: "x" });
    if (!added.ok) throw new Error("expected the issue to be added");
    await ws.updateIssue(added.value.id, { priority: "high" });
    const page = await ws.listIssueHistory(added.value.id, {
      sort: { field: "at", direction: "desc" },
      perPage: 1,
    });
    expect(page).toMatchObject({
      ok: true,
      value: { total: 2, per_page: 1, items: [{ op: "update_issue" }] },
    });
    expect(await ws.listIssueHistory(0)).toMatchObject({ ok: false, error: { field: "id" } });
    expect(await ws.listIssueHistory(999)).toMatchObject({
      ok: false,
      error: { code: "not_found" },
    });
  });
});
