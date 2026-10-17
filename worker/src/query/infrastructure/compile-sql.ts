import type { AppliedFilter, AppliedView, Decoded, Direction, Moment, Operator } from "../types";
import type { CompiledSql, ListSql, SqlField, SqlSort } from "./list-sql";
import { SqlArgs } from "./sql-args";

// compileSql turns an applied view into SQL for one list. Field and sort names
// were checked against the list's spec, so only its own SQL is ever used.
export function compileSql(applied: AppliedView, sql: ListSql): CompiledSql {
  const args = new SqlArgs();
  const clauses: string[] = [];
  if (applied.search !== null) {
    if (sql.search === undefined) throw new Error("this list has no search SQL");
    clauses.push(sql.search(applied.search, args));
  }
  for (const f of applied.filters) {
    const field = sql.fields[f.field];
    if (field === undefined) throw new Error(`no SQL for the field ${f.field}`);
    clauses.push(filterSql(f, field, args));
  }

  const key = sql.sorts[applied.sort.field];
  if (key === undefined) throw new Error(`no SQL for the sort ${applied.sort.field}`);

  return {
    where: allOf(clauses),
    args,
    orderBy: orderBy(key, applied.sort.direction, sql.id),
    limit: applied.limit,
    offset: applied.offset,
    skip: applied.beyond,
  };
}

// orderBy writes one sort: empty values last in either direction, then the
// value, its fixed tiebreaks, and the id in the same direction.
export function orderBy(key: SqlSort, direction: Direction, id: string): string {
  const dir = direction === "desc" ? " DESC" : " ASC";
  return [
    ...(key.empty === undefined ? [] : [key.empty]),
    key.expr + dir,
    ...(key.then ?? []),
    id + dir,
  ].join(", ");
}

// allOf joins conditions as a balanced tree of ANDs. Durable Object SQLite
// refuses expressions more than 100 deep, and a flat chain of 100 filters and
// their defaults would be; balanced, it is about seven.
export function allOf(clauses: readonly string[]): string {
  if (clauses.length === 0) return "";
  if (clauses.length === 1) return clauses[0] ?? "";
  const mid = clauses.length >> 1;
  return `(${allOf(clauses.slice(0, mid))} AND ${allOf(clauses.slice(mid))})`;
}

function filterSql(f: AppliedFilter, field: SqlField, args: SqlArgs): string {
  const values = f.values.map((v) => (typeof v === "string" && field.encode ? field.encode(v) : v));
  if (field.where !== undefined) {
    return field.where(f.operator, values, args);
  }
  if (field.column === undefined)
    throw new Error(`the field ${f.field} has neither a column nor a clause`);
  return column(field.column, f.operator, values, args);
}

// column compares a column. isNot and isNone match an empty field, as it
// equals none of the values.
function column(col: string, op: Operator, values: readonly Decoded[], args: SqlArgs): string {
  const first = values[0];
  if (first === undefined) {
    return op === "is" ? `${col} IS NULL` : `${col} IS NOT NULL`;
  }
  if (typeof first === "object") {
    return moment(col, op, first, args);
  }
  const scalars = values as readonly (string | number | boolean)[];
  switch (op) {
    case "is":
    case "on":
      return `${col} = ${args.value(first)}`;
    case "isNot":
      return `(${col} IS NULL OR ${col} != ${args.value(first)})`;
    case "isAny":
      return `${col} IN ${args.list(scalars)}`;
    case "isNone":
      return `(${col} IS NULL OR ${col} NOT IN ${args.list(scalars)})`;
    case "before":
      return `${col} < ${args.value(first)}`;
    case "after":
      return `${col} > ${args.value(first)}`;
    case "beforeInc":
      return `${col} <= ${args.value(first)}`;
    case "afterInc":
      return `${col} >= ${args.value(first)}`;
    case "isAll":
      throw new Error(`the operator isAll has no column form`);
  }
}

// moment compares a stored time with a day or an instant. A day runs from its
// start to just before its end. An instant within a second compares with the
// whole second that keeps the comparison exact: 09:00:00 is before 09:00:00.5,
// so `before` reads up to the next second and `beforeInc` up to this one.
function moment(col: string, op: Operator, m: Moment, args: SqlArgs): string {
  switch (op) {
    case "before":
      return m.day ? `${col} < ${args.value(m.start)}` : `${col} < ${args.value(m.end)}`;
    case "afterInc":
      return m.day ? `${col} >= ${args.value(m.start)}` : `${col} >= ${args.value(m.end)}`;
    case "after":
      return m.day ? `${col} >= ${args.value(m.end)}` : `${col} > ${args.value(m.start)}`;
    case "beforeInc":
      return m.day ? `${col} < ${args.value(m.end)}` : `${col} <= ${args.value(m.start)}`;
    case "on":
      return `(${col} >= ${args.value(m.start)} AND ${col} < ${args.value(m.end)})`;
    default:
      throw new Error(`the operator ${op} has no time form`);
  }
}
