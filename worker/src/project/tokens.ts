import { Token } from "../shared/infrastructure/token";
import type { AddProject } from "./application/commands/add-project";
import type { ListProjects } from "./application/queries/list-projects";
import type { ProjectReader } from "./domain/contracts/project-reader";
import type { ProjectRepository } from "./domain/contracts/project-repository";

export const projectTokens = {
  repository: new Token<ProjectRepository>("project.ProjectRepository"),
  reader: new Token<ProjectReader>("project.ProjectReader"),
  addProject: new Token<AddProject>("project.AddProject"),
  listProjects: new Token<ListProjects>("project.ListProjects"),
};
