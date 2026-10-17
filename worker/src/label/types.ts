import type { LabelId } from "../shared/types";

export interface Label {
  readonly id: LabelId;
  // The first spelling used, kept as the display name.
  readonly name: string;
}
