import { DomainError } from "./domain-error";

export class ConflictError extends DomainError {
  readonly code = "conflict";

  constructor(message: string, field: string | null = null) {
    super(message, field);
  }
}
