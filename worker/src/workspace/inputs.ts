import type { WriteMeta } from "../history/types";
import type { IssuePatch, NewIssue } from "../issue/types";
import type { NewProject, ProjectPatch } from "../project/types";
import { issueId, projectId } from "../shared/domain/ids";
import {
  allowedKeys,
  type Json,
  nullableId,
  nullableText,
  object,
  pick,
  requiredText,
  text,
  textList,
} from "../shared/infrastructure/json-input";

// The Workspace's RPC inputs, checked on arrival: an RPC caller is as outside
// as an HTTP one, and a wrong type would otherwise reach the domain's string
// methods and fail as internal. Fields are named in snake_case, as the
// domain's own errors name them.
const snake = (key: string) => key.replace(/[A-Z]/g, (c) => `_${c.toLowerCase()}`);

const issueFields = [
  "title",
  "notes",
  "status",
  "priority",
  "waitingOn",
  "owedTo",
  "dueOn",
  "snoozedUntil",
  "projectId",
];

function fields(b: Json) {
  const t = (k: string) => text(b, k, snake(k));
  const n = (k: string) => nullableText(b, k, snake(k));
  return pick({
    title: t("title"),
    notes: t("notes"),
    status: t("status"),
    priority: t("priority"),
    waitingOn: n("waitingOn"),
    owedTo: n("owedTo"),
    dueOn: n("dueOn"),
    snoozedUntil: n("snoozedUntil"),
  });
}

function project(b: Json): { projectId?: ReturnType<typeof projectId> | null } {
  const v = nullableId(b, "projectId", "project_id");
  return v === undefined ? {} : { projectId: v === null ? null : projectId(v) };
}

export function newIssue(raw: unknown): NewIssue {
  const b = allowedKeys(object(raw, "input", "A new issue"), [
    ...issueFields,
    "source",
    "parentId",
    "links",
  ]);
  const parent = nullableId(b, "parentId", "parent_id");
  return {
    ...fields(b),
    ...pick({ source: text(b, "source"), links: textList(b, "links") }),
    ...(parent == null ? {} : { parentId: issueId(parent, "parent_id") }),
    ...project(b),
    title: requiredText(b, "title"),
  };
}

export function issuePatch(raw: unknown): IssuePatch {
  const b = allowedKeys(object(raw, "patch", "A patch"), [...issueFields, "parentId"]);
  const parent = nullableId(b, "parentId", "parent_id");
  return {
    ...fields(b),
    ...(parent === undefined
      ? {}
      : { parentId: parent === null ? null : issueId(parent, "parent_id") }),
    ...project(b),
  };
}

export function newProject(raw: unknown): NewProject {
  const b = allowedKeys(object(raw, "input", "A new project"), [
    "name",
    "description",
    "status",
    "targetOn",
  ]);
  return {
    ...pick({
      description: text(b, "description"),
      status: text(b, "status"),
      targetOn: nullableText(b, "targetOn", "target_on"),
    }),
    name: requiredText(b, "name"),
  };
}

export function projectPatch(raw: unknown): ProjectPatch {
  const b = allowedKeys(object(raw, "patch", "A patch"), [
    "name",
    "description",
    "status",
    "targetOn",
  ]);
  return pick({
    name: text(b, "name"),
    description: text(b, "description"),
    status: text(b, "status"),
    targetOn: nullableText(b, "targetOn", "target_on"),
  });
}

export function writeMeta(raw: unknown): WriteMeta {
  if (raw === undefined) return {};
  const b = allowedKeys(object(raw, "meta", "Where a write came from"), ["via", "reason"]);
  return pick({ via: nullableText(b, "via"), reason: nullableText(b, "reason") });
}
