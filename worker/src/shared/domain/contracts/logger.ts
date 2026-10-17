// The levels of RFC 5424, as PSR-3 names them, most severe first.
export type LogLevel =
  "emergency" | "alert" | "critical" | "error" | "warning" | "notice" | "info" | "debug";

// Context is the entry's structured fields. By PSR-3's convention an error
// goes under `exception`.
export type LogContext = Readonly<Record<string, unknown>>;

// Logger is modelled on PSR-3: a method per level and log() for any level. A
// message is a fixed string and what varies goes in the context, so the
// fields can be searched; messages are not interpolated.
export interface Logger {
  emergency(message: string, context?: LogContext): void;
  alert(message: string, context?: LogContext): void;
  critical(message: string, context?: LogContext): void;
  error(message: string, context?: LogContext): void;
  warning(message: string, context?: LogContext): void;
  notice(message: string, context?: LogContext): void;
  info(message: string, context?: LogContext): void;
  debug(message: string, context?: LogContext): void;
  log(level: LogLevel, message: string, context?: LogContext): void;
}
