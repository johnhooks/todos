import { created, diff } from "../../history/domain/change";
import type { FieldDiffs, FieldValue } from "../../history/types";
import { ConflictError } from "../../shared/domain/conflict-error";
import { InvalidError } from "../../shared/domain/invalid-error";
import { multiLine, singleLine } from "../../shared/domain/text";
import { calendarDate } from "../../shared/domain/time";
import type { ProjectId, Timestamp } from "../../shared/types";
import type {
  NewProject,
  ProjectChange,
  ProjectData,
  ProjectPatch,
  ProjectState,
  ProjectStatus,
} from "../types";
import { isClosedProject, parseProjectStatus } from "./project-status";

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
    return {
      name: projectName(input.name),
      description: multiLine("description", "Description", input.description ?? "", false),
      status,
      targetOn: targetDate(input.targetOn),
      createdAt: now,
      updatedAt: now,
      closedAt: isClosedProject(status) ? now : null,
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

  assertDeleted(): void {
    if (!this.deleted) {
      throw new ConflictError(`Project ${this.id} is not deleted.`);
    }
  }

  // update returns the changed project and what changed, or null when the
  // patch changes nothing. A field is checked only when it changes, so a
  // project named before a rule can still be edited. Closing keeps the first
  // closed time; reopening clears it.
  update(patch: ProjectPatch, now: Timestamp): ProjectChange | null {
    this.assertLive();
    const next = this.state();
    if (patch.name !== undefined && patch.name !== this.name) next.name = projectName(patch.name);
    if (patch.description !== undefined && patch.description !== this.description) {
      next.description = multiLine("description", "Description", patch.description, false);
    }
    if (patch.status !== undefined) next.status = parseProjectStatus(patch.status);
    if (patch.targetOn !== undefined) next.targetOn = targetDate(patch.targetOn);
    if (!isClosedProject(next.status)) next.closedAt = null;
    else if (!isClosedProject(this.status)) next.closedAt = now;
    const project = new Project({ ...next, updatedAt: now });
    const fields = diff(this.fields(), project.fields());
    return Object.keys(fields).length === 0 ? null : { project, fields };
  }

  // delete hides the project; its issues keep it until a purge.
  delete(now: Timestamp): Project {
    this.assertLive();
    return new Project({ ...this.state(), deletedAt: now });
  }

  restore(): Project {
    this.assertDeleted();
    return new Project({ ...this.state(), deletedAt: null });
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

  private state(): Mutable<ProjectState> {
    return {
      id: this.id,
      name: this.name,
      description: this.description,
      status: this.status,
      targetOn: this.targetOn,
      createdAt: this.createdAt,
      updatedAt: this.updatedAt,
      closedAt: this.closedAt,
      deletedAt: this.deletedAt,
    };
  }
}

type Mutable<T> = { -readonly [K in keyof T]: T[K] };

function targetDate(value: string | null | undefined): string | null {
  const target = value?.trim() ?? "";
  return target === "" ? null : calendarDate("target_on", "Target date", target);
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
