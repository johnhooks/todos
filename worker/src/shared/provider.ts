import { Zone } from "./domain/zone";
import { ConsoleLogger } from "./infrastructure/console-logger";
import type { Container } from "./infrastructure/container";
import { DurableTransaction } from "./infrastructure/durable-transaction";
import { Sql } from "./infrastructure/sql";
import { SystemClock } from "./infrastructure/system-clock";
import { sharedTokens } from "./tokens";

// An empty or absent time zone means UTC.

export function registerShared(c: Container, storage: DurableObjectStorage, timeZone = ""): void {
  c.singleton(sharedTokens.sql, () => new Sql(storage.sql))
    // One per object: its depth and after-commit queue are shared state.
    .singleton(sharedTokens.transaction, () => new DurableTransaction(storage))
    .singleton(sharedTokens.clock, () => new SystemClock())
    .singleton(sharedTokens.logger, () => new ConsoleLogger())
    .singleton(sharedTokens.zone, () => new Zone(timeZone === "" ? "UTC" : timeZone));
}
