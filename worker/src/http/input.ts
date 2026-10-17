import { InvalidError } from "../shared/domain/invalid-error";

// pathId reads an id from the path: decimal digits only, so 0x10, 1e1, 1.0
// or a padded value is refused rather than read as another id, as Number()
// would.
export function pathId(value: string | undefined, key: string): number {
  if (value === undefined || !/^[1-9][0-9]*$/.test(value) || !Number.isSafeInteger(Number(value))) {
    throw new InvalidError(key, `${key} must be a whole number above 0, in digits.`);
  }
  return Number(value);
}
