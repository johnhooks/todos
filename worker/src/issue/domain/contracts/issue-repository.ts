import type { IssueId } from "../../../shared/types";
import type { IssueData } from "../../types";
import type { Issue } from "../issue";

// IssueRepository is the write side: load an issue, apply its rules, save it.
// Every method is synchronous so a use case can run in one transaction.
export interface IssueRepository {
  // find returns the issue, deleted or not, or null when none has the id.
  find(id: IssueId): Issue | null;
  add(data: IssueData): Issue;
  save(issue: Issue): void;
}
