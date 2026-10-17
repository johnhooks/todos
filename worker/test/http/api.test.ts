import { reset } from "cloudflare:test";
import { exports } from "cloudflare:workers";
import { afterEach, describe, expect, it, vi } from "vitest";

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
  const text = await res.text();
  return {
    status: res.status,
    body: text === "" ? {} : (JSON.parse(text) as Record<string, unknown>),
  };
}

// q writes a view as the ?view= parameter.
const q = (view: unknown) => `view=${encodeURIComponent(JSON.stringify(view))}`;
const f = (field: string, operator: string, value: unknown) => ({ field, operator, value });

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
    expect(
      (await send("GET", `/api/issues?${q({ filters: [f("status", "is", "done")] })}`)).body.total,
    ).toBe(1);

    const history = await send("GET", `/api/issues/${String(body.id)}/history`);
    expect((history.body.items as unknown[]).at(-1)).toMatchObject({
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
    const sets = history.body.items as { op: string; via: string }[];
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
      `/api/issues?${q({ filters: [f("project_id", "is", project.body.id)], page: 1, perPage: 1 })}`,
    );
    expect(filtered.body).toMatchObject({ total: 1, per_page: 1, items: [{ title: "in" }] });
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
    const done = await send(
      "GET",
      `/api/projects?${q({ filters: [f("status", "is", "done")], perPage: 10 })}`,
    );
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
    expect((await send("GET", `/api/issues?${q({ perPage: "lots" })}`)).body).toMatchObject({
      error: { field: "perPage" },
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

describe("write contract", () => {
  it("clears notes and priority with null without changing omitted fields", async () => {
    const added = await send("POST", "/api/issues", {
      title: "Keep this title",
      notes: "Old notes",
      priority: "high",
      owed_to: "Reviewer",
    });
    const path = `/api/issues/${String(added.body.id)}`;
    const cleared = await send("PATCH", path, { notes: null, priority: null });
    expect(cleared).toMatchObject({
      status: 200,
      body: {
        title: "Keep this title",
        notes: "",
        priority: "none",
        owed_to: "Reviewer",
      },
    });
    const history = await send("GET", `${path}/history`);
    expect((history.body.items as unknown[]).at(-1)).toMatchObject({
      changes: [{ fields: { notes: ["Old notes", null], priority: ["high", null] } }],
    });
    for (const field of ["title", "status"]) {
      expect(await send("PATCH", path, { [field]: null })).toMatchObject({
        status: 400,
        body: { error: { field } },
      });
    }
    expect((await send("GET", path)).body).toEqual(cleared.body);
  });

  it("records label reasons and rejects invalid metadata without changing labels", async () => {
    const added = await send("POST", "/api/issues", { title: "Example" });
    const path = `/api/issues/${String(added.body.id)}`;
    expect((await send("PUT", `${path}/labels/review`, { reason: "Ready" })).status).toBe(200);
    for (const method of ["PUT", "DELETE"]) {
      for (const payload of [{ reason: 42 }, { reason: "bad\u0000reason" }, "{bad json"]) {
        expect((await send(method, `${path}/labels/review`, payload)).status).toBe(400);
      }
    }
    expect((await send("GET", path)).body.labels).toEqual(["review"]);
    expect((await send("DELETE", `${path}/labels/review`, { reason: "Reviewed" })).status).toBe(
      200,
    );
    const history = await send("GET", `${path}/history`);
    expect((history.body.items as unknown[]).slice(1)).toMatchObject([
      { op: "add_label", via: "api", reason: "Ready" },
      { op: "remove_label", via: "api", reason: "Reviewed" },
    ]);
  });

  it("rejects unknown and unsupported body keys before applying any changes", async () => {
    const added = await send("POST", "/api/issues", { title: "Original" });
    const path = `/api/issues/${String(added.body.id)}`;
    for (const field of ["links", "source", "titel", "__proto__", "constructor"]) {
      expect(await send("PATCH", path, { title: "Changed", [field]: "ignored?" })).toMatchObject({
        status: 400,
        body: { error: { code: "invalid", field } },
      });
    }
    for (const [method, route, payload] of [
      ["POST", "/api/issues", { title: "New", unknown: true }],
      ["POST", "/api/projects", { name: "Project", unknown: true }],
      ["POST", `${path}/comments`, { body: "Comment", unknown: true }],
      ["PUT", `${path}/labels/review`, { unknown: true }],
      ["DELETE", `${path}/labels/review`, { unknown: true }],
    ] as const) {
      expect(await send(method, route, payload)).toMatchObject({
        status: 400,
        body: { error: { code: "invalid", field: "unknown" } },
      });
    }
    expect((await send("GET", path)).body).toEqual(added.body);
    expect((await send("GET", `${path}/history`)).body.total).toBe(1);
    expect((await send("GET", "/api/issues")).body.total).toBe(1);
    expect((await send("GET", "/api/projects")).body.total).toBe(0);
  });
});

describe("large page numbers", () => {
  it("returns empty pages with totals rather than overflowing SQLite offsets", async () => {
    await send("POST", "/api/issues", { title: "One" });
    await send("POST", "/api/projects", { name: "One" });
    const max = Number.MAX_SAFE_INTEGER;
    for (const route of ["/api/issues", "/api/projects"]) {
      for (const [page, size] of [
        [max, max],
        [max, 2],
        [max, 0],
        [2, max],
      ]) {
        expect(await send("GET", `${route}?${q({ page, perPage: size })}`)).toMatchObject({
          status: 200,
          body: { items: [], total: 1, total_pages: 1 },
        });
      }
      expect(await send("GET", `${route}?${q({ page: 1, perPage: max })}`)).toMatchObject({
        status: 200,
        body: { total: 1, total_pages: 1, items: [{ id: 1 }] },
      });
    }
  });
});

describe("path ids", () => {
  it("are decimal digits only, never read as another id", async () => {
    await send("POST", "/api/issues", { title: "one" });
    for (const id of [
      "0x1",
      "1e0",
      "1.0",
      "%201",
      "01",
      "0",
      "-1",
      "abc",
      "99999999999999999999",
    ]) {
      expect(await send("GET", `/api/issues/${id}`)).toMatchObject({
        status: 400,
        body: { error: { code: "invalid", field: "id" } },
      });
    }
    expect((await send("GET", "/api/issues/1")).status).toBe(200);
  });
});

describe("query parameters on lists", () => {
  it("refuse anything but one view", async () => {
    expect(await send("GET", "/api/issues?status=done")).toMatchObject({
      status: 400,
      body: { error: { field: "status" } },
    });
    expect(await send("GET", `/api/projects?View=${encodeURIComponent("{}")}`)).toMatchObject({
      status: 400,
      body: { error: { field: "View" } },
    });
    expect(await send("GET", `/api/history?${q({})}&${q({ perPage: 1 })}`)).toMatchObject({
      status: 400,
      body: { error: { field: "view" } },
    });
  });
});

describe("an issue's history over HTTP", () => {
  it("takes a view, newest first and one page at a time", async () => {
    const { body } = await send("POST", "/api/issues", { title: "x" });
    await send("PATCH", `/api/issues/${String(body.id)}`, { priority: "high" });
    const page = await send(
      "GET",
      `/api/issues/${String(body.id)}/history?${q({ sort: { field: "at", direction: "desc" }, perPage: 1 })}`,
    );
    expect(page.body).toMatchObject({
      total: 2,
      per_page: 1,
      total_pages: 2,
      items: [{ op: "update_issue" }],
    });
  });

  it("names a bad id as the id", async () => {
    expect(await send("GET", "/api/issues/0/history")).toMatchObject({
      status: 400,
      body: { error: { field: "id" } },
    });
    expect(await send("GET", "/api/issues/1/history?page=2")).toMatchObject({
      status: 400,
      body: { error: { field: "page" } },
    });
  });
});

describe("views over HTTP", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  const raw = (text: string) => `view=${encodeURIComponent(text)}`;

  it("apply every filter", async () => {
    await send("POST", "/api/issues", {
      title: "waiting high",
      status: "waiting",
      waiting_on: "Sam",
      priority: "high",
    });
    await send("POST", "/api/issues", {
      title: "waiting low",
      status: "waiting",
      waiting_on: "Sam",
      priority: "low",
    });
    await send("POST", "/api/issues", { title: "open high", priority: "high" });
    const page = await send(
      "GET",
      `/api/issues?${q({ filters: [f("status", "is", "waiting"), f("priority", "is", "high")] })}`,
    );
    expect(page.body).toMatchObject({ total: 1, items: [{ title: "waiting high" }] });
  });

  it("refuse a repeated key or a key in another case, naming it", async () => {
    expect(await send("GET", `/api/issues?${raw('{"perPage":2,"perPage":3}')}`)).toMatchObject({
      status: 400,
      body: { error: { code: "invalid", field: "perPage" } },
    });
    expect(await send("GET", `/api/projects?${raw('{"PERPAGE":1}')}`)).toMatchObject({
      status: 400,
      body: { error: { field: "PERPAGE" } },
    });
    expect(await send("GET", `/api/history?${raw("{")}`)).toMatchObject({
      status: 400,
      body: { error: { field: "view" } },
    });
    expect(await send("GET", "/api/issues?view=")).toMatchObject({
      status: 400,
      body: { error: { message: "The view is empty." } },
    });
  });

  it("count a page too far to count as past the end", async () => {
    for (let i = 0; i < 3; i++) await send("POST", "/api/issues", { title: "x" });
    const page = await send(
      "GET",
      `/api/issues?${raw('{"page":9223372036854775807,"perPage":2}')}`,
    );
    expect(page.body).toMatchObject({ items: [], total: 3, total_pages: 2 });
  });

  it("read history through a view", async () => {
    const { body } = await send("POST", "/api/issues", { title: "x" });
    const history = await send(
      "GET",
      `/api/history?${q({ filters: [f("issue_id", "is", body.id)] })}`,
    );
    expect(history.body).toMatchObject({ total: 1, items: [{ op: "add_issue", via: "api" }] });
    expect(
      await send("GET", `/api/history?${q({ filters: [f("issue_id", "is", 999)] })}`),
    ).toMatchObject({ status: 404 });
  });

  it("count an issue closed at 03:00 UTC as closed the day before in Chicago", async () => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date("2026-10-15T03:00:00Z"));
    const { body } = await send("POST", "/api/issues", { title: "late" });
    await send("PATCH", `/api/issues/${String(body.id)}`, { status: "done" });
    const every = f("status", "isAny", ["open", "waiting", "done", "dropped"]);
    const on = async (day: string) =>
      (await send("GET", `/api/issues?${q({ filters: [every, f("closed_at", "on", day)] })}`)).body
        .total;
    expect(await on("2026-10-14")).toBe(1);
    expect(await on("2026-10-15")).toBe(0);
  });

  it("end a snooze on the zone's date", async () => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date("2026-10-15T03:00:00Z"));
    await send("POST", "/api/issues", { title: "snoozed", snoozed_until: "2026-10-15" });
    expect((await send("GET", "/api/issues")).body.total).toBe(0);
    vi.setSystemTime(new Date("2026-10-15T05:00:00Z"));
    expect((await send("GET", "/api/issues")).body.total).toBe(1);
  });
});

