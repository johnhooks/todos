import type { LogContext, LogLevel } from "../../src/shared/domain/contracts/logger";
import { AbstractLogger } from "../../src/shared/infrastructure/abstract-logger";

export interface Entry {
  level: LogLevel;
  message: string;
  context: LogContext;
}

// RecordingLogger keeps what is logged, so a test can assert it and the test
// output stays quiet.
export class RecordingLogger extends AbstractLogger {
  readonly entries: Entry[] = [];

  log(level: LogLevel, message: string, context: LogContext = {}): void {
    this.entries.push({ level, message, context });
  }
}
