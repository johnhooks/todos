import type { PathToken } from "../types";

// JsonError is a document readJson refused: bad syntax at a byte, or a key
// given twice at a path.
export class JsonError extends Error {
  readonly kind: "syntax" | "duplicate";
  readonly path: readonly PathToken[];
  // From 0, in UTF-8 bytes, as the Go reader counts.
  readonly offset: number;

  constructor(
    kind: "syntax" | "duplicate",
    message: string,
    path: readonly PathToken[],
    offset: number,
  ) {
    super(message);
    this.name = "JsonError";
    this.kind = kind;
    this.path = path;
    this.offset = offset;
  }
}
