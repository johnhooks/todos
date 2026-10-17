import type { Transaction } from "../../src/shared/domain/contracts/transaction";
import type { DurableTransaction } from "../../src/shared/infrastructure/durable-transaction";
import type { ImmediateTransaction } from "../support/immediate-transaction";

// Compile-only checks, included by tsc. Never invoke these callbacks: rejecting
// an already-started async function cannot cancel its continuation.
export function transactionTypes(
  tx: Transaction,
  durable: DurableTransaction,
  immediate: ImmediateTransaction,
  maybeAsync: () => number | Promise<number>,
  thenable: () => PromiseLike<number>,
): number {
  // @ts-expect-error Promise-returning callbacks are forbidden through the port.
  void tx.run(() => Promise.resolve(1));
  // @ts-expect-error Async callbacks are forbidden on the concrete adapter too.
  void durable.run(async () => {
    await Promise.resolve();
    return 1;
  });
  // @ts-expect-error Test doubles must enforce the same contract.
  void immediate.run(() => Promise.resolve(1));
  // @ts-expect-error A callback that might return a Promise is also unsafe.
  void tx.run(maybeAsync);
  // @ts-expect-error Custom Promise-like objects must not evade the type check.
  void tx.run(thenable);
  tx.run(() => {});
  return tx.run(() => 1);
}
