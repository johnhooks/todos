import type { Transaction } from "../../src/shared/domain/contracts/transaction";

export class ImmediateTransaction implements Transaction {
  run<T>(fn: () => T): T {
    return fn();
  }

  afterCommit(fn: () => void): void {
    fn();
  }
}
