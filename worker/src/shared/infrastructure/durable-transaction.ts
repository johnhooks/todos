import type { SyncResult, Transaction } from "../domain/contracts/transaction";

// DurableTransaction holds per-object state, its depth and after-commit queue,
// so every collaborator must share one instance: register it as a singleton.
// A second instance would see depth 0 and run after-commit work before the
// commit, or after a rollback.
export class DurableTransaction implements Transaction {
  readonly #storage: DurableObjectStorage;
  #depth = 0;
  #queue: (() => void)[] = [];
  #innerFailed = false;

  constructor(storage: DurableObjectStorage) {
    this.#storage = storage;
  }

  run<T>(fn: () => T & SyncResult<T>): T {
    return this.#depth === 0 ? this.#outer(fn) : this.#inner(fn);
  }

  afterCommit(fn: () => void): void {
    if (this.#depth === 0) {
      fn();
      return;
    }
    this.#queue.push(fn);
  }

  #outer<T>(fn: () => T): T {
    this.#depth = 1;
    this.#innerFailed = false;
    let result: T;
    try {
      result = this.#storage.transactionSync(() => {
        const value = synchronous(fn);
        // Durable Objects have no savepoints, so an inner run's writes cannot
        // be undone on their own. Committing after one failed would keep half
        // of it; the whole transaction goes instead, even if the error was
        // caught.
        if (this.#innerFailed) {
          throw new Error("a nested transaction failed, so the whole transaction was rolled back");
        }
        return value;
      });
    } catch (err) {
      this.#queue = [];
      throw err;
    } finally {
      this.#depth = 0;
    }
    for (const callback of this.#queue.splice(0)) {
      callback();
    }
    return result;
  }

  // A nested run joins the outer transaction.
  #inner<T>(fn: () => T): T {
    const mark = this.#queue.length;
    this.#depth++;
    try {
      return synchronous(fn);
    } catch (err) {
      this.#innerFailed = true;
      this.#queue.splice(mark);
      throw err;
    } finally {
      this.#depth--;
    }
  }
}

// Runtime fallback for untyped callers: roll back work before the first await.
// This cannot cancel an async continuation. The run signature rejects Promise-like
// returns at compile time so typed callers cannot start one in the first place.
function synchronous<T>(fn: () => T): T {
  const result = fn();
  if (result instanceof Promise) {
    throw new Error("transaction callbacks must be synchronous");
  }
  return result;
}
