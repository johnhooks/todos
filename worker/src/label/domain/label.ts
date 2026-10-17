import { singleLine } from "../../shared/domain/text";

export function labelName(value: string): string {
  return singleLine("label", "Label", value, true);
}
