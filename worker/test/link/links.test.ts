import { describe, expect, it } from "vitest";
import { issueTokens } from "../../src/issue/tokens";
import { linkTokens } from "../../src/link/tokens";
import type { IssueId } from "../../src/shared/types";
import { inContainer, type Wired } from "../support/container";
import { fails } from "../support/errors";
import { changesetCount } from "../support/rows";
import { withWorkspace } from "../support/workspace";

const pr = "https://github.com/acme/repo/pull/12";
const ticket = "https://linear.app/acme/issue/ABC-123";

const add = (w: Wired, title: string, links?: string[]) =>
  w.c.get(issueTokens.addIssue).execute({ title, ...(links === undefined ? {} : { links }) });
const addLink = (w: Wired, id: IssueId, input: string) =>
  w.c.get(linkTokens.addLink).execute(id, input);
const removeLink = (w: Wired, id: IssueId, input: string) =>
  w.c.get(linkTokens.removeLink).execute(id, input);
const detail = (w: Wired, id: IssueId) => w.c.get(issueTokens.getIssue).execute(id);
const refs = (w: Wired, id: IssueId) => detail(w, id).links.map((l) => l.ref);

// The Go app's TestIssueLinks cases, each on two fresh issues.
describe("an issue's links", () => {
  const twoIssues = (fn: (w: Wired, a: IssueId, b: IssueId) => void) =>
    inContainer((w) => {
      fn(w, add(w, "a"), add(w, "b"));
    });

  it("start with empty cached state", async () => {
    await twoIssues((w, a) => {
      const l = addLink(w, a, pr);
      expect(detail(w, a).links).toEqual([
        {
          id: l.id,
          kind: "github_pr",
          ref: "acme/repo#12",
          url: pr,
          title: null,
          state: null,
          detail: null,
          checked_at: null,
          created_at: "2026-10-14T09:00:00Z",
        },
      ]);
    });
  });

  it("hold one ref once per issue", async () => {
    await twoIssues((w, a) => {
      addLink(w, a, pr);
      expect(
        fails(() => addLink(w, a, "https://github.com/Acme/repo/pull/12/files")),
      ).toMatchObject({
        code: "conflict",
        field: "url",
        message: "Issue 1 already links to acme/repo#12.",
      });
    });
  });

  it("may share a ref with another issue", async () => {
    await twoIssues((w, a, b) => {
      addLink(w, a, ticket);
      addLink(w, b, `${ticket}/slug`);
      expect(refs(w, b)).toEqual(["ABC-123"]);
    });
  });

  it("can be added to a done issue, which stays done", async () => {
    await twoIssues((w, a) => {
      w.c.get(issueTokens.updateIssue).execute(a, { status: "done" });
      addLink(w, a, pr);
      expect(detail(w, a)).toMatchObject({ status: "done", links: [{ ref: "acme/repo#12" }] });
    });
  });

  it("are removed by ref from one issue only", async () => {
    await twoIssues((w, a, b) => {
      addLink(w, a, pr);
      addLink(w, b, pr);
      expect(removeLink(w, a, "acme/repo#12")).toMatchObject({
        issueId: a,
        ref: "acme/repo#12",
        url: pr,
      });
      expect([refs(w, a), refs(w, b)]).toEqual([[], ["acme/repo#12"]]);
    });
  });

  it("are removed by a URL or a typed key in another case", async () => {
    await twoIssues((w, a) => {
      addLink(w, a, "https://example.com/x#top");
      removeLink(w, a, "https://example.com/x");
      addLink(w, a, ticket);
      removeLink(w, a, "abc-123");
      expect(refs(w, a)).toEqual([]);
    });
  });

  it("refuse removing a link the issue lacks", async () => {
    await twoIssues((w, a, b) => {
      addLink(w, b, ticket);
      expect(fails(() => removeLink(w, a, "ABC-123"))).toMatchObject({
        code: "not_found",
        message: "Issue 1 has no link to ABC-123.",
      });
    });
  });

  it("refuse what is not a link, naming it quoted", async () => {
    await twoIssues((w, a) => {
      expect(fails(() => addLink(w, a, "see the thing"))).toMatchObject({
        code: "invalid",
        field: "url",
        message: 'Link "see the thing" is not a URL or an absolute path.',
      });
      expect(fails(() => addLink(w, a, "/notes/a\nb.md")).message).toBe(
        'Link "/notes/a\\nb.md" is not a URL or an absolute path.',
      );
    });
  });

  it("refuse a missing issue, and a deleted one either way", async () => {
    await twoIssues((w, a) => {
      expect(fails(() => addLink(w, 999 as IssueId, "https://example.com"))).toMatchObject({
        code: "not_found",
      });
      expect(fails(() => removeLink(w, 999 as IssueId, "ABC-123"))).toMatchObject({
        code: "not_found",
      });
      addLink(w, a, "https://example.com");
      w.c.get(issueTokens.deleteIssue).execute(a);
      for (const write of [
        () => addLink(w, a, "https://example.org"),
        () => removeLink(w, a, "https://example.com"),
      ]) {
        expect(fails(write)).toMatchObject({ code: "conflict", message: "Issue 1 is deleted." });
      }
    });
  });

  it("move the issue's updated time and record ref and url", async () => {
    await twoIssues((w, a) => {
      w.clock.advance(60);
      addLink(w, a, pr);
      expect(detail(w, a).updated_at).toBe("2026-10-14T09:01:00Z");
      w.clock.advance(60);
      removeLink(w, a, pr);
      expect(detail(w, a).updated_at).toBe("2026-10-14T09:02:00Z");
      expect(
        w.sql.all(
          "SELECT s.op, c.kind, c.issue_id, c.fields FROM changes c JOIN changesets s ON s.id = c.changeset_id WHERE c.kind LIKE 'link%' ORDER BY c.id",
        ),
      ).toEqual([
        {
          op: "add_link",
          kind: "link_added",
          issue_id: a,
          fields: JSON.stringify({ ref: [null, "acme/repo#12"], url: [null, pr] }),
        },
        {
          op: "remove_link",
          kind: "link_removed",
          issue_id: a,
          fields: JSON.stringify({ ref: ["acme/repo#12", null], url: [pr, null] }),
        },
      ]);
    });
  });
});

