import type { Timestamp } from "../types";
import { toTimestamp } from "./time";

interface WallTime {
  y: number;
  m: number;
  d: number;
  h: number;
  mi: number;
  s: number;
}

// Zone is the time zone whose days dates mean: a date filter's day, and
// today's date for snoozes. Built from an IANA name, it throws on one the
// runtime does not know.
export class Zone {
  readonly name: string;
  readonly #format: Intl.DateTimeFormat;

  constructor(name: string) {
    this.#format = new Intl.DateTimeFormat("en-US", {
      timeZone: name,
      hourCycle: "h23",
      year: "numeric",
      month: "2-digit",
      day: "2-digit",
      hour: "2-digit",
      minute: "2-digit",
      second: "2-digit",
    });
    this.name = this.#format.resolvedOptions().timeZone;
  }

  // Resolve midnight using the offsets on both sides of the date. If it
  // repeats, take its first occurrence. If it does not exist, find the
  // transition that first reaches the date (also covering a skipped day).
  startOfDay(date: string): Timestamp {
    const [y, m, d] = date.split("-").map(Number) as [number, number, number];
    const wall = Date.UTC(y, m - 1, d);
    const span = 2 * 86_400_000;
    const offsets = new Set([
      this.#offset(wall - span),
      this.#offset(wall),
      this.#offset(wall + span),
    ]);
    const candidates = [...offsets].map((offset) => wall - offset).sort((a, b) => a - b);
    for (const t of candidates) {
      if (t + this.#offset(t) === wall) return toTimestamp(new Date(t));
    }

    // No midnight exists: the offset increased across it. Search in whole
    // seconds, matching the precision of stored timestamps and IANA offsets.
    let low = Math.floor((wall - span) / 1000);
    let high = Math.floor((wall + span) / 1000);
    while (high - low > 1) {
      const mid = Math.floor((low + high) / 2);
      const t = mid * 1000;
      if (t + this.#offset(t) >= wall) high = mid;
      else low = mid;
    }
    return toTimestamp(new Date(high * 1000));
  }

  // today is the zone's date at now.
  today(now: Timestamp): string {
    const w = this.#wall(Date.parse(now));
    return `${String(w.y).padStart(4, "0")}-${String(w.m).padStart(2, "0")}-${String(w.d).padStart(2, "0")}`;
  }

  // The zone's offset from UTC at instant t, in milliseconds.
  #offset(t: number): number {
    const w = this.#wall(t);
    return Date.UTC(w.y, w.m - 1, w.d, w.h, w.mi, w.s) - Math.floor(t / 1000) * 1000;
  }

  #wall(t: number): WallTime {
    const parts: Record<string, number> = {};
    for (const p of this.#format.formatToParts(t)) {
      if (p.type !== "literal") parts[p.type] = Number(p.value);
    }
    return {
      y: parts.year ?? 0,
      m: parts.month ?? 0,
      d: parts.day ?? 0,
      h: parts.hour ?? 0,
      mi: parts.minute ?? 0,
      s: parts.second ?? 0,
    };
  }
}
