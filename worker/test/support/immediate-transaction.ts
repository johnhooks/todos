import type { SyncResult, Transaction } from "../../src/shared/domain/contracts/transaction";

export class ImmediateTransaction implements Transaction {
  run<T>(fn: () => T & SyncResult<T>): T {
    return fn();
  }

  afterCommit(fn: () => void): void {
    fn();
  }
}
