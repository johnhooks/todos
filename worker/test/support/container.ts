import type { Container } from "../../src/shared/infrastructure/container";
import type { Sql } from "../../src/shared/infrastructure/sql";
import { sharedTokens } from "../../src/shared/provider";
import { buildContainer } from "../../src/workspace/container";
import { FrozenClock } from "./frozen-clock";
import { inStorage } from "./storage";

export interface Wired {
  c: Container;
  clock: FrozenClock;
  sql: Sql;
}

// inContainer runs fn with the real wiring on a fresh, migrated database, the
// clock frozen so timestamps can be asserted.
export function inContainer<T>(fn: (w: Wired) => T): Promise<T> {
  return inStorage((storage) => {
    const c = buildContainer(storage);
    const clock = new FrozenClock();
    c.singleton(sharedTokens.clock, () => clock);
    return fn({ c, clock, sql: c.get(sharedTokens.sql) });
  });
}
