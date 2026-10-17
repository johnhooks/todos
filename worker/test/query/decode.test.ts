import { describe, expect, it } from "vitest";
import { decode, orList } from "../../src/query/domain/decode";
import type { FieldSpec } from "../../src/query/types";
import { Zone } from "../../src/shared/domain/zone";
import { maxInt64 } from "../support/test-list";

// UTC-7 all year, so day boundaries do not move; the Go tests' MST.
const mst = new Zone("Etc/GMT+7");
const kind = (k: FieldSpec["kind"], values?: string[]): FieldSpec => ({
  kind: k,
  ops: [],
  ...(values ? { values } : {}),
});

describe("decode", () => {
  it.each([
    ["id from a whole number", kind("id"), 4, 4],
    ["bool", kind("bool"), true, true],
    ["enum member", kind("enum", ["open"]), "open", "open"],
    ["text trimmed", kind("text"), " qa ", "qa"],
    ["date", kind("date"), "2026-10-20", "2026-10-20"],
    [
      "day",
      kind("datetime"),
      "2026-10-15",
      { start: "2026-10-15T07:00:00Z", end: "2026-10-16T07:00:00Z", day: true },
    ],
    [
      "instant",
      kind("datetime"),
      "2026-10-15T09:00:00-07:00",
      { start: "2026-10-15T16:00:00Z", end: "2026-10-15T16:00:00Z", day: false },
    ],
    [
      "instant within a second, kept between its whole seconds",
      kind("datetime"),
      "2026-10-15T09:00:00.75Z",
      { start: "2026-10-15T09:00:00Z", end: "2026-10-15T09:00:01Z", day: false },
    ],
    [
      "instant with a zero fraction, a whole second",
      kind("datetime"),
      "2026-10-15T09:00:00.000Z",
      { start: "2026-10-15T09:00:00Z", end: "2026-10-15T09:00:00Z", day: false },
    ],
    [
      "the last day, ending after every stored time",
      kind("datetime"),
      "9999-12-31",
      { start: "9999-12-31T07:00:00Z", end: "9999-12-31T24:00:00Z", day: true },
    ],
    [
      "an instant past the year 9999, after every stored time",
      kind("datetime"),
      "9999-12-31T23:59:59-01:00",
      { start: "9999-12-31T24:00:00Z", end: "9999-12-31T24:00:00Z", day: false },
    ],
    ["a date in the year 50", kind("date"), "0050-03-01", "0050-03-01"],
  ])("reads %s", (_name, field, value, want) => {
    expect(decode(field, value, mst)).toEqual({ ok: true, value: want });
  });

  it.each([
    ["id from a digit string", kind("id"), "4"],
    ["id fraction", kind("id"), 4.5],
    ["id zero", kind("id"), 0],
    ["id negative", kind("id"), -3],
    ["id word", kind("id"), "four"],
    ["id past 2^63", kind("id"), maxInt64],
    ["text from a number", kind("text"), 5],
    ["text empty", kind("text"), "  "],
    ["enum from a number", kind("enum", ["5"]), 5],
    ["enum other", kind("enum", ["open"]), "critical"],
    ["enum in another case", kind("enum", ["open"]), "Open"],
    ["bool from a string", kind("bool"), "true"],
    ["date from a number", kind("date"), 20261020],
    ["date word", kind("date"), "friday"],
    ["date that does not exist", kind("date"), "2026-02-30"],
    ["time given for a date", kind("date"), "2026-10-20T09:00:00Z"],
    ["time without an offset", kind("datetime"), "2026-10-15T09:00:00"],
    ["a time as a number", kind("datetime"), 1760518800],
    ["time on a day that does not exist", kind("datetime"), "2026-02-30T09:00:00Z"],
    ["hour 24", kind("datetime"), "2026-10-15T24:00:00Z"],
    ["null", kind("text"), null],
    ["a list", kind("text"), ["a"]],
  ])("refuses %s", (_name, field, value) => {
    expect(decode(field, value, mst)).toMatchObject({ ok: false });
  });

  it("names the members an enum takes", () => {
    expect(decode(kind("enum", ["urgent", "none"]), "critical", mst)).toEqual({
      ok: false,
      message: "must be urgent or none",
    });
    expect(orList(["a", "b", "c"])).toBe("a, b or c");
    expect(orList([])).toBe("nothing");
  });
});
