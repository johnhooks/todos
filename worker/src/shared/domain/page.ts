import type { Page, Paging } from "../types";
import { InvalidError } from "./invalid-error";

export function paging(page = 1, perPage = 0): Paging {
  if (!Number.isSafeInteger(page) || page < 0) {
    throw new InvalidError("page", "Page must be a whole number, 0 or more.");
  }
  if (!Number.isSafeInteger(perPage) || perPage < 0) {
    throw new InvalidError("perPage", "perPage must be a whole number, 0 or more.");
  }
  return { page: Math.max(page, 1), perPage };
}

export function pageOf<T>(items: readonly T[], p: Paging, total: number): Page<T> {
  const totalPages = p.perPage === 0 ? (total > 0 ? 1 : 0) : Math.ceil(total / p.perPage);
  return { items, page: p.page, per_page: p.perPage, total, total_pages: totalPages };
}

// Check the page against the count before multiplying: individually valid
// page sizes and page numbers can otherwise produce an unsafe SQL offset.
export function pageOffset(p: Paging, total: number): number | null {
  const pages = p.perPage === 0 ? 1 : Math.ceil(total / p.perPage);
  if (p.page > pages) return null;
  const offset = (p.page - 1) * p.perPage;
  return Number.isSafeInteger(offset) ? offset : null;
}
