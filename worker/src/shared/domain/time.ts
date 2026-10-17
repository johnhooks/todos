import type { Timestamp } from "../types";
import { InvalidError } from "./invalid-error";

export function toTimestamp(date: Date): Timestamp {
  return date.toISOString().replace(/\.\d{3}Z$/, "Z") as Timestamp;
}

const datePattern = /^(\d{4})-(\d{2})-(\d{2})$/;

// calendarDate checks a `YYYY-MM-DD` date with no time of day. The round trip
// through Date.UTC rejects dates that match the pattern but do not exist.
export function calendarDate(field: string, label: string, value: string): string {
  const m = datePattern.exec(value);
  if (m) {
    const [y, mo, d] = [Number(m[1]), Number(m[2]), Number(m[3])];
    const date = new Date(Date.UTC(y, mo - 1, d));
    if (date.getUTCFullYear() === y && date.getUTCMonth() === mo - 1 && date.getUTCDate() === d) {
      return value;
    }
  }
  throw new InvalidError(field, `${label} must be a real date in YYYY-MM-DD form.`);
}
