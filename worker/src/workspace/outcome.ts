import type { Logger } from "../shared/domain/contracts/logger";
import { DomainError } from "../shared/domain/domain-error";
import type { Outcome } from "./types";

// outcome runs fn and turns a DomainError into its body. Anything else is a
// bug: its detail is logged and the caller gets only that something failed.
export function outcome<T>(op: string, fn: () => T, log: Logger): Outcome<T> {
  try {
    return { ok: true, value: fn() };
  } catch (err) {
    if (err instanceof DomainError) {
      return {
        ok: false,
        error: {
          code: err.code,
          message: err.message,
          ...(err.field === null ? {} : { field: err.field }),
        },
      };
    }
    log.error("operation failed", { op, exception: err });
    return {
      ok: false,
      error: { code: "internal", message: "Something went wrong; details are in the log." },
    };
  }
}
