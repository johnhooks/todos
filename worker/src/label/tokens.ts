import { Token } from "../shared/infrastructure/token";
import type { AddLabel } from "./application/commands/add-label";
import type { RemoveLabel } from "./application/commands/remove-label";
import type { ListLabels } from "./application/queries/list-labels";
import type { LabelReader } from "./domain/contracts/label-reader";
import type { LabelRepository } from "./domain/contracts/label-repository";

export const labelTokens = {
  repository: new Token<LabelRepository>("label.LabelRepository"),
  addLabel: new Token<AddLabel>("label.AddLabel"),
  removeLabel: new Token<RemoveLabel>("label.RemoveLabel"),
  reader: new Token<LabelReader>("label.LabelReader"),
  listLabels: new Token<ListLabels>("label.ListLabels"),
};
