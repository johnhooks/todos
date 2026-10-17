import { describe, expect, it } from "vitest";
import { JsonError } from "../../src/query/infrastructure/json-error";
import { readJson } from "../../src/query/infrastructure/strict-json";
import type { PathToken } from "../../src/query/types";

function refused(text: string): JsonError {
  try {
    readJson(text);
  } catch (err) {
    if (err instanceof JsonError) return err;
    throw err;
  }
  return expect.fail(`expected ${text} to be refused`);
}

describe("readJson", () => {
  it.each([
    "{}",
    "[]",
    '{"search":"rebase","filters":[{"field":"project_id","operator":"isAny","value":[1,2]}],"page":2}',
    ' \n\t{ "a" : [ 1 , -0.5 , 1e3 , 2E-2 , 0 ] , "b" : { } } \r\n',
    '"\\u00e9 \\ud83d\\ude00 \\/ \\" \\\\ \\b\\f\\n\\r\\t"',
    '"é 🚀 literal"',
    '"\\ud800"',
    "true",
    "false",
    "null",
    "-12.5e+2",
    '{"__proto__":{"x":1}}',
    '[[[[{"deep":[null]}]]]]',
  ])("reads %s as JSON.parse does", (text) => {
    expect(readJson(text)).toEqual(JSON.parse(text));
  });

  it("keeps __proto__ as an own key", () => {
    const v = readJson('{"__proto__":1}') as Record<string, unknown>;
    expect(Object.keys(v)).toEqual(["__proto__"]);
  });

  it.each([
    ['{"perPage":2,"perPage":3}', ["perPage"]],
    ['{"a":{"b":1,"b":2}}', ["a", "b"]],
    ['[{"x":1},{"x":1,"x":2}]', [1, "x"]],
    ['{"":1,"":2}', [""]],
  ] as [string, PathToken[]][])("refuses a repeated key in %s, naming its path", (text, path) => {
    expect(refused(text)).toMatchObject({ kind: "duplicate", path });
  });

  it.each([
    ["", 0],
    ["{", 1],
    ['{"page":', 8],
    ["{} {}", 3],
    ["[1,]", 3],
    ["{'a':1}", 1],
    ["01", 1],
    ["NaN", 0],
    ["[1 2]", 3],
    ['"tab\there"', 4],
    ['"unterminated', 13],
    ['"bad \\x escape"', 5],
    ['"\\u12G4"', 1],
    ['{"é":}', 6],
    ['{"a":1 "b":2}', 7],
    ["tru", 0],
    ['{"a" 1}', 5],
    ['"ends in \\', 9],
  ])("refuses %j at byte offset %i", (text, offset) => {
    expect(refused(text)).toMatchObject({ kind: "syntax", offset });
  });

  it("refuses a document nested past its depth", () => {
    expect(refused("[".repeat(1002) + "]".repeat(1002)).message).toMatch(/nested too deeply/);
  });

  it("shows each key in document order with the path of its object", () => {
    const seen: string[] = [];
    readJson('{"a":1,"b":{"c":[{"d":2}]}}', (path, key) =>
      seen.push(`${JSON.stringify(path)} ${key}`),
    );
    expect(seen).toEqual(["[] a", "[] b", '["b"] c', '["b","c",0] d']);
  });
});
