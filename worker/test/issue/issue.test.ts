import { describe, expect, it } from "vitest";
import { Issue } from "../../src/issue/domain/issue";
import type { IssueData, NewIssue } from "../../src/issue/types";
import { ConflictError } from "../../src/shared/domain/conflict-error";
import { InvalidError } from "../../src/shared/domain/invalid-error";
import type { IssueId, Timestamp } from "../../src/shared/types";

const t0 = "2026-10-14T09:00:00Z" as Timestamp;
const t1 = "2026-10-14T10:00:00Z" as Timestamp;
const t2 = "2026-10-14T11:00:00Z" as Timestamp;

function issue(input: NewIssue, overrides: Partial<IssueData> = {}): Issue {
  return Issue.fromState({ ...Issue.draft(input, t0), ...overrides, id: 1 as IssueId });
}

function invalid(fn: () => unknown): InvalidError {
  try {
    fn();
  } catch (err) {
    if (err instanceof InvalidError) return err;
    throw err;
  }
  return expect.fail("expected an InvalidError");
}

describe("a new issue", () => {
  it("is open with no priority unless given", () => {
    const d = Issue.draft({ title: "  Write the plan " }, t0);
    expect(d).toMatchObject({
      title: "Write the plan",
      status: "open",
      priority: "none",
      createdAt: t0,
      updatedAt: t0,
    });
  });

  it("needs someone to wait on when waiting", () => {
    expect(invalid(() => Issue.draft({ title: "x", status: "waiting" }, t0)).field).toBe(
      "waiting_on",
    );
  });

  it("can only name who it waits on when waiting", () => {
    expect(invalid(() => Issue.draft({ title: "x", waitingOn: "Sam" }, t0)).message).toMatch(
      /Only a waiting issue/,
    );
  });

  it("records when it was closed when added as done", () => {
    expect(Issue.draft({ title: "x", status: "done" }, t0).closedAt).toBe(t0);
  });

  it.each([
    ["status", { status: "later" }],
    ["priority", { priority: "p1" }],
    ["due_on", { dueOn: "tomorrow" }],
  ])("rejects a bad %s", (field, input) => {
    expect(invalid(() => Issue.draft({ title: "x", ...input }, t0)).field).toBe(field);
  });
});

describe("updating an issue", () => {
  it("changes only the fields named and reports them", () => {
    const change = issue({ title: "x", notes: "keep" }).update({ priority: "high" }, t1);
    expect(change?.fields).toEqual({ priority: [null, "high"] });
    expect(change?.issue).toMatchObject({ notes: "keep", priority: "high", updatedAt: t1 });
  });

  it("sets and clears the optional fields", () => {
    const set = issue({ title: "x" }).update(
      {
        title: " y ",
        notes: "a\r\nb",
        owedTo: " Ana ",
        dueOn: "2026-10-20",
        snoozedUntil: "2026-10-16",
      },
      t1,
    );
    expect(set?.issue).toMatchObject({
      title: "y",
      notes: "a\nb",
      owedTo: "Ana",
      dueOn: "2026-10-20",
      snoozedUntil: "2026-10-16",
    });
    const cleared = set?.issue.update({ owedTo: null, dueOn: null, snoozedUntil: "" }, t2);
    expect(cleared?.issue).toMatchObject({ owedTo: null, dueOn: null, snoozedUntil: null });
    expect(cleared?.fields).toEqual({
      owed_to: ["Ana", null],
      due_on: ["2026-10-20", null],
      snoozed_until: ["2026-10-16", null],
    });
  });

  it("returns null when nothing changes", () => {
    expect(
      issue({ title: "x", priority: "high" }).update({ priority: "high", title: " x " }, t1),
    ).toBeNull();
  });

  it("clears who it waits on when leaving waiting", () => {
    const waiting = issue({ title: "x", status: "waiting", waitingOn: "Sam" });
    const change = waiting.update({ status: "open" }, t1);
    expect(change?.issue.waitingOn).toBeNull();
    expect(change?.fields).toMatchObject({
      status: ["waiting", "open"],
      waiting_on: ["Sam", null],
    });
  });

  it("closes, keeps the first closed time between done and dropped, and clears it on reopening", () => {
    const done = issue({ title: "x" }).update({ status: "done", snoozedUntil: null }, t1)?.issue;
    expect(done?.closedAt).toBe(t1);
    const dropped = done?.update({ status: "dropped" }, t2)?.issue;
    expect(dropped?.closedAt).toBe(t1);
    expect(dropped?.update({ status: "open" }, t2)?.issue.closedAt).toBeNull();
  });

  it("clears a snooze on closing and refuses to snooze a closed issue", () => {
    const snoozed = issue({ title: "x", snoozedUntil: "2026-11-01" });
    expect(snoozed.update({ status: "done" }, t1)?.issue.snoozedUntil).toBeNull();
    const done = issue({ title: "x", status: "done" });
    expect(invalid(() => done.update({ snoozedUntil: "2026-11-01" }, t1)).field).toBe(
      "snoozed_until",
    );
  });

  it("keeps who it is owed to when closed", () => {
    expect(issue({ title: "x", owedTo: "Ana" }).update({ status: "done" }, t1)?.issue.owedTo).toBe(
      "Ana",
    );
  });

  it("refuses a deleted issue", () => {
    expect(() => issue({ title: "x" }, { deletedAt: t1 }).update({ title: "y" }, t2)).toThrow(
      ConflictError,
    );
  });

  it("does not check a stored value carried over unchanged", () => {
    // A title stored before a rule existed can still be edited around.
    const old = issue({ title: "x" }, { title: "tab\there" });
    expect(old.update({ priority: "low" }, t1)?.issue.title).toBe("tab\there");
  });
});
