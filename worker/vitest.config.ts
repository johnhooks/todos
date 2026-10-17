import { cloudflareTest } from "@cloudflare/vitest-pool-workers";
import { defineConfig } from "vitest/config";

// Tests run in workerd with the bindings from wrangler.jsonc, so Durable Object
// storage is real SQLite. TIME_ZONE is a zone away from UTC, so days that
// slipped back to UTC would show.
export default defineConfig({
  plugins: [
    cloudflareTest({
      wrangler: { configPath: "./wrangler.jsonc" },
      miniflare: { bindings: { TIME_ZONE: "America/Chicago" } },
    }),
  ],
  test: {
    // Istanbul instruments the source; V8's own coverage needs Node's
    // inspector, which workerd does not have.
    coverage: { provider: "istanbul", include: ["src/**"], reporter: ["text"] },
  },
});
