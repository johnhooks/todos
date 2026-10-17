import { historyTokens } from "../history/provider";
import type { Container } from "../shared/infrastructure/container";
import { Token } from "../shared/infrastructure/token";
import { sharedTokens } from "../shared/provider";
import { AddProject } from "./application/commands/add-project";
import { ListProjects } from "./application/queries/list-projects";
import type { ProjectReader } from "./domain/contracts/project-reader";
import type { ProjectRepository } from "./domain/contracts/project-repository";
import { SqliteProjectReader } from "./infrastructure/sqlite-project-reader";
import { SqliteProjectRepository } from "./infrastructure/sqlite-project-repository";

export const projectTokens = {
  repository: new Token<ProjectRepository>("project.ProjectRepository"),
  reader: new Token<ProjectReader>("project.ProjectReader"),
  addProject: new Token<AddProject>("project.AddProject"),
  listProjects: new Token<ListProjects>("project.ListProjects"),
};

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
    .singleton(projectTokens.listProjects, (c) => new ListProjects(c.get(projectTokens.reader)));
}
