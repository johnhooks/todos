import { DurableObject } from "cloudflare:workers";
import { commentTokens } from "../comment/provider";
import { historyTokens } from "../history/provider";
import type { ChangesetView } from "../history/types";
import { issueTokens } from "../issue/provider";
import type { IssueDetailView, IssuePatch, IssueSummaryView, NewIssue } from "../issue/types";
import { labelTokens } from "../label/provider";
import { projectTokens } from "../project/provider";
import type { ProjectView } from "../project/types";
import { issueId, projectId } from "../shared/domain/ids";
import { NotFoundError } from "../shared/domain/not-found-error";
import type { Container } from "../shared/infrastructure/container";
import { migrate } from "../shared/infrastructure/migrations";
import { schema } from "../shared/infrastructure/schema";
import { sharedTokens } from "../shared/provider";
import type { IssueId, Page } from "../shared/types";
import { buildContainer } from "./container";
import { outcome } from "./outcome";
import type {
  IssuePatchRequest,
  ListIssuesRequest,
  ListProjectsRequest,
  NewIssueRequest,
  NewProjectRequest,
  Outcome,
  WriteMeta,
} from "./types";

// Workspace holds everything in its SQLite database: issues, projects, labels,
// comments and their history. Every request reaches the one instance, so
// there is one writer. Its RPC methods are the inbound port: each runs one use
// case and returns plain views, never domain objects, which would lose their
// methods crossing the RPC boundary.
export class Workspace extends DurableObject<Env> {
  readonly #c: Container;
  readonly #schemaVersion: number;
  readonly #schemaError: Error | null;

  constructor(ctx: DurableObjectState, env: Env) {
    super(ctx, env);
    this.#c = buildContainer(ctx.storage);
    // Synchronous, so it finishes before the first request is served. A failed
    // or too-new schema is kept, not thrown: a throw would reset the object on
    // every request, while this fails each one with an internal error.
    let version = 0;
    let error: Error | null = null;
    try {
      version = migrate(ctx.storage, this.#c.get(sharedTokens.sql), schema);
    } catch (err) {
      error = err instanceof Error ? err : new Error(String(err));
      console.error({ msg: "schema migration failed", error: error.message });
    }
    this.#schemaVersion = version;
    this.#schemaError = error;
  }

  health(): Outcome<{ schema_version: number }> {
    return this.#run("health", () => ({ schema_version: this.#schemaVersion }));
  }

  addIssue(input: NewIssueRequest, meta: WriteMeta = {}): Outcome<IssueDetailView> {
    return this.#run("add_issue", () => {
      const id = this.#c.get(issueTokens.addIssue).execute(toNewIssue(input), meta);
      return this.#issue(id);
    });
  }

  getIssue(id: number): Outcome<IssueDetailView> {
    return this.#run("get_issue", () => this.#issue(issueId(id)));
  }

  listIssues(input: ListIssuesRequest = {}): Outcome<Page<IssueSummaryView>> {
    return this.#run("list_issues", () =>
      this.#c.get(issueTokens.listIssues).execute({
        ...(input.status === undefined ? {} : { status: input.status }),
        ...(input.projectId == null ? {} : { projectId: projectId(input.projectId) }),
        ...(input.page === undefined ? {} : { page: input.page }),
        ...(input.perPage === undefined ? {} : { perPage: input.perPage }),
      }),
    );
  }

  updateIssue(
    id: number,
    patch: IssuePatchRequest,
    meta: WriteMeta = {},
  ): Outcome<IssueDetailView> {
    return this.#run("update_issue", () => {
      const checked = issueId(id);
      this.#c.get(issueTokens.updateIssue).execute(checked, toPatch(patch), meta);
      return this.#issue(checked);
    });
  }

  addComment(id: number, body: string, meta: WriteMeta = {}): Outcome<IssueDetailView> {
    return this.#run("add_comment", () => {
      const checked = issueId(id);
      this.#c.get(commentTokens.addComment).execute(checked, body, meta);
      return this.#issue(checked);
    });
  }

  addLabel(id: number, name: string, meta: WriteMeta = {}): Outcome<IssueDetailView> {
    return this.#run("add_label", () => {
      const checked = issueId(id);
      this.#c.get(labelTokens.addLabel).execute(checked, name, meta);
      return this.#issue(checked);
    });
  }

  removeLabel(id: number, name: string, meta: WriteMeta = {}): Outcome<IssueDetailView> {
    return this.#run("remove_label", () => {
      const checked = issueId(id);
      this.#c.get(labelTokens.removeLabel).execute(checked, name, meta);
      return this.#issue(checked);
    });
  }

  issueHistory(id: number): Outcome<ChangesetView[]> {
    return this.#run("issue_history", () =>
      this.#c.get(historyTokens.getIssueHistory).execute(issueId(id)),
    );
  }

  addProject(input: NewProjectRequest, meta: WriteMeta = {}): Outcome<ProjectView> {
    return this.#run("add_project", () => {
      const id = this.#c.get(projectTokens.addProject).execute(input, meta);
      const view = this.#c.get(projectTokens.reader).get(id);
      if (view === null) {
        throw new NotFoundError(`Project ${id} does not exist.`);
      }
      return view;
    });
  }

  listProjects(input: ListProjectsRequest = {}): Outcome<Page<ProjectView>> {
    return this.#run("list_projects", () =>
      this.#c.get(projectTokens.listProjects).execute({
        ...(input.status === undefined ? {} : { status: input.status }),
        ...(input.page === undefined ? {} : { page: input.page }),
        ...(input.perPage === undefined ? {} : { perPage: input.perPage }),
      }),
    );
  }

  #issue(id: IssueId): IssueDetailView {
    return this.#c.get(issueTokens.getIssue).execute(id);
  }

  #run<T>(op: string, fn: () => T): Outcome<T> {
    return outcome(op, () => {
      if (this.#schemaError !== null) {
        throw this.#schemaError;
      }
      return fn();
    });
  }
}

function toNewIssue(r: NewIssueRequest): NewIssue {
  const { parentId, projectId: project, ...rest } = r;
  return {
    ...rest,
    ...(parentId == null ? {} : { parentId: issueId(parentId, "parent_id") }),
    ...(project === undefined ? {} : { projectId: project === null ? null : projectId(project) }),
  };
}

function toPatch(r: IssuePatchRequest): IssuePatch {
  const { projectId: project, ...rest } = r;
  return {
    ...rest,
    ...(project === undefined ? {} : { projectId: project === null ? null : projectId(project) }),
  };
}
