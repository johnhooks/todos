import { created, diff } from "../../history/domain/change";
import type { FieldDiffs, FieldValue } from "../../history/types";
import { ConflictError } from "../../shared/domain/conflict-error";
import { InvalidError } from "../../shared/domain/invalid-error";
import { multiLine, optionalLine, singleLine } from "../../shared/domain/text";
import { calendarDate } from "../../shared/domain/time";
import type { IssueId, ProjectId, Timestamp } from "../../shared/types";
import type {
  IssueChange,
  IssueData,
  IssuePatch,
  IssueState,
  IssueStatus,
  NewIssue,
  Priority,
} from "../types";
import { parsePriority } from "./priority";
import { isClosed, parseIssueStatus } from "./status";

type Draft = { -readonly [K in keyof IssueData]: IssueData[K] };

export class Issue implements IssueState {
  // A literal with the same fields is not an Issue, so nothing skips the rules
  // in draft() and update() by building one.
  declare private readonly nominal: never;

  readonly id: IssueId;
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

  private constructor(s: IssueState) {
    this.id = s.id;
    this.parentId = s.parentId;
    this.projectId = s.projectId;
    this.title = s.title;
    this.notes = s.notes;
    this.status = s.status;
    this.priority = s.priority;
    this.waitingOn = s.waitingOn;
    this.owedTo = s.owedTo;
    this.dueOn = s.dueOn;
    this.snoozedUntil = s.snoozedUntil;
    this.source = s.source;
    this.createdAt = s.createdAt;
    this.updatedAt = s.updatedAt;
    this.closedAt = s.closedAt;
    this.deletedAt = s.deletedAt;
  }

  // fromState rebuilds a stored issue. Stored values are trusted: they passed
  // the rules when written.
  static fromState(state: IssueState): Issue {
    return new Issue(state);
  }

  // draft checks a new issue; the repository gives it an id when it is added.
  static draft(input: NewIssue, now: Timestamp): IssueData {
    const row: Draft = {
      parentId: input.parentId ?? null,
      projectId: input.projectId ?? null,
      title: input.title,
      notes: input.notes ?? "",
      status: parseIssueStatus(input.status ?? "open"),
      priority: parsePriority(input.priority ?? "none"),
      waitingOn: input.waitingOn ?? null,
      owedTo: input.owedTo ?? null,
      dueOn: input.dueOn ?? null,
      snoozedUntil: input.snoozedUntil ?? null,
      source: input.source ?? "",
      createdAt: now,
      updatedAt: now,
      closedAt: null,
      deletedAt: null,
    };
    return applyRules(
      null,
      row,
      { waitingOn: given(input.waitingOn), snooze: given(input.snoozedUntil) },
      now,
    );
  }

  get deleted(): boolean {
    return this.deletedAt !== null;
  }

  assertLive(): void {
    if (this.deleted) {
      throw new ConflictError(`Issue ${this.id} is deleted.`);
    }
  }

  // assertDeleted guards a restore or purge, which only a deleted issue takes.
  assertDeleted(): void {
    if (!this.deleted) {
      throw new ConflictError(`Issue ${this.id} is not deleted.`);
    }
  }

  // update returns the changed issue and what changed, or null when the patch
  // changes nothing, so the caller writes nothing.
  update(patch: IssuePatch, now: Timestamp): IssueChange | null {
    this.assertLive();
    const row: Draft = { ...this.state() };
    if (patch.title !== undefined) row.title = patch.title;
    if (patch.notes !== undefined) row.notes = patch.notes;
    if (patch.status !== undefined) row.status = parseIssueStatus(patch.status);
    if (patch.priority !== undefined) row.priority = parsePriority(patch.priority);
    if (patch.waitingOn !== undefined) row.waitingOn = patch.waitingOn;
    if (patch.owedTo !== undefined) row.owedTo = patch.owedTo;
    if (patch.dueOn !== undefined) row.dueOn = patch.dueOn;
    if (patch.snoozedUntil !== undefined) row.snoozedUntil = patch.snoozedUntil;
    if (patch.parentId !== undefined) row.parentId = patch.parentId;
    if (patch.projectId !== undefined) row.projectId = patch.projectId;
    const next = applyRules(
      this,
      row,
      { waitingOn: given(patch.waitingOn), snooze: given(patch.snoozedUntil) },
      now,
    );
    const fields = diff(this.fields(), fieldsOf(next));
    if (Object.keys(fields).length === 0) {
      return null;
    }
    return { issue: new Issue({ ...next, id: this.id, updatedAt: now }), fields };
  }

