import type { Timestamp } from "../../../shared/types";
import type { Change, CheckedMeta, Erasure } from "../../types";

// History records one changeset per write, inside the write's transaction. A
// write that changed nothing records nothing.
export interface History {
  record(op: string, at: Timestamp, meta: CheckedMeta, changes: readonly Change[]): void;
  // erase removes the changes a purge must not leave behind.
  erase(target: Erasure): void;
  // pruneEmpty removes the changesets an erase left with no changes.
  pruneEmpty(): void;
}
