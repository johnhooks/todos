import { expect } from "vitest";
import { DomainError } from "../../src/shared/domain/domain-error";

// fails runs fn and returns the DomainError it throws, so a test can check the
// code, field and message together.
export function fails(fn: () => unknown): DomainError {
  try {
    fn();
  } catch (err) {
    if (err instanceof DomainError) return err;
    throw err;
  }
  return expect.fail("expected a DomainError");
}
