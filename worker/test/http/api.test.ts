import { reset } from "cloudflare:test";
import { exports } from "cloudflare:workers";
import { afterEach, describe, expect, it } from "vitest";

afterEach(async () => {
  await reset();
});

interface Sent {
  status: number;
  body: Record<string, unknown>;
}

async function send(method: string, path: string, body?: unknown): Promise<Sent> {
  const init: RequestInit = { method };
  if (body !== undefined) {
    init.body = typeof body === "string" ? body : JSON.stringify(body);
    init.headers = { "content-type": "application/json" };
  }
  const res = await exports.default.fetch(`http://todos.test${path}`, init);
  return { status: res.status, body: await res.json() };
}

const timestamp = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/;

describe("health", () => {
  it("answers after reading the schema version", async () => {
    expect(await send("GET", "/healthz")).toEqual({
      status: 200,
      body: { ok: true, schema_version: 1 },
    });
  });
});

describe("issues", () => {
  it("are added, read back from the same object, and listed", async () => {
    const added = await send("POST", "/api/issues", {
      title: "  Write the plan ",
      priority: "high",
    });
    expect(added.status).toBe(201);
    expect(added.body).toMatchObject({
      title: "Write the plan",
      status: "open",
      priority: "high",
      labels: [],
    });
    expect(added.body.created_at).toMatch(timestamp);

    const read = await send("GET", `/api/issues/${String(added.body.id)}`);
    expect(read.body).toEqual(added.body);

    const listed = await send("GET", "/api/issues");
    expect(listed.body).toMatchObject({ total: 1, page: 1, per_page: 0, total_pages: 1 });
  });

  it("say which field is wrong", async () => {
    expect(await send("POST", "/api/issues", { title: " " })).toEqual({
      status: 400,
      body: { error: { code: "invalid", message: "Title is required.", field: "title" } },
    });
    expect(
      (await send("POST", "/api/issues", { title: "x", status: "waiting" })).body,
    ).toMatchObject({
      error: { field: "waiting_on" },
    });
    expect((await send("POST", "/api/issues", { title: 3 })).body).toMatchObject({
      error: { field: "title" },
    });
  });

  it("close and drop out of the default list", async () => {
    const { body } = await send("POST", "/api/issues", { title: "x" });
    const closed = await send("PATCH", `/api/issues/${String(body.id)}`, {
      status: "done",
      reason: "shipped",
    });
    expect(closed.body.closed_at).toMatch(timestamp);
    expect((await send("GET", "/api/issues")).body.total).toBe(0);
    expect((await send("GET", "/api/issues?status=done")).body.total).toBe(1);

    const history = await send("GET", `/api/issues/${String(body.id)}/history`);
    expect((history.body as unknown as unknown[]).at(-1)).toMatchObject({
      op: "update_issue",
      via: "api",
      reason: "shipped",
    });
  });

  it("carry labels and comments, each change in their history", async () => {
    const { body } = await send("POST", "/api/issues", { title: "x" });
    const path = `/api/issues/${String(body.id)}`;
    await send("PUT", `${path}/labels/Review`);
    const again = await send("PUT", `${path}/labels/review`);
    expect(again.body.labels).toEqual(["Review"]);
    const commented = await send("POST", `${path}/comments`, { body: "Looks good.\n\nShip it." });
    expect(commented.body.comments).toMatchObject([{ body: "Looks good.\n\nShip it." }]);

    const history = await send("GET", `${path}/history`);
    const sets = history.body as unknown as { op: string; via: string }[];
    expect(sets.map((s) => s.op)).toEqual(["add_issue", "add_label", "add_comment"]);
    expect(sets.every((s) => s.via === "api")).toBe(true);
  });

  it("lose a label, and are filtered and paged by query parameters", async () => {
    const project = await send("POST", "/api/projects", { name: "Launch" });
    const { body } = await send("POST", "/api/issues", {
      title: "in",
      project_id: project.body.id,
    });
    await send("POST", "/api/issues", { title: "out" });
    await send("PUT", `/api/issues/${String(body.id)}/labels/review`);
    expect(
      (await send("DELETE", `/api/issues/${String(body.id)}/labels/review`)).body.labels,
    ).toEqual([]);

    const filtered = await send(
      "GET",
      `/api/issues?project_id=${String(project.body.id)}&page=1&per_page=1`,
    );
    expect(filtered.body).toMatchObject({ total: 1, per_page: 1, items: [{ title: "in" }] });
    expect((await send("GET", "/api/issues?status=open,waiting,done")).body.total).toBe(2);
  });

  it("is not found by an unknown id", async () => {
    expect(await send("GET", "/api/issues/999")).toEqual({
      status: 404,
      body: { error: { code: "not_found", message: "Issue 999 does not exist." } },
    });
  });
});

