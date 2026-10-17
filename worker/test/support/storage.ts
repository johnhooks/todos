import { runInDurableObject } from "cloudflare:test";
import { env } from "cloudflare:workers";

let counter = 0;

// inStorage runs fn inside a Durable Object of its own, migrated by its
// constructor, so each call starts from an empty list.
export function inStorage<T>(fn: (storage: DurableObjectStorage) => T): Promise<T> {
  const stub = env.WORKSPACE.getByName(`test-${String(++counter)}-${crypto.randomUUID()}`);
  return runInDurableObject(stub, (_instance, state) => fn(state.storage));
}
