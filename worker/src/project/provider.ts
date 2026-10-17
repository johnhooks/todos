import { historyTokens } from "../history/tokens";
import type { Container } from "../shared/infrastructure/container";
import { sharedTokens } from "../shared/tokens";
import { AddProject } from "./application/commands/add-project";
import { ListProjects } from "./application/queries/list-projects";
import { SqliteProjectReader } from "./infrastructure/sqlite-project-reader";
import { SqliteProjectRepository } from "./infrastructure/sqlite-project-repository";
import { projectTokens } from "./tokens";

export function registerProjects(c: Container): void {
  c.singleton(projectTokens.repository, (c) => new SqliteProjectRepository(c.get(sharedTokens.sql)))
    .singleton(projectTokens.reader, (c) => new SqliteProjectReader(c.get(sharedTokens.sql)))
    .singleton(
      projectTokens.addProject,
      (c) =>
        new AddProject(
          c.get(projectTokens.repository),
          c.get(historyTokens.history),
          c.get(sharedTokens.transaction),
          c.get(sharedTokens.clock),
        ),
    )
    .singleton(
      projectTokens.listProjects,
      (c) => new ListProjects(c.get(projectTokens.reader), c.get(sharedTokens.zone)),
    );
}
