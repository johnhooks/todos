import type { Operator } from "../types";

// The operator sets most fields take: ids and enums compare by value, dates
// also by order, and is or isNot with a date takes only null.
export const valueOps: readonly Operator[] = ["is", "isNot", "isAny", "isNone"];
export const dateOps: readonly Operator[] = [
  "is",
  "isNot",
  "before",
  "after",
  "beforeInc",
  "afterInc",
  "on",
];
