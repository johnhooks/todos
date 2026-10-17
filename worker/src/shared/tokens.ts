import type { Clock } from "./domain/contracts/clock";
import type { Logger } from "./domain/contracts/logger";
import type { Transaction } from "./domain/contracts/transaction";
import type { Zone } from "./domain/zone";
import type { Sql } from "./infrastructure/sql";
import { Token } from "./infrastructure/token";

export const sharedTokens = {
  sql: new Token<Sql>("shared.Sql"),
  transaction: new Token<Transaction>("shared.Transaction"),
  clock: new Token<Clock>("shared.Clock"),
  zone: new Token<Zone>("shared.Zone"),
  logger: new Token<Logger>("shared.Logger"),
};
