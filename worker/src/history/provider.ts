import type { Container } from "../shared/infrastructure/container";
import { Token } from "../shared/infrastructure/token";
import { sharedTokens } from "../shared/provider";
import { GetIssueHistory } from "./application/queries/get-issue-history";
import type { History } from "./domain/contracts/history";
import type { HistoryReader } from "./domain/contracts/history-reader";
import { SqliteHistory } from "./infrastructure/sqlite-history";
import { SqliteHistoryReader } from "./infrastructure/sqlite-history-reader";

export const historyTokens = {
  history: new Token<History>("history.History"),
  reader: new Token<HistoryReader>("history.HistoryReader"),
  getIssueHistory: new Token<GetIssueHistory>("history.GetIssueHistory"),
};

export function registerHistory(c: Container): void {
  c.singleton(historyTokens.history, (c) => new SqliteHistory(c.get(sharedTokens.sql)))
    .singleton(historyTokens.reader, (c) => new SqliteHistoryReader(c.get(sharedTokens.sql)))
    .singleton(
      historyTokens.getIssueHistory,
      (c) => new GetIssueHistory(c.get(historyTokens.reader)),
    );
}
