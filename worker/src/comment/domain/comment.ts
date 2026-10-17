import { InvalidError } from "../../shared/domain/invalid-error";
import { blank, multiLine } from "../../shared/domain/text";

// A comment is markdown added to an issue, never edited afterwards.
export function commentBody(value: string): string {
  const body = multiLine("body", "Comment", value, false);
  if (blank(body)) {
    throw new InvalidError("body", "A comment cannot be empty.");
  }
  return body;
}
