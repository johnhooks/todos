import type { Clock } from "./domain/contracts/clock";
import type { Transaction } from "./domain/contracts/transaction";
import type { Container } from "./infrastructure/container";
import { DurableTransaction } from "./infrastructure/durable-transaction";
import { Sql } from "./infrastructure/sql";
import { SystemClock } from "./infrastructure/system-clock";
import { Token } from "./infrastructure/token";

export const sharedTokens = {
  sql: new Token<Sql>("shared.Sql"),
  transaction: new Token<Transaction>("shared.Transaction"),
  clock: new Token<Clock>("shared.Clock"),
};

export function registerShared(c: Container, storage: DurableObjectStorage): void {
  c.singleton(sharedTokens.sql, () => new Sql(storage.sql))
    // One per object: its depth and after-commit queue are shared state.
    .singleton(sharedTokens.transaction, () => new DurableTransaction(storage))
    .singleton(sharedTokens.clock, () => new SystemClock());
}
