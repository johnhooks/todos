import { describe, expect, it } from "vitest";
import { InvalidError } from "../../src/shared/domain/invalid-error";
import { multiLine, optionalLine, singleLine } from "../../src/shared/domain/text";
import { calendarDate } from "../../src/shared/domain/time";

function rejects(fn: () => unknown, field: string, message: RegExp): void {
  try {
    fn();
  } catch (err) {
    expect(err).toBeInstanceOf(InvalidError);
    expect((err as InvalidError).field).toBe(field);
    expect((err as InvalidError).message).toMatch(message);
    return;
  }
  expect.fail("expected an InvalidError");
}

describe("single-line text", () => {
  it("is trimmed", () => {
    expect(singleLine("title", "Title", "  Write the plan \t", true)).toBe("Write the plan");
  });

  it.each([
    ["a line break", "one\ntwo", /one line/],
    ["a carriage return", "one\rtwo", /one line/],
    ["a line separator", `one${String.fromCodePoint(0x2028)}two`, /one line/],
    ["a tab", "one\ttwo", /control/],
    ["DEL", `one${String.fromCodePoint(0x7f)}two`, /control/],
    ["a C1 control", `one${String.fromCodePoint(0x85)}two`, /control/],
    ["a right-to-left override", `one${String.fromCodePoint(0x202e)}two`, /control/],
    ["a lone surrogate", `one${String.fromCharCode(0xd800)}two`, /UTF-8/],
  ])("rejects %s", (_name, value, message) => {
    rejects(() => singleLine("title", "Title", value, true), "title", message);
  });

  it("counts only invisible characters as empty", () => {
    rejects(
      () => singleLine("title", "Title", ` ${String.fromCodePoint(0x200b, 0xfeff)} `, true),
      "title",
      /required/,
    );
  });

  it("allows emoji", () => {
    expect(singleLine("title", "Title", "Ship it 🚀", true)).toBe("Ship it 🚀");
  });

  it("stores an empty optional value as none", () => {
    expect(optionalLine("owed_to", "Owed to", "   ")).toBeNull();
  });
});

describe("multi-line text", () => {
  it("keeps line breaks and tabs and stores \\r\\n as \\n", () => {
    expect(multiLine("notes", "Notes", "- [ ] one\r\n\t- [ ] two", false)).toBe(
      "- [ ] one\n\t- [ ] two",
    );
  });

  it("rejects other control characters", () => {
    rejects(
      () => multiLine("notes", "Notes", `a${String.fromCodePoint(0x1b)}[31mb`, false),
      "notes",
      /control/,
    );
  });
});

describe("calendar dates", () => {
  it("accepts a real date, in any year from 0000", () => {
    expect(calendarDate("due_on", "Due date", "2028-02-29")).toBe("2028-02-29");
    expect(calendarDate("due_on", "Due date", "0050-03-01")).toBe("0050-03-01");
    expect(calendarDate("due_on", "Due date", "0000-02-29")).toBe("0000-02-29");
  });

  it.each(["2026-02-30", "2026-13-01", "2026-1-01", "2026-10-14T09:00:00Z", "0050-02-29"])(
    "rejects %s",
    (value) => {
      rejects(() => calendarDate("due_on", "Due date", value), "due_on", /real date/);
    },
  );
});
