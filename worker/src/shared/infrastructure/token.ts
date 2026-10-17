// Token names a binding and carries its type, so Container.get() is typed
// without reflection, which TypeScript does not keep at runtime.
export class Token<T> {
  declare readonly type: T;
  readonly name: string;

  constructor(name: string) {
    this.name = name;
  }
}
