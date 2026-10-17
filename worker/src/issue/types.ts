import type { FieldDiffs } from "../history/types";
import type { LinkView } from "../link/types";
import type { RelationView } from "../relation/types";
import type { IssueId, ProjectId, Timestamp } from "../shared/types";
import type { Issue } from "./domain/issue";

export type IssueStatus = "open" | "waiting" | "done" | "dropped";

export type Priority = "urgent" | "high" | "medium" | "low" | "none";

export interface IssueData {
  readonly parentId: IssueId | null;
  readonly projectId: ProjectId | null;
  readonly title: string;
  readonly notes: string;
  readonly status: IssueStatus;
  readonly priority: Priority;
  readonly waitingOn: string | null;
  readonly owedTo: string | null;
  readonly dueOn: string | null;
  readonly snoozedUntil: string | null;
  readonly source: string;
  readonly createdAt: Timestamp;
  readonly updatedAt: Timestamp;
  readonly closedAt: Timestamp | null;
  readonly deletedAt: Timestamp | null;
}

export interface IssueState extends IssueData {
  readonly id: IssueId;
}

// What a caller may give for a new issue. Status and priority arrive as text
// and are checked by the domain, so every way in gets the same validation.
export interface NewIssue {
  readonly title: string;
  readonly notes?: string;
  readonly status?: string;
  readonly priority?: string;
  readonly waitingOn?: string | null;
  readonly owedTo?: string | null;
  readonly dueOn?: string | null;
  readonly snoozedUntil?: string | null;
  readonly source?: string;
  readonly parentId?: IssueId | null;
  readonly projectId?: ProjectId | null;
  // URLs or paths, linked in the same write.
  readonly links?: readonly string[];
}

// An update changes only the fields it names; null clears a field.
export interface IssuePatch {
  readonly title?: string;
  readonly notes?: string;
  readonly status?: string;
  readonly priority?: string;
  readonly waitingOn?: string | null;
  readonly owedTo?: string | null;
  readonly dueOn?: string | null;
  readonly snoozedUntil?: string | null;
  // Another parent, or null for none. Moving takes no project from the parent.
  readonly parentId?: IssueId | null;
  readonly projectId?: ProjectId | null;
}

export interface IssueChange {
  readonly issue: Issue;
  readonly fields: FieldDiffs;
}

export interface IssueSummaryView {
  readonly id: number;
  readonly parent_id: number | null;
  readonly project_id: number | null;
  readonly project: string | null;
  readonly title: string;
  readonly status: IssueStatus;
  readonly priority: Priority;
  readonly waiting_on: string | null;
  readonly owed_to: string | null;
  readonly due_on: string | null;
  readonly snoozed_until: string | null;
  readonly source: string;
  readonly labels: readonly string[];
  // The live open or waiting issues blocking this one.
  readonly blocked_by: readonly number[];
  readonly sub_issue_count: number;
  readonly sub_issue_closed_count: number;
  readonly created_at: string;
  readonly updated_at: string;
  readonly closed_at: string | null;
  readonly deleted_at: string | null;
}

export interface CommentView {
  readonly id: number;
  readonly body: string;
  readonly created_at: string;
}

export interface IssueDetailView extends IssueSummaryView {
  readonly notes: string;
  readonly parent: IssueSummaryView | null;
  readonly sub_issues: readonly IssueSummaryView[];
  readonly links: readonly LinkView[];
  readonly relations: readonly RelationView[];
  readonly comments: readonly CommentView[];
}
