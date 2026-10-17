import type { History } from "../../src/history/domain/contracts/history";
import type { Change, CheckedMeta, Erasure } from "../../src/history/types";
import type { Timestamp } from "../../src/shared/types";

export interface Recorded {
  op: string;
  at: Timestamp;
  meta: CheckedMeta;
  changes: readonly Change[];
}

export class RecordingHistory implements History {
  readonly changesets: Recorded[] = [];
  readonly erased: Erasure[] = [];
  pruned = 0;

  record(op: string, at: Timestamp, meta: CheckedMeta, changes: readonly Change[]): void {
    if (changes.length > 0) {
      this.changesets.push({ op, at, meta, changes });
    }
  }

  erase(target: Erasure): void {
    this.erased.push(target);
  }

  pruneEmpty(): void {
    this.pruned++;
  }
}

// ImmediateTransaction runs fn as it is. It cannot roll back, so use case
// tests check that a rejected write fails before it writes, which is also
// what keeps a real rollback rare.
