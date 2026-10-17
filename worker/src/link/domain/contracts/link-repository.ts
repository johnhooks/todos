import type { IssueId, Timestamp } from "../../../shared/types";
import type { Link, ParsedLink } from "../../types";

export interface LinkRepository {
  // find returns the issue's link with the ref, or null.
  find(issueId: IssueId, ref: string): Link | null;
  add(issueId: IssueId, link: ParsedLink, at: Timestamp): Link;
  remove(link: Link): void;
  // purgeIssues removes what belongs to the issues, before they are purged.
  purgeIssues(issueIds: readonly IssueId[]): void;
}
