import { InvalidError } from "../../shared/domain/invalid-error";
import type { ProjectStatus } from "../types";

export const projectStatuses = [
  "active",
  "paused",
  "done",
  "dropped",
] as const satisfies readonly ProjectStatus[];

export function parseProjectStatus(value: string): ProjectStatus {
  const found = projectStatuses.find((s) => s === value);
  if (found === undefined) {
    throw new InvalidError("status", "Status must be active, paused, done or dropped.");
  }
  return found;
}

export function isClosedProject(status: ProjectStatus): boolean {
  return status === "done" || status === "dropped";
}
