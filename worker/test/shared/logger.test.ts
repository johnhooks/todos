import { afterEach, describe, expect, it, vi } from "vitest";
import type { LogLevel } from "../../src/shared/domain/contracts/logger";
import { ConsoleLogger } from "../../src/shared/infrastructure/console-logger";
import { RecordingLogger } from "../support/recording-logger";

afterEach(() => {
  vi.restoreAllMocks();
});

describe("the level methods", () => {
  it("each log at their own level", () => {
    const log = new RecordingLogger();
    const levels: LogLevel[] = [
      "emergency",
      "alert",
      "critical",
      "error",
      "warning",
      "notice",
      "info",
      "debug",
    ];
    for (const level of levels) log[level](`at ${level}`, { n: 1 });
    expect(log.entries.map((e) => e.level)).toEqual(levels);
    expect(log.entries[0]).toEqual({
      level: "emergency",
      message: "at emergency",
      context: { n: 1 },
    });
  });
});

describe("ConsoleLogger", () => {
  // Spying on the console is this adapter's own test; everything else
  // records through RecordingLogger.
  it("writes one object per entry, to the console method for its level", () => {
    const error = vi.spyOn(console, "error").mockImplementation(() => undefined);
    const warn = vi.spyOn(console, "warn").mockImplementation(() => undefined);
    const info = vi.spyOn(console, "info").mockImplementation(() => undefined);
    const debug = vi.spyOn(console, "debug").mockImplementation(() => undefined);
    const log = new ConsoleLogger();
    log.critical("broken", { op: "x" });
    log.warning("odd");
    log.notice("note");
    log.debug("detail");
    expect(error).toHaveBeenCalledWith({
      level: "critical",
      message: "broken",
      context: { op: "x" },
    });
    expect(warn).toHaveBeenCalledWith({ level: "warning", message: "odd" });
    expect(info).toHaveBeenCalledWith({ level: "notice", message: "note" });
    expect(debug).toHaveBeenCalledWith({ level: "debug", message: "detail" });
  });

  it("writes an exception as its name, message and stack", () => {
    const error = vi.spyOn(console, "error").mockImplementation(() => undefined);
    const cause = new RangeError("out of range");
    new ConsoleLogger().error("failed", { exception: cause });
    expect(error).toHaveBeenCalledWith({
      level: "error",
      message: "failed",
      context: { exception: { name: "RangeError", message: "out of range", stack: cause.stack } },
    });
  });

  it("keeps the level and message whatever the context holds", () => {
    const error = vi.spyOn(console, "error").mockImplementation(() => undefined);
    new ConsoleLogger().error("failed", { level: "debug", message: "something else" });
    expect(error).toHaveBeenCalledWith({
      level: "error",
      message: "failed",
      context: { level: "debug", message: "something else" },
    });
  });
});
