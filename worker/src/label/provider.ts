import { historyTokens } from "../history/provider";
import { issueTokens } from "../issue/provider";
import type { Container } from "../shared/infrastructure/container";
import { Token } from "../shared/infrastructure/token";
import { sharedTokens } from "../shared/provider";
import { AddLabel } from "./application/commands/add-label";
import { RemoveLabel } from "./application/commands/remove-label";
import type { LabelRepository } from "./domain/contracts/label-repository";
import { SqliteLabelRepository } from "./infrastructure/sqlite-label-repository";

export const labelTokens = {
  repository: new Token<LabelRepository>("label.LabelRepository"),
  addLabel: new Token<AddLabel>("label.AddLabel"),
  removeLabel: new Token<RemoveLabel>("label.RemoveLabel"),
};

export function registerLabels(c: Container): void {
  const deps = (c: Container) =>
    [
      c.get(labelTokens.repository),
      c.get(issueTokens.repository),
      c.get(historyTokens.history),
      c.get(sharedTokens.transaction),
      c.get(sharedTokens.clock),
    ] as const;
  c.singleton(labelTokens.repository, (c) => new SqliteLabelRepository(c.get(sharedTokens.sql)))
    .singleton(labelTokens.addLabel, (c) => new AddLabel(...deps(c)))
    .singleton(labelTokens.removeLabel, (c) => new RemoveLabel(...deps(c)));
}
