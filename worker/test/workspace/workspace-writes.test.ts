import { env } from "cloudflare:workers";
import { describe, expect, it } from "vitest";
import type { IssueDetailView } from "../../src/issue/types";
import type { Outcome } from "../../src/workspace/types";
import { withWorkspace } from "../support/workspace";

// Each method of the change, over real RPC: one success, a wrong type or an
// unknown key, and its other error outcomes.

const stub = () => env.WORKSPACE.getByName(`writes-${crypto.randomUUID()}`);
const refused = (code: string, field?: string) => ({
  ok: false,
  error: field === undefined ? { code } : { code, field },
});

function value<T>(o: Outcome<T>): T {
  if (!o.ok) throw new Error(`expected success, got ${o.error.code}: ${o.error.message}`);
  return o.value;
}

async function issue(ws: ReturnType<typeof stub>, title = "x"): Promise<IssueDetailView> {
  return value(await ws.addIssue({ title }));
}

describe("issue writes over RPC", () => {
  it("delete, restore and purge, answering with the issue or null", async () => {
    const ws = stub();
    const { id } = await issue(ws);
    expect(await ws.deleteIssue(id, { reason: "filed by mistake" })).toMatchObject({
      ok: true,
      value: { id, deleted_at: expect.any(String) as unknown },
    });
    expect(await ws.restoreIssue(id)).toMatchObject({ ok: true, value: { deleted_at: null } });
    await ws.deleteIssue(id);
    expect(await ws.purgeIssue(id)).toEqual({ ok: true, value: null });
    expect(await ws.getIssue(id)).toMatchObject(refused("not_found"));
  });

  it("refuse wrong types, a bad reason and the wrong state", async () => {
    const ws = stub();
    const { id } = await issue(ws);
    expect(await ws.deleteIssue("1" as never)).toMatchObject(refused("invalid", "id"));
    expect(await ws.deleteIssue(id, { why: "x" } as never)).toMatchObject(
      refused("invalid", "why"),
    );
    expect(await ws.purgeIssue(id, { reason: "a\nb" })).toMatchObject(refused("invalid", "reason"));
    expect(await ws.restoreIssue(id)).toMatchObject(refused("conflict"));
    expect(await ws.purgeIssue(id)).toMatchObject(refused("conflict"));
    expect(await ws.deleteIssue(999)).toMatchObject(refused("not_found"));
  });

  it("move an issue between parents with parentId", async () => {
    const ws = stub();
    const parent = await issue(ws, "parent");
    const child = await issue(ws, "child");
    expect(await ws.updateIssue(child.id, { parentId: parent.id })).toMatchObject({
      ok: true,
      value: { parent_id: parent.id },
    });
    expect(await ws.updateIssue(child.id, { parentId: null })).toMatchObject({
      value: { parent_id: null },
    });
    expect(await ws.updateIssue(child.id, { parentId: "1" } as never)).toMatchObject(
      refused("invalid", "parent_id"),
    );
    expect(await ws.updateIssue(parent.id, { parentId: parent.id })).toMatchObject(
      refused("invalid", "parent_id"),
    );
  });

  it("take links with a new issue, refusing a list that is not of strings", async () => {
    const ws = stub();
    expect(
      await ws.addIssue({ title: "x", links: ["https://github.com/acme/repo/pull/12"] }),
    ).toMatchObject({
      value: { links: [{ ref: "acme/repo#12" }] },
    });
    expect(await ws.addIssue({ title: "x", links: "https://example.com" } as never)).toMatchObject(
      refused("invalid", "links"),
    );
    expect(await ws.addIssue({ title: "x", links: [5] } as never)).toMatchObject(
      refused("invalid", "links"),
    );
  });
});

describe("comment writes over RPC", () => {
  it("delete, restore and purge, answering with the comment's issue or null", async () => {
    const ws = stub();
    const added = value(await ws.addComment((await issue(ws)).id, "note"));
    const commentId = added.comments[0]?.id ?? 0;
    expect(await ws.deleteComment(commentId)).toMatchObject({
      ok: true,
      value: { id: added.id, comments: [] },
    });
    expect(await ws.restoreComment(commentId)).toMatchObject({
      value: { comments: [{ id: commentId }] },
    });
    await ws.deleteComment(commentId);
    expect(await ws.purgeComment(commentId)).toEqual({ ok: true, value: null });
  });

  it("refuse a wrong type, a live comment's purge and a missing comment", async () => {
    const ws = stub();
    const added = value(await ws.addComment((await issue(ws)).id, "note"));
    const commentId = added.comments[0]?.id ?? 0;
    expect(await ws.deleteComment(null as never)).toMatchObject(refused("invalid", "id"));
    expect(await ws.purgeComment(commentId)).toMatchObject(refused("conflict"));
    expect(await ws.restoreComment(999)).toMatchObject(refused("not_found"));
  });
});

