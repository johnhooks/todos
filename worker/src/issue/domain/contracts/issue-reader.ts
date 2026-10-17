import type { IssueId, Page } from "../../../shared/types";
import type { IssueDetailView, IssueListQuery, IssueSummaryView } from "../../types";

// IssueReader is the read side: SQL straight to views. Listing compiles to SQL,
// so no second, in-memory implementation exists to drift from it.
export interface IssueReader {
  // get returns the issue with what it holds, or null when none has the id.
  get(id: IssueId): IssueDetailView | null;
  list(query: IssueListQuery): Page<IssueSummaryView>;
}
