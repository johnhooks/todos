import { historyTokens } from "../history/tokens";
import { issueTokens } from "../issue/tokens";
import type { Container } from "../shared/infrastructure/container";
import { sharedTokens } from "../shared/tokens";
import { AddLabel } from "./application/commands/add-label";
import { RemoveLabel } from "./application/commands/remove-label";
import { ListLabels } from "./application/queries/list-labels";
import { SqliteLabelReader } from "./infrastructure/sqlite-label-reader";
import { SqliteLabelRepository } from "./infrastructure/sqlite-label-repository";
import { labelTokens } from "./tokens";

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
    .singleton(labelTokens.removeLabel, (c) => new RemoveLabel(...deps(c)))
    .singleton(labelTokens.reader, (c) => new SqliteLabelReader(c.get(sharedTokens.sql)))
    .singleton(labelTokens.listLabels, (c) => new ListLabels(c.get(labelTokens.reader)));
}
