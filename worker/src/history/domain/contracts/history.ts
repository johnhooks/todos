import type { Timestamp } from "../../../shared/types";
import type { Change, CheckedMeta } from "../../types";

// History records one changeset per write, inside the write's transaction. A
// write that changed nothing records nothing.
export interface History {
  record(op: string, at: Timestamp, meta: CheckedMeta, changes: readonly Change[]): void;
}
