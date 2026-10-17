import type { LabelReader } from "../../domain/contracts/label-reader";
import type { LabelView } from "../../types";

export class ListLabels {
  readonly #reader: LabelReader;

  constructor(reader: LabelReader) {
    this.#reader = reader;
  }

  execute(): LabelView[] {
    return this.#reader.list();
  }
}
