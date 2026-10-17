import { DomainError } from "./domain-error";

export class NotFoundError extends DomainError {
  readonly code = "not_found";

  constructor(message: string) {
    super(message, null);
  }
}
