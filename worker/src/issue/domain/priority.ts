import { InvalidError } from "../../shared/domain/invalid-error";
import type { Priority } from "../types";

// Stored as 0 for none and 1 to 4 from urgent to low, so sorting by the
// number puts urgent first once none is moved last.
const byNumber = ["none", "urgent", "high", "medium", "low"] as const satisfies readonly Priority[];

// Every priority, most urgent first and none last, as lists name them.
export const priorities = [
  "urgent",
  "high",
  "medium",
  "low",
  "none",
] as const satisfies readonly Priority[];

export function parsePriority(value: string): Priority {
  const found = byNumber.find((p) => p === value);
  if (found === undefined) {
    throw new InvalidError("priority", "Priority must be urgent, high, medium, low or none.");
  }
  return found;
}

export function priorityNumber(priority: Priority): number {
  return byNumber.indexOf(priority);
}

export function priorityFromNumber(n: number): Priority {
  const found = byNumber[n];
  if (found === undefined) {
    throw new Error(`stored priority ${n} is out of range`);
  }
  return found;
}
