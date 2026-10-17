import type { IssueId } from "../../../shared/types";
import type { ChangesetView } from "../../types";

// HistoryReader is the read side: SQL straight to views, with no domain model
// in between, since reads change nothing a rule could protect.
export interface HistoryReader {
  // forIssue returns the issue's changesets oldest first, or null when no such
  // issue exists. A deleted issue still has its history.
  forIssue(id: IssueId): ChangesetView[] | null;
}
