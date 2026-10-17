import type { View } from "../types";

// listsDeleted reports that a view asks for deleted records only. They are
// listed to be restored or purged, so no other default applies.
export function listsDeleted(view: View): boolean {
  return (view.filters ?? []).some(
    (f) => f.field === "deleted" && f.operator === "is" && f.value === true,
  );
}