// The routes of port-store-parity: the HTTP scenarios, and one success and
// one refusal per route.
describe("issue routes", () => {
  const add = async (body: Record<string, unknown> = {}) =>
    (await send("POST", "/api/issues", { title: "x", ...body })).body;

  it("move an issue to another parent with parent_id, and back to the top level with null", async () => {
    const parent = await add({ title: "parent" });
    const child = await add({ title: "child" });
    const path = `/api/issues/${String(child.id)}`;
    expect(await send("PATCH", path, { parent_id: parent.id })).toMatchObject({
      status: 200,
      body: { parent_id: parent.id },
    });
    expect((await send("GET", `/api/issues/${String(parent.id)}`)).body.sub_issues).toMatchObject([
      { id: child.id },
    ]);
    expect(await send("PATCH", path, { parent_id: null })).toMatchObject({
      status: 200,
      body: { parent_id: null },
    });
    expect(await send("PATCH", path, { parent_id: child.id })).toMatchObject({
      status: 400,
      body: { error: { field: "parent_id" } },
    });
  });

  it("take links with a new issue", async () => {
    expect(
      await send("POST", "/api/issues", {
        title: "x",
        links: ["https://github.com/acme/repo/pull/12", "~/notes"],
      }),
    ).toMatchObject({
      status: 400,
      body: { error: { code: "invalid", field: "url" } },
    });
    expect(
      await send("POST", "/api/issues", {
        title: "x",
        links: ["https://github.com/acme/repo/pull/12"],
      }),
    ).toMatchObject({
      status: 201,
      body: { links: [{ ref: "acme/repo#12" }] },
    });
  });

  it("delete, restore and purge an issue, recording the reason", async () => {
    const { id } = await add();
    const path = `/api/issues/${String(id)}`;
    expect(await send("DELETE", path, { reason: "filed twice" })).toMatchObject({
      status: 200,
      body: { deleted_at: expect.stringMatching(timestamp) as unknown },
    });
    expect(await send("DELETE", path)).toMatchObject({ status: 409 });
    expect(await send("POST", `${path}/restore`)).toMatchObject({
      status: 200,
      body: { deleted_at: null },
    });
    expect(await send("POST", `${path}/restore`)).toMatchObject({ status: 409 });
    expect(await send("POST", `${path}/purge`)).toMatchObject({ status: 409 });
    expect((await send("GET", `${path}/history`)).body.items).toMatchObject([
      { op: "add_issue" },
      { op: "delete_issue", via: "api", reason: "filed twice" },
      { op: "restore_issue", via: "api", reason: null },
    ]);
    await send("DELETE", path);
    expect(await send("POST", `${path}/purge`)).toEqual({ status: 204, body: {} });
    expect(await send("GET", path)).toMatchObject({ status: 404 });
    expect(await send("POST", `${path}/purge`, { reason: "a\nb" })).toMatchObject({
      status: 400,
      body: { error: { field: "reason" } },
    });
  });

  it("add and remove a link, the link named in the body", async () => {
    const { id } = await add();
    const path = `/api/issues/${String(id)}/links`;
    expect(await send("POST", path, { url: "https://github.com/Acme/Repo/pull/12" })).toMatchObject(
      {
        status: 201,
        body: { links: [{ kind: "github_pr", ref: "acme/repo#12" }] },
      },
    );
    expect(await send("POST", path, { url: "https://github.com/acme/repo/pull/12" })).toMatchObject(
      { status: 409, body: { error: { field: "url" } } },
    );
    expect(await send("POST", path, { link: "x" })).toMatchObject({
      status: 400,
      body: { error: { field: "link" } },
    });
    expect(await send("DELETE", path, { link: "acme/repo#12", reason: "merged" })).toMatchObject({
      status: 200,
      body: { links: [] },
    });
    expect(await send("DELETE", path, { link: "acme/repo#12" })).toMatchObject({ status: 404 });
    expect(await send("DELETE", path)).toMatchObject({
      status: 400,
      body: { error: { field: "body" } },
    });
  });

  it("add and remove a relation, read from the first issue's side", async () => {
    const a = await add({ title: "a" });
    const b = await add({ title: "b" });
    const path = `/api/issues/${String(a.id)}/relations`;
    expect(await send("POST", path, { kind: "blocked_by", issue_id: b.id })).toMatchObject({
      status: 201,
      body: { relations: [{ kind: "blocked_by", issue_id: b.id, title: "b" }], blocked_by: [b.id] },
    });
    expect(await send("POST", path, { kind: "related", issue_id: b.id })).toMatchObject({
      status: 409,
    });
    expect(await send("POST", path, { kind: "related" })).toMatchObject({
      status: 400,
      body: { error: { field: "issue_id" } },
    });
    expect(await send("POST", path, { kind: "related", issue_id: String(b.id) })).toMatchObject({
      status: 400,
      body: { error: { field: "issue_id" } },
    });
    expect(await send("DELETE", `${path}/${String(b.id)}`)).toMatchObject({
      status: 200,
      body: { relations: [] },
    });
    expect(await send("DELETE", `${path}/${String(b.id)}`)).toMatchObject({ status: 404 });
    expect(await send("DELETE", `${path}/0x2`)).toMatchObject({
      status: 400,
      body: { error: { field: "other" } },
    });
  });
});

