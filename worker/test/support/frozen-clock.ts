import type { Clock } from "../../src/shared/domain/contracts/clock";
import { toTimestamp } from "../../src/shared/domain/time";
import type { Timestamp } from "../../src/shared/types";

export class FrozenClock implements Clock {
  #now: Date;

  constructor(at = "2026-10-14T09:00:00Z") {
    this.#now = new Date(at);
  }

  now(): Timestamp {
    return toTimestamp(this.#now);
  }

  set(at: string): void {
    this.#now = new Date(at);
  }

  advance(seconds: number): void {
    this.#now = new Date(this.#now.getTime() + seconds * 1000);
  }
}
