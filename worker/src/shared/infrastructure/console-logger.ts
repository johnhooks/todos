import type { LogContext, LogLevel } from "../domain/contracts/logger";
import { AbstractLogger } from "./abstract-logger";

const write: Record<LogLevel, (entry: object) => void> = {
  emergency: (e) => {
    console.error(e);
  },
  alert: (e) => {
    console.error(e);
  },
  critical: (e) => {
    console.error(e);
  },
  error: (e) => {
    console.error(e);
  },
  warning: (e) => {
    console.warn(e);
  },
  notice: (e) => {
    console.info(e);
  },
  info: (e) => {
    console.info(e);
  },
  debug: (e) => {
    console.debug(e);
  },
};

// ConsoleLogger writes each entry as one object, which Workers Logs indexes
// by field. The context goes under its own key, as Monolog writes it, so no
// context field can overwrite the level or the message. An Error is written
// as its name, message and stack, since an Error object logs as little more
// than its message.
export class ConsoleLogger extends AbstractLogger {
  log(level: LogLevel, message: string, context: LogContext = {}): void {
    const fields = Object.fromEntries(
      Object.entries(context).map(([k, v]) => [k, v instanceof Error ? errorFields(v) : v]),
    );
    write[level](
      Object.keys(fields).length === 0 ? { level, message } : { level, message, context: fields },
    );
  }
}

function errorFields(err: Error): object {
  return { name: err.name, message: err.message, stack: err.stack };
}
