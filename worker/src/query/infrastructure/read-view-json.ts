import { InvalidError } from "../../shared/domain/invalid-error";
import { keyPath, pointerPath } from "../domain/key-path";
import { unknownKey, viewKeysAt } from "../domain/parse-view";
import { JsonError } from "./json-error";
import { readJson } from "./strict-json";

// readViewJson reads a view's JSON text strictly. A key in another case or an
// unknown key is refused in document order, before a later repeat would be,
// as the Go reader does; the parsed value still goes through parseView.
export function readViewJson(text: string): unknown {
  if (text.trim() === "") {
    throw new InvalidError("view", "The view is empty.");
  }
  try {
    return readJson(text, (objectPath, key) => {
      const allowed = viewKeysAt(objectPath);
      if (allowed !== null && !allowed.includes(key)) {
        throw unknownKey([...objectPath, key]);
      }
    });
  } catch (err) {
    if (!(err instanceof JsonError)) throw err;
    if (err.kind === "duplicate") {
      throw new InvalidError(
        keyPath(err.path),
        `The view gives ${JSON.stringify(pointerPath(err.path))} more than once.`,
      );
    }
    throw new InvalidError("view", `The view is not valid JSON at byte ${String(err.offset + 1)}.`);
  }
}
