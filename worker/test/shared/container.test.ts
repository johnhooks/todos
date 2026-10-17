import { describe, expect, it } from "vitest";
import { Container } from "../../src/shared/infrastructure/container";
import { Token } from "../../src/shared/infrastructure/token";

describe("Container", () => {
  it("shares a singleton and builds a binding each time", () => {
    const shared = new Token<object>("shared");
    const fresh = new Token<object>("fresh");
    const c = new Container().singleton(shared, () => ({})).bind(fresh, () => ({}));
    expect(c.get(shared)).toBe(c.get(shared));
    expect(c.get(fresh)).not.toBe(c.get(fresh));
  });

  it("names what is missing or circular", () => {
    const a = new Token<number>("a");
    const b = new Token<number>("b");
    const missing = new Token<number>("missing");
    const c = new Container().singleton(a, (c) => c.get(b)).singleton(b, (c) => c.get(a));
    expect(() => c.get(missing)).toThrow("nothing is bound to missing");
    expect(() => c.get(a)).toThrow("a depends on itself");
  });
});
