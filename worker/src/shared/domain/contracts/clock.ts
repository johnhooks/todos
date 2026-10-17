import type { Timestamp } from "../../types";

export interface Clock {
  now(): Timestamp;
}
