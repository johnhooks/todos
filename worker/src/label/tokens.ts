import { Token } from "../shared/infrastructure/token";
import type { AddLabel } from "./application/commands/add-label";
import type { RemoveLabel } from "./application/commands/remove-label";
import type { LabelRepository } from "./domain/contracts/label-repository";

export const labelTokens = {
  repository: new Token<LabelRepository>("label.LabelRepository"),
  addLabel: new Token<AddLabel>("label.AddLabel"),
  removeLabel: new Token<RemoveLabel>("label.RemoveLabel"),
};
