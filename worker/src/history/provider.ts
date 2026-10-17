import { issueTokens } from "../issue/tokens";
import { projectTokens } from "../project/tokens";
import type { Container } from "../shared/infrastructure/container";
import { sharedTokens } from "../shared/tokens";
import { ListHistory } from "./application/queries/list-history";
import { SqliteHistory } from "./infrastructure/sqlite-history";
import { SqliteHistoryReader } from "./infrastructure/sqlite-history-reader";
import { historyTokens } from "./tokens";

export function registerHistory(c: Container): void {
  c.singleton(historyTokens.history, (c) => new SqliteHistory(c.get(sharedTokens.sql)))
    .singleton(historyTokens.reader, (c) => new SqliteHistoryReader(c.get(sharedTokens.sql)))
    .singleton(
      historyTokens.listHistory,
      (c) =>
        new ListHistory(
          c.get(historyTokens.reader),
          c.get(issueTokens.repository),
          c.get(projectTokens.repository),
          c.get(sharedTokens.zone),
        ),
    );
}
