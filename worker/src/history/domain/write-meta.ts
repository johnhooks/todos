import { optionalLine } from "../../shared/domain/text";
import type { CheckedMeta, WriteMeta } from "../types";

export function checkMeta(meta: WriteMeta): CheckedMeta {
  return {
    via: optionalLine("via", "Entry point", meta.via ?? null),
    reason: optionalLine("reason", "Reason", meta.reason ?? null),
  };
}
