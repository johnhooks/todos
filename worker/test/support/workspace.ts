import { runInDurableObject } from "cloudflare:test";
import { env } from "cloudflare:workers";
import { sharedTokens } from "../../src/shared/tokens";
import { Workspace } from "../../src/workspace/workspace";
import { RecordingLogger } from "./recording-logger";

// withWorkspace builds a Workspace on a Durable Object's storage, as the
// runtime would, but with the given settings and a recording logger. setUp
// runs on the storage first, before the Workspace starts.
export function withWorkspace<T>(
  fn: (ws: Workspace, log: RecordingLogger, storage: DurableObjectStorage) => T | Promise<T>,
  options: {
    timeZone?: string;
    home?: string;
    setUp?: (storage: DurableObjectStorage) => void;
  } = {},
): Promise<T> {
  const stub = env.WORKSPACE.getByName(`workspace-${crypto.randomUUID()}`);
  return runInDurableObject(stub, (_instance, state) => {
    options.setUp?.(state.storage);
    const log = new RecordingLogger();
    const ws = new Workspace(
      state,
      { ...env, TIME_ZONE: options.timeZone ?? env.TIME_ZONE, HOME: options.home ?? env.HOME },
      (c) => {
        c.singleton(sharedTokens.logger, () => log);
      },
    );
    return fn(ws, log, state.storage);
  });
}
