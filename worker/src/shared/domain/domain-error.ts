import type { ErrorCode } from "../types";

// A failure the domain expects and can explain to a user. Anything thrown that
// is not a DomainError is a bug, reported as internal with its detail logged.
export abstract class DomainError extends Error {
  abstract readonly code: Exclude<ErrorCode, "internal">;
  readonly field: string | null;

  protected constructor(message: string, field: string | null) {
    super(message);
    this.name = new.target.name;
    this.field = field;
  }
}
