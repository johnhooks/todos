import type { Timestamp } from "../types";
import { InvalidError } from "./invalid-error";

// The latest timestamp: an instant past the year 9999 has no four-digit year,
// and toISOString writes it as "+010000-...", which sorts before every stored
// time. Written as hour 24 of the last day, it sorts after them all, and the
// clock never stores a time past it.
const beyondLastDay = "9999-12-31T24:00:00Z" as Timestamp;

export function toTimestamp(date: Date): Timestamp {
  if (date.getUTCFullYear() > 9999) return beyondLastDay;
  return date.toISOString().replace(/\.\d{3}Z$/, "Z") as Timestamp;
}

// utc is Date.UTC without its trap: Date.UTC reads years 0 to 99 as 1900 to
// 1999, where setUTCFullYear takes the year as given.
export function utc(y: number, m: number, d: number, h = 0, mi = 0, s = 0): number {
  const date = new Date(0);
  date.setUTCFullYear(y, m - 1, d);
  date.setUTCHours(h, mi, s, 0);
  return date.getTime();
}

const datePattern = /^(\d{4})-(\d{2})-(\d{2})$/;

// isCalendarDate reports a `YYYY-MM-DD` date with no time of day. The round
// trip rejects dates that match the pattern but do not exist.
export function isCalendarDate(value: string): boolean {
  const m = datePattern.exec(value);
  if (m === null) return false;
  const [y, mo, d] = [Number(m[1]), Number(m[2]), Number(m[3])];
  const date = new Date(utc(y, mo, d));
  return date.getUTCFullYear() === y && date.getUTCMonth() === mo - 1 && date.getUTCDate() === d;
}

export function calendarDate(field: string, label: string, value: string): string {
  if (isCalendarDate(value)) return value;
  throw new InvalidError(field, `${label} must be a real date in YYYY-MM-DD form.`);
}

// nextDay is the calendar date after date, which must be a real date. After
// 9999-12-31 it is 10000-01-01, which only startOfDay reads.
export function nextDay(date: string): string {
  const [y, m, d] = date.split("-").map(Number) as [number, number, number];
  const next = new Date(utc(y, m, d + 1));
  const pad = (n: number, w: number) => String(n).padStart(w, "0");
  return `${pad(next.getUTCFullYear(), 4)}-${pad(next.getUTCMonth() + 1, 2)}-${pad(next.getUTCDate(), 2)}`;
}
