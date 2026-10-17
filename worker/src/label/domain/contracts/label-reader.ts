import type { LabelView } from "../../types";

export interface LabelReader {
  // list returns every label, ordered by name ignoring ASCII case.
  list(): LabelView[];
}
