import type { AppliedView, Page } from "../../../query/types";
import type { ChangesetView } from "../../types";

// HistoryReader is the read side: SQL straight to views, with no domain model
// in between, since reads change nothing a rule could protect.
export interface HistoryReader {
  // list returns a page of changesets, each holding only the changes the view
  // matches. Paging counts changesets, not changes.
  list(view: AppliedView): Page<ChangesetView>;
}
