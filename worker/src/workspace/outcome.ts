import { DomainError } from "../shared/domain/domain-error";
import type { Outcome } from "./types";

// outcome runs fn and turns a DomainError into its body. Anything else is a
// bug: its detail is logged and the caller gets only that something failed.
export function outcome<T>(op: string, fn: () => T): Outcome<T> {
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
    console.error({
      msg: "operation failed",
      op,
      error: String(err),
      stack: err instanceof Error ? err.stack : undefined,
    });
    return {
      ok: false,
      error: { code: "internal", message: "Something went wrong; details are in the log." },
    };
  }
}
