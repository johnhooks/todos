import type { AppliedView, Page } from "../types";

// pageOf builds a list's result. Pages count 1 or more when anything matched,
// and 0 when nothing did.
export function pageOf<T>(items: readonly T[], applied: AppliedView, total: number): Page<T> {
  const perPage = applied.view.perPage ?? 0;
  const pages = total === 0 ? 0 : perPage === 0 ? 1 : Math.ceil(total / perPage);
  return {
    items,
    total,
    page: applied.view.page,
    per_page: perPage,
    total_pages: pages,
    view: applied.view,
  };
}
