import { Token } from "../shared/infrastructure/token";
import type { AddProject } from "./application/commands/add-project";
import type { DeleteProject } from "./application/commands/delete-project";
import type { PurgeProject } from "./application/commands/purge-project";
import type { RestoreProject } from "./application/commands/restore-project";
import type { UpdateProject } from "./application/commands/update-project";
import type { GetProject } from "./application/queries/get-project";
import type { ListProjects } from "./application/queries/list-projects";
import type { ProjectByName } from "./application/queries/project-by-name";
import type { ProjectReader } from "./domain/contracts/project-reader";
import type { ProjectRepository } from "./domain/contracts/project-repository";

export const projectTokens = {
  repository: new Token<ProjectRepository>("project.ProjectRepository"),
  reader: new Token<ProjectReader>("project.ProjectReader"),
  addProject: new Token<AddProject>("project.AddProject"),
  updateProject: new Token<UpdateProject>("project.UpdateProject"),
  deleteProject: new Token<DeleteProject>("project.DeleteProject"),
  restoreProject: new Token<RestoreProject>("project.RestoreProject"),
  purgeProject: new Token<PurgeProject>("project.PurgeProject"),
  getProject: new Token<GetProject>("project.GetProject"),
  projectByName: new Token<ProjectByName>("project.ProjectByName"),
  listProjects: new Token<ListProjects>("project.ListProjects"),
};
