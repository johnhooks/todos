import type { HomeDir } from "../types";

// homeDir reads the HOME setting: empty is unset. A relative path could not
// make a ~/ path absolute, so it throws, failing the Workspace's start as an
// unknown time zone does.
export function homeDir(value: string): HomeDir {
  if (value === "") return null;
  if (!value.startsWith("/")) {
    throw new RangeError(`HOME must be an absolute path, not ${JSON.stringify(value)}.`);
  }
  return value;
}
