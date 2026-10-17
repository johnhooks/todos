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

  // startOfDay is the instant a day starts in the zone. The offset is taken at
  // the guess and again at the result, since a daylight-saving change between
  // UTC midnight and local midnight moves it.
  startOfDay(date: string): Timestamp {
    const [y, m, d] = date.split("-").map(Number) as [number, number, number];
    const wall = Date.UTC(y, m - 1, d);
    let t = wall - this.#offset(wall);
    t = wall - this.#offset(t);
    return toTimestamp(new Date(t));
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
