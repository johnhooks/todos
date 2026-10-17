import { describe, expect, it } from "vitest";
import { linkTokens } from "../../src/link/tokens";
import { sharedTokens } from "../../src/shared/tokens";
import { buildContainer } from "../../src/workspace/container";
import { inStorage } from "../support/storage";
import { withWorkspace } from "../support/workspace";

describe("health", () => {
  it("reads the schema version from the database each time", async () => {
    await withWorkspace((ws, _log, storage) => {
      expect(ws.health()).toEqual({ ok: true, value: { schema_version: 1 } });
      storage.sql.exec("UPDATE schema_version SET version = 7");
      expect(ws.health()).toEqual({ ok: true, value: { schema_version: 7 } });
    });
  });
});

describe("the TIME_ZONE setting", () => {
  it("is UTC when empty", async () => {
    await inStorage((storage) => {
      expect(buildContainer(storage).get(sharedTokens.zone).name).toBe("UTC");
      expect(buildContainer(storage, "").get(sharedTokens.zone).startOfDay("2026-10-14")).toBe(
        "2026-10-14T00:00:00Z",
      );
    });
  });

  it("names the zone the Workspace uses", async () => {
    await inStorage((storage) => {
      expect(buildContainer(storage, "America/Chicago").get(sharedTokens.zone).name).toBe(
        "America/Chicago",
      );
    });
  });

  it("fails every request, its cause logged, when the runtime does not know it", async () => {
    await withWorkspace(
      (ws, log) => {
        expect(ws.health()).toEqual({
          ok: false,
          error: { code: "internal", message: "Something went wrong; details are in the log." },
        });
        expect(log.entries[0]).toMatchObject({
          level: "critical",
          message: "workspace could not start",
        });
        expect(log.entries[0]?.context.exception).toBeInstanceOf(RangeError);
      },
      { timeZone: "Mars/Olympus_Mons" },
    );
  });
});

describe("the HOME setting", () => {
  it("is unset when empty, and names the home directory otherwise", async () => {
    await inStorage((storage) => {
      expect(buildContainer(storage).get(linkTokens.home)).toBeNull();
      expect(buildContainer(storage, "", "").get(linkTokens.home)).toBeNull();
      expect(buildContainer(storage, "", "/Users/sam").get(linkTokens.home)).toBe("/Users/sam");
    });
  });

  it("fails every request, its cause logged, when it is a relative path", async () => {
    await withWorkspace(
      (ws, log) => {
        expect(ws.health()).toMatchObject({ ok: false, error: { code: "internal" } });
        expect(log.entries[0]).toMatchObject({
          level: "critical",
          message: "workspace could not start",
        });
        expect(String(log.entries[0]?.context.exception)).toMatch(/HOME must be an absolute path/);
      },
      { home: "Users/sam" },
    );
  });
});
