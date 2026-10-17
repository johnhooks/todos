import { describe, expect, it } from "vitest";
import { parseView } from "../../src/query/domain/parse-view";
import { readViewJson } from "../../src/query/infrastructure/read-view-json";
import type { View } from "../../src/query/types";
import { fails } from "../support/errors";
import { maxInt64 } from "../support/test-list";

const parse = (text: string): View => parseView(readViewJson(text));

describe("a view read from JSON text", () => {
  it("reads an empty view", () => {
    expect(parse("{}")).toEqual({});
  });

  it("reads every part, and the result reads back the same", () => {
    const text =
      '{"search":"rebase","filters":[{"field":"project_id","operator":"isAny","value":[1,2]},{"field":"status","operator":"is","value":"open"}],"sort":{"field":"due_on","direction":"desc"},"page":2,"perPage":20}';
    const v = parse(text);
    expect(v).toEqual({
      search: "rebase",
      filters: [
        { field: "project_id", operator: "isAny", value: [1, 2] },
        { field: "status", operator: "is", value: "open" },
      ],
      sort: { field: "due_on", direction: "desc" },
      page: 2,
      perPage: 20,
    });
    expect(parse(JSON.stringify(v))).toEqual(v);
  });

  it.each([
    ["key in another case", '{"PERPAGE":1}', "PERPAGE", '"PERPAGE" is not a view key'],
    ["repeated key", '{"perPage":2,"perPage":3}', "perPage", 'gives "perPage" more than once'],
    [
      "unknown key in a filter",
      '{"filters":[{"field":"status","Field":"x"}]}',
      "filters[0].Field",
      "not a view key",
    ],
    [
      "repeated key in a filter",
      '{"filters":[{},{"value":1,"value":2}]}',
      "filters[1].value",
      "more than once",
    ],
    [
      "unknown key in the sort",
      '{"sort":{"field":"id","dir":"asc"}}',
      "sort.dir",
      "not a view key",
    ],
    ["wrong type", '{"page":"2"}', "page", '"page" in the view must be a whole number.'],
    ["fraction for a whole number", '{"perPage":1.5}', "perPage", "must be a whole number"],
    ["a string where a list goes", '{"filters":"x"}', "filters", "must be a list"],
    ["a filter that is not an object", '{"filters":[1]}', "filters[0]", "must be an object"],
    [
      "a number for a filter's field",
      '{"filters":[{"field":3}]}',
      "filters[0].field",
      "must be a string",
    ],
    ["empty input", " ", "view", "The view is empty."],
    ["not an object", "[]", "view", "must be a JSON object"],
    ["an empty key", '{"":1}', "view", '"" is not a view key'],
    ["a repeated empty key", '{"":1,"":2}', "view", '"" is not a view key'],
    ["an unknown key before a repeat", '{"BAD":1,"page":1,"page":2}', "BAD", "not a view key"],
    ["two values", "{} {}", "view", "not valid JSON at byte 4"],
    ["bad JSON", '{"page":', "view", "not valid JSON"],
  ])("refuses %s, naming the key", (_name, text, field, message) => {
    const err = fails(() => parse(text));
    expect(err).toMatchObject({ code: "invalid", field });
    expect(err.message).toContain(message);
  });

  it("takes any key inside a filter's value", () => {
    expect(
      parse('{"filters":[{"field":"x","operator":"is","value":{"Any":1}}]}').filters?.[0]?.value,
    ).toEqual({ Any: 1 });
  });

  it("reads a sort with no direction, or a null one, as ascending", () => {
    expect(parse('{"sort":{"field":"id","direction":null}}')).toEqual({ sort: { field: "id" } });
    expect(parse('{"sort":{"field":"id"}}')).toEqual({ sort: { field: "id" } });
  });

  it("leaves out null parts and keeps a whole number past 2^53", () => {
    expect(parse('{"search":null,"sort":null,"page":9223372036854775807}')).toEqual({
      page: maxInt64,
    });
  });
});

describe("a view given as an object", () => {
  it("is no view when absent", () => {
    expect(parseView(undefined)).toEqual({});
  });

  it.each([1, null])("refuses a key in another case with value %s", (value) => {
    expect(fails(() => parseView({ PERPAGE: value }))).toMatchObject({
      code: "invalid",
      field: "PERPAGE",
    });
  });

  it("refuses an unknown key in a filter or the sort", () => {
    expect(fails(() => parseView({ filters: [{ Field: "x" }] }))).toMatchObject({
      field: "filters[0].Field",
    });
    expect(fails(() => parseView({ sort: { dir: "asc" } }))).toMatchObject({ field: "sort.dir" });
  });

  it("refuses something that is not an object", () => {
    expect(fails(() => parseView("view"))).toMatchObject({ field: "view" });
  });

  it("gives a filter missing parts empty ones, to be refused by the list", () => {
    expect(parseView({ filters: [{}] })).toEqual({
      filters: [{ field: "", operator: "", value: null }],
    });
  });
});