  // touch marks the issue updated by a change to something it holds, such as a
  // comment or a label.
  touch(now: Timestamp): Issue {
    this.assertLive();
    return new Issue({ ...this.state(), updatedAt: now });
  }

  // fields are the issue's values as history records them.
  fields(): Record<string, FieldValue> {
    return fieldsOf(this);
  }

  createdFields(): FieldDiffs {
    return created(this.fields());
  }

  private state(): IssueState {
    return {
      id: this.id,
      parentId: this.parentId,
      projectId: this.projectId,
      title: this.title,
      notes: this.notes,
      status: this.status,
      priority: this.priority,
      waitingOn: this.waitingOn,
      owedTo: this.owedTo,
      dueOn: this.dueOn,
      snoozedUntil: this.snoozedUntil,
      source: this.source,
      createdAt: this.createdAt,
      updatedAt: this.updatedAt,
      closedAt: this.closedAt,
      deletedAt: this.deletedAt,
    };
  }
}

function given(value: string | null | undefined): boolean {
  return value !== undefined && value !== null && value.trim() !== "";
}

function fieldsOf(d: IssueData): Record<string, FieldValue> {
  return {
    parent_id: d.parentId,
    project_id: d.projectId,
    title: d.title,
    notes: d.notes === "" ? null : d.notes,
    status: d.status,
    priority: d.priority === "none" ? null : d.priority,
    waiting_on: d.waitingOn,
    owed_to: d.owedTo,
    due_on: d.dueOn,
    snoozed_until: d.snoozedUntil,
    source: d.source === "" ? null : d.source,
    closed_at: d.closedAt,
  };
}

// applyRules checks row and applies the rules that depend on the issue before
// it, old, which is null for a new issue. A stored value carried over
// unchanged is not checked again, so a row stored before a rule existed can
// still be edited.
function applyRules(
  old: IssueData | null,
  row: Draft,
  explicit: { waitingOn: boolean; snooze: boolean },
  now: Timestamp,
): IssueData {
  const changed = (key: keyof IssueData): boolean => old === null || old[key] !== row[key];

  if (changed("title")) row.title = singleLine("title", "Title", row.title, true);
  if (changed("waitingOn")) row.waitingOn = optionalLine("waiting_on", "Waiting on", row.waitingOn);
  if (changed("owedTo")) row.owedTo = optionalLine("owed_to", "Owed to", row.owedTo);
  if (changed("source")) row.source = singleLine("source", "Source", row.source, false);
  if (changed("notes")) row.notes = multiLine("notes", "Notes", row.notes, false);
  row.dueOn = optionalDate("due_on", "Due date", row.dueOn);
  row.snoozedUntil = optionalDate("snoozed_until", "Snooze date", row.snoozedUntil);

  if (row.status === "waiting") {
    if (row.waitingOn === null) {
      throw new InvalidError("waiting_on", "A waiting issue must say who it is waiting on.");
    }
  } else {
    if (explicit.waitingOn) {
      throw new InvalidError(
        "waiting_on",
        "Only a waiting issue can say who it is waiting on; set the status to waiting.",
      );
    }
    row.waitingOn = null;
  }

  if (isClosed(row.status)) {
    if (explicit.snooze) {
      throw new InvalidError("snoozed_until", "A done or dropped issue cannot be snoozed.");
    }
    row.snoozedUntil = null;
    // Moving between done and dropped keeps the original closed time.
    if (old === null || !isClosed(old.status)) row.closedAt = now;
  } else {
    row.closedAt = null;
  }
  return row;
}

function optionalDate(field: string, label: string, value: string | null): string | null {
  if (value === null || value.trim() === "") {
    return null;
  }
  return calendarDate(field, label, value.trim());
}
