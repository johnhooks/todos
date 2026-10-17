// Exclude Promise-like returns, including unions of synchronous and async values.
export type SyncResult<T> = Extract<T, PromiseLike<unknown>> extends never ? T : never;

export interface Transaction {
  // run applies everything fn writes, or nothing if it throws. fn must be
  // synchronous: work after an await would run outside the transaction. A
  // nested run joins the outer one, and if it throws the outer one rolls back
  // too, even if the error is caught.
  run<T>(fn: () => T & SyncResult<T>): T;

  // afterCommit runs fn once the outermost transaction commits, and drops it
  // if that transaction rolls back. Outside a transaction it runs at once.
  afterCommit(fn: () => void): void;
}
