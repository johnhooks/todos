import type { Decoded } from "../types";
import type { SqlField } from "./list-sql";
import type { SqlArgs } from "./sql-args";

// deletedField filters on the deleted mark of the table aliased t.
export function deletedField(t: string): SqlField {
  return {
    where: (_op, values) =>
      values[0] === true ? `${t}.deleted_at IS NOT NULL` : `${t}.deleted_at IS NULL`,
  };
}

// searchIn matches text in any of the columns, ignoring ASCII case. instr has
// no length limit, where Durable Object SQLite refuses a LIKE pattern over 50
// bytes, and needs no escaping.
export function searchIn(columns: readonly string[]): (text: string, args: SqlArgs) => string {
  return (text, args) => {
    const v = args.value(text);
    return `(${columns.map((c) => `instr(lower(${c}), lower(${v})) > 0`).join(" OR ")})`;
  };
}

// asciiLower folds case as COLLATE NOCASE does: ASCII letters only.
export function asciiLower(s: string): string {
  return s.replace(/[A-Z]/g, (c) => c.toLowerCase());
}

export function texts(values: readonly Decoded[]): string[] {
  return values.filter((v): v is string => typeof v === "string");
}
