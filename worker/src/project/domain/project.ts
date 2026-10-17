import { created } from "../../history/domain/change";
import type { FieldDiffs, FieldValue } from "../../history/types";
import { ConflictError } from "../../shared/domain/conflict-error";
import { InvalidError } from "../../shared/domain/invalid-error";
import { multiLine, singleLine } from "../../shared/domain/text";
import { calendarDate } from "../../shared/domain/time";
import type { ProjectId, Timestamp } from "../../shared/types";
import type { NewProject, ProjectData, ProjectState, ProjectStatus } from "../types";
import { parseProjectStatus } from "./project-status";

export class Project implements ProjectState {
  declare private readonly nominal: never;

  readonly id: ProjectId;
  readonly name: string;
  readonly description: string;
  readonly status: ProjectStatus;
  readonly targetOn: string | null;
  readonly createdAt: Timestamp;
  readonly updatedAt: Timestamp;
  readonly closedAt: Timestamp | null;
  readonly deletedAt: Timestamp | null;

  private constructor(s: ProjectState) {
    this.id = s.id;
    this.name = s.name;
    this.description = s.description;
    this.status = s.status;
    this.targetOn = s.targetOn;
    this.createdAt = s.createdAt;
    this.updatedAt = s.updatedAt;
    this.closedAt = s.closedAt;
    this.deletedAt = s.deletedAt;
  }

  static fromState(state: ProjectState): Project {
    return new Project(state);
  }

  static draft(input: NewProject, now: Timestamp): ProjectData {
    const status = parseProjectStatus(input.status ?? "active");
    const target = input.targetOn?.trim() ?? "";
    return {
      name: projectName(input.name),
      description: multiLine("description", "Description", input.description ?? "", false),
      status,
      targetOn: target === "" ? null : calendarDate("target_on", "Target date", target),
      createdAt: now,
      updatedAt: now,
      closedAt: status === "done" || status === "dropped" ? now : null,
      deletedAt: null,
    };
  }

  get deleted(): boolean {
    return this.deletedAt !== null;
  }

  assertLive(): void {
    if (this.deleted) {
      throw new ConflictError(`Project ${this.id} is deleted.`);
    }
  }

  fields(): Record<string, FieldValue> {
    return {
      name: this.name,
      description: this.description === "" ? null : this.description,
      status: this.status,
      target_on: this.targetOn,
      closed_at: this.closedAt,
    };
  }

  createdFields(): FieldDiffs {
    return created(this.fields());
  }
}

// A name of digits alone would be read as an id wherever a project can be
// named either way.
function projectName(value: string): string {
  const name = singleLine("name", "Project name", value, true);
  if (/^\d+$/.test(name)) {
    throw new InvalidError(
      "name",
      "Project name cannot be only digits; it would be read as an id.",
    );
  }
  return name;
}
