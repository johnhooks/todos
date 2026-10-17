import { Token } from "../shared/infrastructure/token";
import type { ListHistory } from "./application/queries/list-history";
import type { History } from "./domain/contracts/history";
import type { HistoryReader } from "./domain/contracts/history-reader";

export const historyTokens = {
  history: new Token<History>("history.History"),
  reader: new Token<HistoryReader>("history.HistoryReader"),
  listHistory: new Token<ListHistory>("history.ListHistory"),
};
