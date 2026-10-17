import { historyTokens } from "../history/tokens";
import { issueTokens } from "../issue/tokens";
import type { Container } from "../shared/infrastructure/container";
import { sharedTokens } from "../shared/tokens";
import { AddProject } from "./application/commands/add-project";
import { DeleteProject } from "./application/commands/delete-project";
import { PurgeProject } from "./application/commands/purge-project";
import { RestoreProject } from "./application/commands/restore-project";
import { UpdateProject } from "./application/commands/update-project";
import { GetProject } from "./application/queries/get-project";
import { ListProjects } from "./application/queries/list-projects";
import { ProjectByName } from "./application/queries/project-by-name";
import { SqliteProjectReader } from "./infrastructure/sqlite-project-reader";
import { SqliteProjectRepository } from "./infrastructure/sqlite-project-repository";
import { projectTokens } from "./tokens";

export function registerProjects(c: Container): void {
  const deps = (c: Container) =>
    [
      c.get(projectTokens.repository),
      c.get(historyTokens.history),
      c.get(sharedTokens.transaction),
      c.get(sharedTokens.clock),
    ] as const;
  c.singleton(projectTokens.repository, (c) => new SqliteProjectRepository(c.get(sharedTokens.sql)))
    .singleton(projectTokens.reader, (c) => new SqliteProjectReader(c.get(sharedTokens.sql)))
    .singleton(projectTokens.addProject, (c) => new AddProject(...deps(c)))
    .singleton(projectTokens.updateProject, (c) => new UpdateProject(...deps(c)))
    .singleton(projectTokens.deleteProject, (c) => new DeleteProject(...deps(c)))
    .singleton(projectTokens.restoreProject, (c) => new RestoreProject(...deps(c)))
    .singleton(
      projectTokens.purgeProject,
      (c) =>
        new PurgeProject(
          c.get(projectTokens.repository),
          c.get(issueTokens.repository),
          c.get(historyTokens.history),
          c.get(sharedTokens.transaction),
          c.get(sharedTokens.clock),
        ),
    )
    .singleton(projectTokens.getProject, (c) => new GetProject(c.get(projectTokens.reader)))
    .singleton(projectTokens.projectByName, (c) => new ProjectByName(c.get(projectTokens.reader)))
    .singleton(
      projectTokens.listProjects,
      (c) => new ListProjects(c.get(projectTokens.reader), c.get(sharedTokens.zone)),
    );
}
