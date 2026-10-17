import type { Decoded, Operator } from "../types";
import type { SqlArgs } from "./sql-args";

// SqlField is how one field of a list is compared: a column, or a clause
// built from the filter's decoded values.
export interface SqlField {
  readonly column?: string;
  // An enum member's stored value, when it differs.
  readonly encode?: (member: string) => string | number;
  readonly where?: (operator: Operator, values: readonly Decoded[], args: SqlArgs) => string;
}

export interface SqlSort {
  readonly expr: string;
  // True when the value is empty; those rows go last in either direction.
  readonly empty?: string;
  // Fixed ascending orderings before the id.
  readonly then?: readonly string[];
}

// ListSql is the SQL half of a list, beside its ListSpec.
export interface ListSql {
  readonly fields: Readonly<Record<string, SqlField>>;
  readonly sorts: Readonly<Record<string, SqlSort>>;
  // The id column, the last tiebreak of every sort.
  readonly id: string;
  readonly search?: (text: string, args: SqlArgs) => string;
}

export interface CompiledSql {
  // Conditions joined with AND; empty when there are none.
  readonly where: string;
  readonly args: SqlArgs;
  readonly orderBy: string;
  // 0 for no limit.
  readonly limit: number;
  readonly offset: number;
  // The page lies past every match: count, but read no rows.
  readonly skip: boolean;
}