describe("links and relations over RPC", () => {
  it("add and remove links, answering with the issue", async () => {
    const ws = stub();
    const { id } = await issue(ws);
    expect(await ws.addLink(id, "https://github.com/Acme/Repo/pull/12")).toMatchObject({
      value: { links: [{ kind: "github_pr", ref: "acme/repo#12" }] },
    });
    expect(await ws.addLink(id, "https://github.com/acme/repo/pull/12")).toMatchObject(
      refused("conflict", "url"),
    );
    expect(await ws.addLink(id, 12 as never)).toMatchObject(refused("invalid", "url"));
    expect(await ws.removeLink(id, "acme/repo#12")).toMatchObject({ value: { links: [] } });
    expect(await ws.removeLink(id, "acme/repo#12")).toMatchObject(refused("not_found"));
    expect(await ws.removeLink(id, undefined as never)).toMatchObject(refused("invalid", "link"));
  });

  it("add and remove relations, answering with the first issue", async () => {
    const ws = stub();
    const a = await issue(ws, "a");
    const b = await issue(ws, "b");
    expect(await ws.addRelation(a.id, "blocks", b.id)).toMatchObject({
      value: { id: a.id, relations: [{ kind: "blocks", issue_id: b.id }] },
    });
    expect(await ws.getIssue(b.id)).toMatchObject({ value: { blocked_by: [a.id] } });
    expect(await ws.addRelation(a.id, "depends", b.id)).toMatchObject(refused("invalid", "kind"));
    expect(await ws.addRelation(a.id, "related", "2" as never)).toMatchObject(
      refused("invalid", "issue_id"),
    );
    expect(await ws.addRelation(b.id, "blocks", a.id)).toMatchObject(refused("conflict"));
    expect(await ws.removeRelation(b.id, a.id)).toMatchObject({
      value: { relations: [], blocked_by: [] },
    });
    expect(await ws.removeRelation(b.id, a.id)).toMatchObject(refused("not_found"));
    expect(await ws.removeRelation(b.id, 0)).toMatchObject(refused("invalid", "issue_id"));
  });
});

describe("projects and labels over RPC", () => {
  it("get, find, update, delete, restore and purge a project", async () => {
    const ws = stub();
    const { id } = value(await ws.addProject({ name: "Launch" }));
    expect(await ws.getProject(id)).toMatchObject({ value: { name: "Launch" } });
    expect(await ws.projectByName("LAUNCH")).toMatchObject({ value: { id } });
    expect(await ws.updateProject(id, { status: "paused", targetOn: "2026-12-01" })).toMatchObject({
      value: { status: "paused", target_on: "2026-12-01" },
    });
    expect(await ws.deleteProject(id)).toMatchObject({
      value: { deleted_at: expect.any(String) as unknown },
    });
    expect(await ws.restoreProject(id)).toMatchObject({ value: { deleted_at: null } });
    await ws.deleteProject(id);
    expect(await ws.purgeProject(id)).toEqual({ ok: true, value: null });
    expect(await ws.getProject(id)).toMatchObject(refused("not_found"));
  });

  it("refuse wrong types, unknown keys and the wrong state", async () => {
    const ws = stub();
    const { id } = value(await ws.addProject({ name: "Launch" }));
    expect(await ws.getProject(-1)).toMatchObject(refused("invalid", "id"));
    expect(await ws.projectByName(5 as never)).toMatchObject(refused("invalid", "name"));
    expect(await ws.projectByName("Lunch")).toMatchObject(refused("not_found"));
    expect(await ws.updateProject(id, { targetOn: 20261201 } as never)).toMatchObject(
      refused("invalid", "target_on"),
    );
    expect(await ws.updateProject(id, { owner: "me" } as never)).toMatchObject(
      refused("invalid", "owner"),
    );
    expect(await ws.updateProject(id, "x" as never)).toMatchObject(refused("invalid", "patch"));
    expect(await ws.restoreProject(id)).toMatchObject(refused("conflict"));
    expect(await ws.purgeProject(id)).toMatchObject(refused("conflict"));
    expect(await ws.deleteProject(999)).toMatchObject(refused("not_found"));
  });

  it("list labels with their open issue counts", async () => {
    const ws = stub();
    const { id } = await issue(ws);
    await ws.addLabel(id, "review");
    expect(await ws.listLabels()).toEqual({
      ok: true,
      value: [{ name: "review", open_issues: 1 }],
    });
  });
});

// The Go app's TestRejectedLinkIsNotLogged, for a link added on its own.
describe("a rejected link added on its own", () => {
  it("is not logged", async () => {
    await withWorkspace((ws, log) => {
      const added = ws.addIssue({ title: "x" });
      if (!added.ok) throw new Error("expected the issue to be added");
      expect(ws.addLink(added.value.id, "link-zebra")).toMatchObject(refused("invalid", "url"));
      expect(JSON.stringify(log.entries)).not.toContain("zebra");
    });
  });
});
