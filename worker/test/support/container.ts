import type { Container } from "../../src/shared/infrastructure/container";
import type { Sql } from "../../src/shared/infrastructure/sql";
import { sharedTokens } from "../../src/shared/tokens";
import { buildContainer } from "../../src/workspace/container";
import { FrozenClock } from "./frozen-clock";
import { inStorage } from "./storage";

export interface Wired {
  c: Container;
  clock: FrozenClock;
  sql: Sql;
}

// inContainer runs fn with the real wiring on a fresh, migrated database, the
// clock frozen so timestamps can be asserted, in the given time zone and
// with the given home directory.
export function inContainer<T>(fn: (w: Wired) => T, timeZone = "UTC", home = ""): Promise<T> {
  return inStorage((storage) => {
    const c = buildContainer(storage, timeZone, home);
    const clock = new FrozenClock();
    c.singleton(sharedTokens.clock, () => clock);
    return fn({ c, clock, sql: c.get(sharedTokens.sql) });
  });
}
