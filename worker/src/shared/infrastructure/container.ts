import type { Token } from "./token";

type Factory<T> = (c: Container) => T;

interface Binding {
  factory: Factory<unknown>;
  shared: boolean;
}

// Container is wired by hand, one provider per feature. singleton() shares
// one instance; bind() builds a new one on every get().
export class Container {
  readonly #bindings = new Map<Token<unknown>, Binding>();
  readonly #instances = new Map<Token<unknown>, unknown>();
  readonly #resolving = new Set<Token<unknown>>();

  singleton<T>(token: Token<T>, factory: Factory<T>): this {
    this.#bindings.set(token, { factory, shared: true });
    return this;
  }

  bind<T>(token: Token<T>, factory: Factory<T>): this {
    this.#bindings.set(token, { factory, shared: false });
    return this;
  }

  get<T>(token: Token<T>): T {
    if (this.#instances.has(token)) {
      return this.#instances.get(token) as T;
    }
    const binding = this.#bindings.get(token);
    if (binding === undefined) {
      throw new Error(`nothing is bound to ${token.name}`);
    }
    if (this.#resolving.has(token)) {
      throw new Error(`${token.name} depends on itself`);
    }
    this.#resolving.add(token);
    try {
      const instance = binding.factory(this) as T;
      if (binding.shared) {
        this.#instances.set(token, instance);
      }
      return instance;
    } finally {
      this.#resolving.delete(token);
    }
  }
}
