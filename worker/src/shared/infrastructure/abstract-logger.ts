import type { LogContext, Logger, LogLevel } from "../domain/contracts/logger";

// AbstractLogger gives every level method through log(), as PSR-3's does, so
// an adapter writes only log().
export abstract class AbstractLogger implements Logger {
  abstract log(level: LogLevel, message: string, context?: LogContext): void;

  emergency(message: string, context?: LogContext): void {
    this.log("emergency", message, context);
  }

  alert(message: string, context?: LogContext): void {
    this.log("alert", message, context);
  }

  critical(message: string, context?: LogContext): void {
    this.log("critical", message, context);
  }

  error(message: string, context?: LogContext): void {
    this.log("error", message, context);
  }

  warning(message: string, context?: LogContext): void {
    this.log("warning", message, context);
  }

  notice(message: string, context?: LogContext): void {
    this.log("notice", message, context);
  }

  info(message: string, context?: LogContext): void {
    this.log("info", message, context);
  }

  debug(message: string, context?: LogContext): void {
    this.log("debug", message, context);
  }
}
