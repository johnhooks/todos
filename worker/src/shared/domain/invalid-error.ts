import { DomainError } from "./domain-error";

export class InvalidError extends DomainError {
  readonly code = "invalid";

  constructor(field: string, message: string) {
    super(message, field);
  }
}
