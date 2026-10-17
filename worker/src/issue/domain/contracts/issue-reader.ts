import type { HomeDir } from "../../../link/types";
import type { AppliedView, Page } from "../../../query/types";
import type { IssueId } from "../../../shared/types";
import type { IssueDetailView, IssueSummaryView } from "../../types";

// IssueReader is the read side: SQL straight to views. Listing compiles to SQL,
// so no second, in-memory implementation exists to drift from it.
export interface IssueReader {
  // get returns the issue with what it holds, or null when none has the id.
  get(id: IssueId): IssueDetailView | null;
  // list returns the page a view asks for; today is the zone's date, which
  // snoozes are judged by, and home reads a link filter's ~/ path.
  list(view: AppliedView, today: string, home: HomeDir): Page<IssueSummaryView>;
}
