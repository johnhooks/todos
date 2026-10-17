import type { DomainError } from "../shared/domain/domain-error";
import type { ErrorBody } from "./types";

// The error shape is built here only, so RPC and HTTP errors cannot drift
// apart.
export function errorBody(err: DomainError): ErrorBody {
  return {
    code: err.code,
    message: err.message,
    ...(err.field === null ? {} : { field: err.field }),
  };
}

// What a caller gets for anything that is not a DomainError: that it failed,
// and where its detail went, never the detail itself.
export const internalError: ErrorBody = {
  code: "internal",
  message: "Something went wrong; details are in the log.",
};
