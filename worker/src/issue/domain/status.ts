import { InvalidError } from "../../shared/domain/invalid-error";
import type { IssueStatus } from "../types";

export const issueStatuses = [
  "open",
  "waiting",
  "done",
  "dropped",
] as const satisfies readonly IssueStatus[];

export function parseIssueStatus(value: string): IssueStatus {
  const found = issueStatuses.find((s) => s === value);
  if (found === undefined) {
    throw new InvalidError("status", "Status must be open, waiting, done or dropped.");
  }
  return found;
}

export function isClosed(status: IssueStatus): boolean {
  return status === "done" || status === "dropped";
}
