import type { FieldDiffs } from "../history/types";
import type { ProjectId, Timestamp } from "../shared/types";
import type { Project } from "./domain/project";

export type ProjectStatus = "active" | "paused" | "done" | "dropped";

export interface ProjectData {
  readonly name: string;
  readonly description: string;
  readonly status: ProjectStatus;
  readonly targetOn: string | null;
  readonly createdAt: Timestamp;
  readonly updatedAt: Timestamp;
  readonly closedAt: Timestamp | null;
  readonly deletedAt: Timestamp | null;
}

export interface ProjectState extends ProjectData {
  readonly id: ProjectId;
}

export interface NewProject {
  readonly name: string;
  readonly description?: string;
  readonly status?: string;
  readonly targetOn?: string | null;
}

// A project update changes only the fields it names; null or empty clears
// the target date.
export interface ProjectPatch {
  readonly name?: string;
  readonly description?: string;
  readonly status?: string;
  readonly targetOn?: string | null;
}

export interface ProjectChange {
  readonly project: Project;
  readonly fields: FieldDiffs;
}

export interface ProjectView {
  readonly id: number;
  readonly name: string;
  readonly description: string;
  readonly status: ProjectStatus;
  readonly target_on: string | null;
  // Live issues only: open or waiting, and done or dropped.
  readonly open_issues: number;
  readonly closed_issues: number;
  readonly created_at: string;
  readonly updated_at: string;
  readonly closed_at: string | null;
  readonly deleted_at: string | null;
}