describe("projects", () => {
  it("are unique ignoring case and give sub-issues their project", async () => {
    const project = await send("POST", "/api/projects", {
      name: "Launch",
      target_on: "2026-12-01",
    });
    expect(project.status).toBe(201);
    expect((await send("POST", "/api/projects", { name: "launch" })).body).toMatchObject({
      error: { code: "conflict", field: "name" },
    });

    const parent = await send("POST", "/api/issues", {
      title: "parent",
      project_id: project.body.id,
    });
    const child = await send("POST", "/api/issues", { title: "child", parent_id: parent.body.id });
    expect(child.body).toMatchObject({ project: "Launch", parent: { title: "parent" } });

    const listed = await send("GET", "/api/projects");
    expect(listed.body.items).toMatchObject([{ name: "Launch", open_issues: 2, closed_issues: 0 }]);
    await send("POST", "/api/projects", { name: "Old", status: "done", description: "Shipped." });
    const done = await send("GET", "/api/projects?status=done&page=1&per_page=10");
    expect(done.body).toMatchObject({
      total: 1,
      items: [{ name: "Old", description: "Shipped." }],
    });
  });
});

describe("input", () => {
  it("names a field of the wrong JSON type", async () => {
    expect((await send("POST", "/api/issues", { title: "x", project_id: "1" })).body).toMatchObject(
      {
        error: { code: "invalid", field: "project_id" },
      },
    );
    expect((await send("POST", "/api/issues", ["x"])).body).toMatchObject({
      error: { field: "body" },
    });
    expect((await send("GET", "/api/issues?per_page=lots")).body).toMatchObject({
      error: { field: "per_page" },
    });
    expect((await send("GET", "/api/issues/abc")).body).toMatchObject({ error: { field: "id" } });
  });

  it("changes nothing for an empty patch", async () => {
    const { body } = await send("POST", "/api/issues", { title: "x" });
    const patched = await send("PATCH", `/api/issues/${String(body.id)}`, {});
    expect(patched).toMatchObject({ status: 200, body: { updated_at: body.updated_at } });
  });

  it("finds no issue to label, comment on or patch by an unknown id", async () => {
    for (const [method, path, payload] of [
      ["PUT", "/api/issues/999/labels/x", undefined],
      ["POST", "/api/issues/999/comments", { body: "x" }],
      ["PATCH", "/api/issues/999", { title: "x" }],
      ["GET", "/api/issues/999/history", undefined],
    ] as const) {
      expect((await send(method, path, payload)).status).toBe(404);
    }
  });
});

describe("errors", () => {
  it("answer an unknown path, a wrong method and bad JSON in the same shape", async () => {
    expect(await send("GET", "/nowhere")).toEqual({
      status: 404,
      body: { error: { code: "not_found", message: "Nothing is at /nowhere." } },
    });
    for (const [method, path] of [
      ["POST", "/healthz"],
      ["DELETE", "/api/issues"],
      ["PUT", "/api/issues/1"],
      ["GET", "/api/issues/1/comments"],
      ["POST", "/api/issues/1/labels/x"],
      ["POST", "/api/issues/1/history"],
      ["PATCH", "/api/projects"],
    ] as const) {
      expect(await send(method, path)).toMatchObject({
        status: 405,
        body: { error: { code: "invalid" } },
      });
    }
    expect(await send("POST", "/api/issues", "{not json")).toEqual({
      status: 400,
      body: { error: { code: "invalid", message: "The body must be valid JSON.", field: "body" } },
    });
  });
});
