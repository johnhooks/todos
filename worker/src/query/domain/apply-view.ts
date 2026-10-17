import { InvalidError } from "../../shared/domain/invalid-error";
import type { Zone } from "../../shared/domain/zone";
import type {
  AppliedFilter,
  AppliedView,
  AppliedViewJson,
  Decoded,
  Direction,
  Filter,
  ListSpec,
  Operator,
  View,
} from "../types";
import { decode } from "./decode";
import { enumValues } from "./enum-values";
import { maxFilters, maxFilterValues, maxSearch, maxValues } from "./limits";

const listOperators = new Set<string>(["isAny", "isNone", "isAll"]);

// applyView checks view against a list and fills in what it leaves out: its
// defaults, its sort and its page. A view it refuses is invalid, naming the
// key at fault.
export function applyView(view: View, spec: ListSpec, zone: Zone): AppliedView {
  checkLimits(view, spec);

  const search = view.search?.trim() ?? "";
  if (search !== "" && !spec.searchable) {
    throw new InvalidError("search", "This list cannot be searched.");
  }

  const given = view.filters ?? [];
  const present = new Set(given.map((f) => f.field));
  const applied = [...given, ...spec.defaults(view).filter((f) => !present.has(f.field))];
  const filters = applied.map((f, i) => applyFilter(i, f, spec, zone));

  const sort = sortOf(view, spec);

  const perPage = view.perPage ?? 0;
  const asked = view.page ?? 0;
  if (perPage < 0) {
    throw new InvalidError("perPage", "perPage must be 0, for every match, or more.");
  }
  if (asked < 0) {
    throw new InvalidError("page", "page must be 1 or more.");
  }
  const page = Math.max(asked, 1);
  // With no limit every match is on page 1. An offset too large to hold
  // exactly is past every match there could be.
  const offset = (page - 1) * perPage;
  const beyond = perPage === 0 ? page > 1 : offset > Number.MAX_SAFE_INTEGER;

  const json: AppliedViewJson = {
    ...(view.search ? { search: view.search } : {}),
    ...(applied.length > 0 ? { filters: applied } : {}),
    sort,
    page,
    ...(perPage > 0 ? { perPage } : {}),
  };
  return {
    search: search === "" ? null : search,
    filters,
    sort,
    limit: Math.min(perPage, Number.MAX_SAFE_INTEGER),
    offset: beyond ? 0 : offset,
    beyond,
    view: json,
  };
}

function sortOf(view: View, spec: ListSpec): { field: string; direction: Direction } {
  if (view.sort === undefined) {
    return spec.defaultSort;
  }
  const { field } = view.sort;
  const direction =
    view.sort.direction === undefined || view.sort.direction === "" ? "asc" : view.sort.direction;
  if (!spec.sorts.includes(field)) {
    throw new InvalidError("sort", `This list cannot be sorted by ${JSON.stringify(field)}.`);
  }
  if (direction !== "asc" && direction !== "desc") {
    throw new InvalidError("sort", "The sort direction must be asc or desc.");
  }
  return { field, direction };
}

// checkLimits judges only what the caller added. A list returns its view with
// the defaults written out, to be passed back, so one copy of each filter the
// list would add for this view is not counted; a second copy is.
function checkLimits(view: View, spec: ListSpec): void {
  const search = view.search ?? "";
  // In code points, not UTF-16 units, as the Go app counts runes.
  const length = Array.from(search).length;
  if (length > maxSearch) {
    throw new InvalidError(
      "search",
      `The search must be at most ${maxSearch} characters; it is ${length}.`,
    );
  }
  if (search.includes("\0")) {
    throw new InvalidError("search", "The search must not hold a NUL character.");
  }
  const defaults = [...spec.defaults(view)];
  let filters = 0;
  let total = 0;
  (view.filters ?? []).forEach((f, i) => {
    const n = Array.isArray(f.value) ? f.value.length : 1;
    if (n > maxFilterValues) {
      throw new InvalidError(
        `filters[${i}]`,
        `Filter ${i + 1}: ${f.field} holds ${n} values; the most is ${maxFilterValues}.`,
      );
    }
    const j = defaults.findIndex((d) => sameFilter(f, d));
    if (j >= 0) {
      defaults.splice(j, 1);
      return;
    }
    filters++;
    total += n;
  });
  if (filters > maxFilters) {
    throw new InvalidError(
      "filters",
      `A view holds at most ${maxFilters} filters; this one has ${filters}.`,
    );
  }
  if (total > maxValues) {
    throw new InvalidError(
      "filters",
      `A view holds at most ${maxValues} filter values in all; this one has ${total}.`,
    );
  }
}

// sameFilter compares values as JSON, as a view passed back holds them.
function sameFilter(a: Filter, b: Filter): boolean {
  return (
    a.field === b.field &&
    a.operator === b.operator &&
    JSON.stringify(a.value) === JSON.stringify(b.value)
  );
}

// applyFilter checks filter i, naming it by its place in the view.
function applyFilter(i: number, f: Filter, spec: ListSpec, zone: Zone): AppliedFilter {
  const fail = (detail: string) => new InvalidError(`filters[${i}]`, `Filter ${i + 1}: ${detail}`);
  // hasOwn, so a field named like an Object method is unknown rather than found.
  const field = Object.hasOwn(spec.fields, f.field) ? spec.fields[f.field] : undefined;
  if (field === undefined) {
    throw fail(`${JSON.stringify(f.field)} is not a field this list can be filtered by.`);
  }
  if (!field.ops.includes(f.operator as Operator)) {
    throw fail(`${f.field} does not take the operator ${JSON.stringify(f.operator)}.`);
  }
  const operator = f.operator as Operator;

  let values: Decoded[];
  if (listOperators.has(operator)) {
    if (!Array.isArray(f.value) || f.value.length === 0) {
      throw fail(`${f.field} ${operator} needs a list of one or more values.`);
    }
    const members = enumValues(field);
    if (members !== undefined && f.value.length > members.length) {
      throw fail(`${f.field} ${operator} accepts at most ${members.length} values.`);
    }
    values = (f.value as unknown[]).map((x) => {
      const r = decode(field, x, zone);
      if (!r.ok) throw fail(`each ${f.field} value ${r.message}.`);
      return r.value;
    });
    if (members !== undefined && new Set(values).size !== values.length) {
      throw fail(`${f.field} ${operator} needs distinct values.`);
    }
  } else if (f.value === null || f.value === undefined) {
    if (field.nullable !== true || (operator !== "is" && operator !== "isNot")) {
      throw fail(`${f.field} ${operator} needs a value.`);
    }
    values = [];
  } else {
    if (
      (field.kind === "date" || field.kind === "datetime") &&
      (operator === "is" || operator === "isNot")
    ) {
      throw fail(`${f.field} ${operator} takes only null; compare dates with before, after or on.`);
    }
    const r = decode(field, f.value, zone);
    if (!r.ok) throw fail(`${f.field} ${r.message}.`);
    if (operator === "on" && typeof r.value === "object" && !r.value.day) {
      throw fail(`${f.field} on needs a date, not a time.`);
    }
    values = [r.value];
  }
  return { field: f.field, operator, values };
}
