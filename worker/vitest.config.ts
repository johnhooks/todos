import { cloudflareTest } from "@cloudflare/vitest-pool-workers";
import { defineConfig } from "vitest/config";

// Tests run in workerd with the bindings from wrangler.jsonc, so Durable Object
// storage is real SQLite, isolated per test file.
export default defineConfig({
  plugins: [cloudflareTest({ wrangler: { configPath: "./wrangler.jsonc" } })],
  test: {
    // Istanbul instruments the source; V8's own coverage needs Node's
    // inspector, which workerd does not have.
    coverage: { provider: "istanbul", include: ["src/**"], reporter: ["text"] },
  },
});
