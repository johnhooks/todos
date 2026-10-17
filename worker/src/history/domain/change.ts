import type { FieldDiff, FieldDiffs, FieldValue } from "../types";

// diff pairs each field whose value differs between before and after.
export function diff(
  before: Readonly<Record<string, FieldValue>>,
  after: Readonly<Record<string, FieldValue>>,
): FieldDiffs {
  const out: Record<string, FieldDiff> = {};
  for (const [key, value] of Object.entries(after)) {
    const old = before[key] ?? null;
    if (old !== value) {
      out[key] = [old, value];
    }
  }
  return out;
}

// created records every field set, as new values.
export function created(after: Readonly<Record<string, FieldValue>>): FieldDiffs {
  return diff({}, after);
}