// The Go app's TestAddIssueWithLinks cases.
describe("links with a new issue", () => {
  it("are stored with it, in one changeset", async () => {
    await inContainer((w) => {
      const id = add(w, "Review acme/repo#12", [pr, ticket]);
      expect(refs(w, id)).toEqual(["acme/repo#12", "ABC-123"]);
      expect(changesetCount(w.sql)).toBe(1);
      expect(w.sql.all("SELECT kind FROM changes ORDER BY id").map((r) => r.kind)).toEqual([
        "issue_created",
        "link_added",
        "link_added",
      ]);
    });
  });

  it.each([
    [
      "a bad link",
      [pr, "see the thing"],
      "invalid",
      'Link "see the thing" is not a URL or an absolute path.',
    ],
    [
      "two links with the same ref",
      [pr, "https://github.com/Acme/Repo/pull/012/files"],
      "conflict",
      "Two links name acme/repo#12.",
    ],
  ])("refuse %s, storing nothing", async (_name, links, code, message) => {
    await inContainer((w) => {
      expect(fails(() => add(w, "Review acme/repo#12", links))).toMatchObject({ code, message });
      for (const table of ["issues", "links", "changesets"]) {
        expect(w.sql.one<{ n: number }>(`SELECT count(*) AS n FROM ${table}`)?.n, table).toBe(0);
      }
    });
  });
});

describe("home paths", () => {
  it("are read under HOME, made absolute and clean", async () => {
    await inContainer(
      (w) => {
        const id = add(w, "a");
        addLink(w, id, "~/notes/../plans/q4.md");
        expect(detail(w, id).links[0]).toMatchObject({
          kind: "file",
          ref: "/Users/sam/plans/q4.md",
        });
        removeLink(w, id, "~/plans/q4.md");
        expect(refs(w, id)).toEqual([]);
      },
      "UTC",
      "/Users/sam",
    );
  });

  it("are refused with no HOME, and absolute paths still taken", async () => {
    await inContainer((w) => {
      const id = add(w, "a");
      expect(fails(() => addLink(w, id, "~/notes/q4.md"))).toMatchObject({
        code: "invalid",
        field: "url",
        message: expect.stringMatching(/absolute path/) as unknown,
      });
      addLink(w, id, "/Users/sam/notes/q4.md");
      expect(refs(w, id)).toEqual(["/Users/sam/notes/q4.md"]);
    });
  });
});

describe("the issue list's link field", () => {
  it("matches a link by its ref, however the value is written", async () => {
    await inContainer((w) => {
      const linked = add(w, "linked", [pr]);
      add(w, "other", ["https://github.com/acme/repo/pull/13"]);
      const list = (value: string) =>
        w.c
          .get(issueTokens.listIssues)
          .execute({ filters: [{ field: "link", operator: "is", value }] })
          .items.map((i) => i.id);
      expect(list("Acme/Repo#012")).toEqual([linked]);
      expect(list(`${pr}/files`)).toEqual([linked]);
      expect(list("acme/repo#14")).toEqual([]);
    });
  });
});

// The Go app's TestRejectedLinkIsNotLogged: what a caller typed stays out of
// the log, since an expected refusal is not logged.
describe("a rejected link", () => {
  it("is not logged", async () => {
    await withWorkspace((ws, log) => {
      expect(ws.addIssue({ title: "y", links: ["link-zebra"] })).toMatchObject({
        ok: false,
        error: { code: "invalid" },
      });
      expect(JSON.stringify(log.entries)).not.toContain("zebra");
    });
  });
});
