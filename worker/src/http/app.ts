import { type Context, Hono } from "hono";
import type { ContentfulStatusCode } from "hono/utils/http-status";
import { readViewJson } from "../query/infrastructure/read-view-json";
import type { Logger } from "../shared/domain/contracts/logger";
import { DomainError } from "../shared/domain/domain-error";
import { InvalidError } from "../shared/domain/invalid-error";
import { errorBody, internalError } from "../workspace/error-body";
import type { ErrorBody, Outcome, WriteMeta } from "../workspace/types";
import {
  type Json,
  allowedKeys,
  nullableId,
  nullableText,
  object,
  pick,
  requiredText,
  text,
} from "../shared/infrastructure/json-input";
import { pathId } from "./input";

const statuses: Record<ErrorBody["code"], ContentfulStatusCode> = {
  invalid: 400,
  not_found: 404,
  conflict: 409,
  internal: 500,
};

type App = Context<{ Bindings: Env }>;

// The one workspace. A fixed name means every request, from any route or
// device, reaches the same object and database.
const workspace = (c: App) => c.env.WORKSPACE.getByName("default");

function respond<T>(c: App, result: Outcome<T>, status: ContentfulStatusCode = 200): Response {
  return result.ok
    ? c.json(result.value, status)
    : c.json({ error: result.error }, statuses[result.error.code]);
}

async function json(c: App, keys: readonly string[], optional = false): Promise<Json> {
  let body: unknown;
  try {
    const raw = await c.req.text();
    if (optional && raw === "") return {};
    body = JSON.parse(raw) as unknown;
  } catch {
    throw new InvalidError("body", "The body must be valid JSON.");
  }
  return allowedKeys(object(body), keys);
}

// Writes through this API record `api` as their entry point, and the body's
// `reason` if it has one.
function meta(body: Json): WriteMeta {
  return { via: "api", reason: nullableText(body, "reason") ?? null };
}

function id(c: App, key = "id"): number {
  return pathId(c.req.param(key), key);
}

// view reads the ?view= parameter strictly, so a repeated key or a key in
// another case is refused before the view reaches the Workspace. No parameter
// is no view. Any other parameter, or view given twice, is refused rather
// than ignored, as a body's unknown keys are.
function view(c: App): unknown {
  const params = c.req.queries();
  for (const [key, values] of Object.entries(params)) {
    if (key !== "view")
      throw new InvalidError(key, `${key} is not a parameter this route takes; give a view.`);
    if (values.length > 1) throw new InvalidError("view", "The view is given more than once.");
  }
  const raw = c.req.query("view");
  return raw === undefined ? undefined : readViewJson(raw);
}

const issueKeys = [
  "title",
  "notes",
  "status",
  "priority",
  "waiting_on",
  "owed_to",
  "due_on",
  "snoozed_until",
  "project_id",
  "reason",
];

function issueFields(body: Json, patch = false) {
  return pick({
    title: text(body, "title"),
    notes: patch && body.notes === null ? "" : text(body, "notes"),
    status: text(body, "status"),
    priority: patch && body.priority === null ? "none" : text(body, "priority"),
    waitingOn: nullableText(body, "waiting_on"),
    owedTo: nullableText(body, "owed_to"),
    dueOn: nullableText(body, "due_on"),
    snoozedUntil: nullableText(body, "snoozed_until"),
    projectId: nullableId(body, "project_id"),
  });
}

// createApp builds the Worker's routes. The logger is passed in, so a test can
// record what the app logs.
export function createApp(log: Logger): Hono<{ Bindings: Env }> {
  const app = new Hono<{ Bindings: Env }>();

  app.get("/healthz", async (c) => {
    const result = await workspace(c).health();
    return result.ok ? c.json({ ok: true, ...result.value }) : respond(c, result);
  });

  app.get("/api/issues", async (c) => respond(c, await workspace(c).listIssues(view(c))));

  app.post("/api/issues", async (c) => {
    const body = await json(c, [...issueKeys, "source", "parent_id"]);
    const input = {
      ...issueFields(body),
      ...pick({ source: text(body, "source"), parentId: nullableId(body, "parent_id") }),
      title: requiredText(body, "title"),
    };
    return respond(c, await workspace(c).addIssue(input, meta(body)), 201);
  });

  app.get("/api/issues/:id", async (c) => respond(c, await workspace(c).getIssue(id(c))));

  app.patch("/api/issues/:id", async (c) => {
    const body = await json(c, issueKeys);
    return respond(c, await workspace(c).updateIssue(id(c), issueFields(body, true), meta(body)));
  });

  app.post("/api/issues/:id/comments", async (c) => {
    const body = await json(c, ["body", "reason"]);
    return respond(
      c,
      await workspace(c).addComment(id(c), requiredText(body, "body"), meta(body)),
      201,
    );
  });

  app.put("/api/issues/:id/labels/:name", async (c) => {
    const body = await json(c, ["reason"], true);
    return respond(c, await workspace(c).addLabel(id(c), c.req.param("name"), meta(body)));
  });

  app.delete("/api/issues/:id/labels/:name", async (c) => {
    const body = await json(c, ["reason"], true);
    return respond(c, await workspace(c).removeLabel(id(c), c.req.param("name"), meta(body)));
  });

  // An issue's history is the history list with the view issue_id is :id.
  // An issue's history is the history list with issue_id is :id added to
  // the view it is given.
  app.get("/api/issues/:id/history", async (c) => {
    const issue = id(c);
    return respond(c, await workspace(c).listIssueHistory(issue, view(c)));
  });

  app.get("/api/projects", async (c) => respond(c, await workspace(c).listProjects(view(c))));

  app.get("/api/history", async (c) => respond(c, await workspace(c).listHistory(view(c))));

  app.post("/api/projects", async (c) => {
    const body = await json(c, ["name", "description", "status", "target_on", "reason"]);
    const input = {
      ...pick({
        description: text(body, "description"),
        status: text(body, "status"),
        targetOn: nullableText(body, "target_on"),
      }),
      name: requiredText(body, "name"),
    };
    return respond(c, await workspace(c).addProject(input, meta(body)), 201);
  });

  // A known path asked with another method.
  const paths = [
    "/healthz",
    "/api/issues",
    "/api/issues/:id",
    "/api/issues/:id/comments",
    "/api/issues/:id/labels/:name",
    "/api/issues/:id/history",
    "/api/projects",
    "/api/history",
  ];
  for (const path of paths) {
    app.all(path, (c) =>
      c.json(
        { error: { code: "invalid", message: `${c.req.method} is not allowed on ${c.req.path}.` } },
        405,
      ),
    );
  }

  app.notFound((c) =>
    c.json({ error: { code: "not_found", message: `Nothing is at ${c.req.path}.` } }, 404),
  );

  app.onError((err, c) => {
    if (err instanceof DomainError) {
      return c.json({ error: errorBody(err) }, statuses[err.code]);
    }
    log.error("request failed", { path: c.req.path, exception: err });
    return c.json({ error: internalError }, 500);
  });

  return app;
}
