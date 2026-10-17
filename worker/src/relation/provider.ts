import { historyTokens } from "../history/tokens";
import { issueTokens } from "../issue/tokens";
import type { Container } from "../shared/infrastructure/container";
import { sharedTokens } from "../shared/tokens";
import { AddRelation } from "./application/commands/add-relation";
import { RemoveRelation } from "./application/commands/remove-relation";
import { SqliteRelationRepository } from "./infrastructure/sqlite-relation-repository";
import { relationTokens } from "./tokens";

export function registerRelations(c: Container): void {
  const deps = (c: Container) =>
    [
      c.get(relationTokens.repository),
      c.get(issueTokens.repository),
      c.get(historyTokens.history),
      c.get(sharedTokens.transaction),
      c.get(sharedTokens.clock),
    ] as const;
  c.singleton(
    relationTokens.repository,
    (c) => new SqliteRelationRepository(c.get(sharedTokens.sql)),
  )
    .singleton(relationTokens.addRelation, (c) => new AddRelation(...deps(c)))
    .singleton(relationTokens.removeRelation, (c) => new RemoveRelation(...deps(c)));
}