describe("comment routes", () => {
  it("delete, restore and purge a comment, answering with its issue", async () => {
    const { id } = (await send("POST", "/api/issues", { title: "x" })).body;
    const added = await send("POST", `/api/issues/${String(id)}/comments`, { body: "note" });
    const comment = String((added.body.comments as { id: number }[])[0]?.id);
    expect(
      await send("DELETE", `/api/comments/${comment}`, { reason: "wrong issue" }),
    ).toMatchObject({ status: 200, body: { id, comments: [] } });
    expect(await send("DELETE", `/api/comments/${comment}`)).toMatchObject({ status: 409 });
    expect(await send("POST", `/api/comments/${comment}/restore`)).toMatchObject({
      status: 200,
      body: { comments: [{ body: "note" }] },
    });
    expect(await send("POST", `/api/comments/${comment}/purge`)).toMatchObject({ status: 409 });
    await send("DELETE", `/api/comments/${comment}`);
    expect(await send("POST", `/api/comments/${comment}/purge`)).toEqual({ status: 204, body: {} });
    expect(await send("POST", `/api/comments/${comment}/restore`)).toMatchObject({ status: 404 });
  });
});

describe("label and project routes", () => {
  it("list labels with their open issue counts, and take no parameters", async () => {
    const open = (await send("POST", "/api/issues", { title: "open" })).body;
    const done = (await send("POST", "/api/issues", { title: "done", status: "done" })).body;
    const gone = (await send("POST", "/api/issues", { title: "gone" })).body;
    for (const issue of [open, done, gone])
      await send("PUT", `/api/issues/${String(issue.id)}/labels/review`);
    await send("DELETE", `/api/issues/${String(gone.id)}`);
    expect(await send("GET", "/api/labels")).toEqual({
      status: 200,
      body: [{ name: "review", open_issues: 1 }],
    });
    expect(await send("GET", "/api/labels?view=%7B%7D")).toMatchObject({
      status: 400,
      body: { error: { field: "view" } },
    });
  });

  it("get, find, update, delete, restore and purge a project", async () => {
    const { id } = (await send("POST", "/api/projects", { name: "Launch" })).body;
    const path = `/api/projects/${String(id)}`;
    expect(await send("GET", path)).toMatchObject({
      status: 200,
      body: { name: "Launch", open_issues: 0 },
    });
    expect(await send("GET", "/api/projects/named/LAUNCH")).toMatchObject({
      status: 200,
      body: { id },
    });
    expect(await send("GET", "/api/projects/named/Lunch")).toMatchObject({ status: 404 });
    expect(await send("PATCH", path, { status: "paused", reason: "on hold" })).toMatchObject({
      status: 200,
      body: { status: "paused" },
    });
    expect(await send("PATCH", path, { owner: "me" })).toMatchObject({
      status: 400,
      body: { error: { field: "owner" } },
    });
    expect(await send("DELETE", path)).toMatchObject({
      status: 200,
      body: { deleted_at: expect.stringMatching(timestamp) as unknown },
    });
    expect(await send("GET", "/api/projects/named/launch")).toMatchObject({
      status: 200,
      body: { id, deleted_at: expect.stringMatching(timestamp) as unknown },
    });
    expect(await send("PATCH", path, { status: "active" })).toMatchObject({ status: 409 });
    expect(await send("POST", `${path}/restore`)).toMatchObject({
      status: 200,
      body: { deleted_at: null },
    });
    expect(await send("POST", `${path}/purge`)).toMatchObject({ status: 409 });
    await send("DELETE", path);
    expect(await send("POST", `${path}/purge`)).toEqual({ status: 204, body: {} });
    expect(await send("GET", path)).toMatchObject({ status: 404 });
    expect(await send("GET", "/api/projects/abc")).toMatchObject({
      status: 400,
      body: { error: { field: "id" } },
    });
  });
});

describe("other methods on the new routes", () => {
  it.each([
    ["GET", "/api/issues/1/restore"],
    ["DELETE", "/api/issues/1/purge"],
    ["GET", "/api/issues/1/links"],
    ["PUT", "/api/issues/1/relations"],
    ["GET", "/api/issues/1/relations/2"],
    ["GET", "/api/comments/1"],
    ["DELETE", "/api/comments/1/restore"],
    ["GET", "/api/comments/1/purge"],
    ["POST", "/api/labels"],
    ["DELETE", "/api/projects/named/x"],
    ["PUT", "/api/projects/1"],
    ["GET", "/api/projects/1/restore"],
    ["GET", "/api/projects/1/purge"],
  ])("refuse %s %s with 405", async (method, path) => {
    expect(await send(method, path)).toMatchObject({
      status: 405,
      body: { error: { code: "invalid" } },
    });
  });
});
