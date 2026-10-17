import { DurableObject } from "cloudflare:workers";
import { commentTokens } from "../comment/tokens";
import { historyTokens } from "../history/tokens";
import type { ChangesetView } from "../history/types";
import { issueTokens } from "../issue/tokens";
import type { IssueDetailView, IssueSummaryView } from "../issue/types";
import { labelTokens } from "../label/tokens";
import { projectTokens } from "../project/tokens";
import type { ProjectView } from "../project/types";
import { parseView } from "../query/domain/parse-view";
import type { Page } from "../query/types";
import { issueId } from "../shared/domain/ids";
import { NotFoundError } from "../shared/domain/not-found-error";
import type { Logger } from "../shared/domain/contracts/logger";
import type { Container } from "../shared/infrastructure/container";
import { currentVersion, migrate } from "../shared/infrastructure/migrations";
import { schema } from "../shared/infrastructure/schema";
import { sharedTokens } from "../shared/tokens";
import type { IssueId } from "../shared/types";
import { requiredString } from "../shared/infrastructure/json-input";
import { buildContainer } from "./container";
import { issuePatch, newIssue, newProject, writeMeta } from "./inputs";
import { outcome } from "./outcome";
import type {
  IssuePatchRequest,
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
  readonly #log: Logger;
  readonly #startError: Error | null;

  // The runtime passes ctx and env only. A test passes rewire to replace a
  // binding, such as the logger, before anything is built from it.
  constructor(ctx: DurableObjectState, env: Env, rewire?: (c: Container) => void) {
    super(ctx, env);
    this.#c = buildContainer(ctx.storage, env.TIME_ZONE);
    rewire?.(this.#c);
    this.#log = this.#c.get(sharedTokens.logger);
    // Synchronous, so it finishes before the first request is served. A failed
    // or too-new schema, or a time zone the runtime does not know, is kept, not
    // thrown: a throw would reset the object on every request, while this
    // fails each one with an internal error.
    let error: Error | null = null;
    try {
      migrate(ctx.storage, this.#c.get(sharedTokens.sql), schema);
      this.#c.get(sharedTokens.zone);
    } catch (err) {
      error = err instanceof Error ? err : new Error(String(err));
      this.#log.critical("workspace could not start", { exception: error });
    }
    this.#startError = error;
  }

  // health reads the version from the database each time, so a database that
  // fails after the object started shows here.
  health(): Outcome<{ schema_version: number }> {
    return this.#run("health", () => ({
      schema_version: currentVersion(this.#c.get(sharedTokens.sql)),
    }));
  }

  addIssue(input: NewIssueRequest, meta: WriteMeta = {}): Outcome<IssueDetailView> {
    return this.#run("add_issue", () => {
      const id = this.#c.get(issueTokens.addIssue).execute(newIssue(input), writeMeta(meta));
      return this.#issue(id);
    });
  }

  getIssue(id: number): Outcome<IssueDetailView> {
    return this.#run("get_issue", () => this.#issue(issueId(id)));
  }

  // The list methods take a view as an object, checked here. A view's JSON
  // text, which can show a repeated key, is read before it is passed in.
  listIssues(view?: unknown): Outcome<Page<IssueSummaryView>> {
    return this.#run("list_issues", () =>
      this.#c.get(issueTokens.listIssues).execute(parseView(view)),
    );
  }

  updateIssue(
    id: number,
    patch: IssuePatchRequest,
    meta: WriteMeta = {},
  ): Outcome<IssueDetailView> {
    return this.#run("update_issue", () => {
      const checked = issueId(id);
      this.#c.get(issueTokens.updateIssue).execute(checked, issuePatch(patch), writeMeta(meta));
      return this.#issue(checked);
    });
  }

  addComment(id: number, body: string, meta: WriteMeta = {}): Outcome<IssueDetailView> {
    return this.#run("add_comment", () => {
      const checked = issueId(id);
      this.#c
        .get(commentTokens.addComment)
        .execute(checked, requiredString(body, "body"), writeMeta(meta));
      return this.#issue(checked);
    });
  }

  addLabel(id: number, name: string, meta: WriteMeta = {}): Outcome<IssueDetailView> {
    return this.#run("add_label", () => {
      const checked = issueId(id);
      this.#c
        .get(labelTokens.addLabel)
        .execute(checked, requiredString(name, "label"), writeMeta(meta));
      return this.#issue(checked);
    });
  }

  removeLabel(id: number, name: string, meta: WriteMeta = {}): Outcome<IssueDetailView> {
    return this.#run("remove_label", () => {
      const checked = issueId(id);
      this.#c
        .get(labelTokens.removeLabel)
        .execute(checked, requiredString(name, "label"), writeMeta(meta));
      return this.#issue(checked);
    });
  }

  listHistory(view?: unknown): Outcome<Page<ChangesetView>> {
    return this.#run("list_history", () =>
      this.#c.get(historyTokens.listHistory).execute(parseView(view)),
    );
  }

  // listIssueHistory is listHistory with issue_id is id added to the view.
  listIssueHistory(id: number, view?: unknown): Outcome<Page<ChangesetView>> {
    return this.#run("list_issue_history", () => {
      const issue = issueId(id);
      const v = parseView(view);
      const filters = [...(v.filters ?? []), { field: "issue_id", operator: "is", value: issue }];
      return this.#c.get(historyTokens.listHistory).execute({ ...v, filters });
    });
  }

  addProject(input: NewProjectRequest, meta: WriteMeta = {}): Outcome<ProjectView> {
    return this.#run("add_project", () => {
      const id = this.#c.get(projectTokens.addProject).execute(newProject(input), writeMeta(meta));
      const view = this.#c.get(projectTokens.reader).get(id);
      if (view === null) {
        throw new NotFoundError(`Project ${id} does not exist.`);
      }
      return view;
    });
  }

  listProjects(view?: unknown): Outcome<Page<ProjectView>> {
    return this.#run("list_projects", () =>
      this.#c.get(projectTokens.listProjects).execute(parseView(view)),
    );
  }

  #issue(id: IssueId): IssueDetailView {
    return this.#c.get(issueTokens.getIssue).execute(id);
  }

  #run<T>(op: string, fn: () => T): Outcome<T> {
    return outcome(
      op,
      () => {
        if (this.#startError !== null) {
          throw this.#startError;
        }
        return fn();
      },
      this.#log,
    );
  }
}
