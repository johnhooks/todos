import { InvalidError } from "../../shared/domain/invalid-error";
import type { Filter, PathToken, Sort, View } from "../types";
import { keyPath, pointerPath } from "./key-path";

const viewKeys = ["search", "filters", "sort", "page", "perPage"];
const filterKeys = ["field", "operator", "value"];
const sortKeys = ["field", "direction"];

// viewKeysAt says which keys an object at path may hold, or null where any
// key goes, such as inside a filter's value.
export function viewKeysAt(path: readonly PathToken[]): readonly string[] | null {
  if (path.length === 0) return viewKeys;
  if (path.length === 1 && path[0] === "sort") return sortKeys;
  if (path.length === 2 && path[0] === "filters" && typeof path[1] === "number") return filterKeys;
  return null;
}

export function unknownKey(path: readonly PathToken[]): InvalidError {
  return new InvalidError(
    keyPath(path),
    `${JSON.stringify(pointerPath(path))} is not a view key; keys are matched with their case.`,
  );
}

// parseView checks the shape of a view already parsed from JSON: exactly the
// view's keys, matched with their case, and each part's JSON type. Nothing in
// a view is ignored. Absent and null parts are left out.
export function parseView(value: unknown): View {
  if (value === undefined || value === null) {
    return {};
  }
  const top = object(value, [], "view");
  const out: { -readonly [K in keyof View]: View[K] } = {};
  for (const [key, v] of Object.entries(top)) {
    if (!viewKeys.includes(key)) throw unknownKey([key]);
    if (v === null) continue;
    switch (key) {
      case "search":
        out.search = text(v, [key]);
        break;
      case "filters":
        out.filters = list(v, [key]).map((f, i) => filter(f, i));
        break;
      case "sort":
        out.sort = sort(v);
        break;
      case "page":
      case "perPage":
        out[key] = whole(v, [key]);
        break;
      default:
        throw unknownKey([key]);
    }
  }
  return out;
}

function filter(value: unknown, i: number): Filter {
  const path = ["filters", i];
  const f = object(value, path);
  let field = "";
  let operator = "";
  for (const [key, v] of Object.entries(f)) {
    if (!filterKeys.includes(key)) throw unknownKey([...path, key]);
    if (key === "field" && v !== null) field = text(v, [...path, key]);
    if (key === "operator" && v !== null) operator = text(v, [...path, key]);
  }
  return { field, operator, value: f.value ?? null };
}

function sort(value: unknown): Sort {
  const s = object(value, ["sort"]);
  let field = "";
  let direction: string | undefined;
  for (const [key, v] of Object.entries(s)) {
    if (!sortKeys.includes(key)) throw unknownKey(["sort", key]);
    if (key === "field" && v !== null) field = text(v, ["sort", key]);
    if (key === "direction" && v !== null) direction = text(v, ["sort", key]);
  }
  return direction === undefined ? { field } : { field, direction };
}

function wrongType(path: readonly PathToken[], kind: string): InvalidError {
  const key = keyPath(path);
  return new InvalidError(key, `${JSON.stringify(key)} in the view must be ${kind}.`);
}

function object(value: unknown, path: readonly PathToken[], top?: "view"): Record<string, unknown> {
  if (typeof value !== "object" || value === null || Array.isArray(value)) {
    if (top) throw new InvalidError("view", "The view must be a JSON object.");
    throw wrongType(path, "an object");
  }
  return value as Record<string, unknown>;
}

function text(value: unknown, path: readonly PathToken[]): string {
  if (typeof value !== "string") throw wrongType(path, "a string");
  return value;
}

function list(value: unknown, path: readonly PathToken[]): unknown[] {
  if (!Array.isArray(value)) throw wrongType(path, "a list");
  return value;
}

// A whole number of any size: one past 2^53 is not exact, but only says the
// page lies past every match.
function whole(value: unknown, path: readonly PathToken[]): number {
  if (typeof value !== "number" || !Number.isInteger(value))
    throw wrongType(path, "a whole number");
  return value;
}
