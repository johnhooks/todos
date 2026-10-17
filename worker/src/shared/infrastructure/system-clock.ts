import type { Clock } from "../domain/contracts/clock";
import { toTimestamp } from "../domain/time";
import type { Timestamp } from "../types";

export class SystemClock implements Clock {
  now(): Timestamp {
    return toTimestamp(new Date());
  }
}
