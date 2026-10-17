import { historyTokens } from "../history/tokens";
import { issueTokens } from "../issue/tokens";
import type { Container } from "../shared/infrastructure/container";
import { sharedTokens } from "../shared/tokens";
import { AddLink } from "./application/commands/add-link";
import { RemoveLink } from "./application/commands/remove-link";
import { homeDir } from "./domain/home-dir";
import { SqliteLinkRepository } from "./infrastructure/sqlite-link-repository";
import { linkTokens } from "./tokens";

export function registerLinks(c: Container, home: string): void {
  const deps = (c: Container) =>
    [
      c.get(linkTokens.repository),
      c.get(issueTokens.repository),
      c.get(historyTokens.history),
      c.get(sharedTokens.transaction),
      c.get(sharedTokens.clock),
      c.get(linkTokens.home),
    ] as const;
  c.singleton(linkTokens.home, () => homeDir(home))
    .singleton(linkTokens.repository, (c) => new SqliteLinkRepository(c.get(sharedTokens.sql)))
    .singleton(linkTokens.addLink, (c) => new AddLink(...deps(c)))
    .singleton(linkTokens.removeLink, (c) => new RemoveLink(...deps(c)));
}
