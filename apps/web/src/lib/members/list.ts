import type { Member } from "@falak/core/api/generated";
import {
  MEMBER_PAGE_SIZE,
  MEMBER_SEARCH_MAX,
  type MemberFilter,
} from "./access";

/** One server page request. The search is left out when it is empty. */
export type MemberPageQuery = { q?: string; page: number; page_size: number };

export type MemberListPlan =
  | { mode: "page"; query: MemberPageQuery }
  | { mode: "scan"; q: string };

/** Trims a search and caps it at the API's limit, counting characters. */
export function memberSearchText(raw: string): string {
  return Array.from(raw.trim()).slice(0, MEMBER_SEARCH_MAX).join("");
}

/**
 * How the list is fetched. The API filters by search only. Without a tier or
 * status filter it pages the search itself. With one, the caller reads every
 * page of the search and filters and pages the result locally, so the counts
 * and the pages stay right.
 */
export function memberListPlan(input: {
  search: string;
  page: number;
  filter: MemberFilter;
}): MemberListPlan {
  const q = memberSearchText(input.search);
  if (input.filter.tier !== "all" || input.filter.status !== "all") {
    return { mode: "scan", q };
  }
  return {
    mode: "page",
    query: {
      ...(q ? { q } : {}),
      page: Math.max(1, input.page),
      page_size: MEMBER_PAGE_SIZE,
    },
  };
}

/** Members that match the tier and status filters, in the API's order. */
export function filterMembers(
  members: readonly Member[],
  filter: MemberFilter,
): Member[] {
  return members.filter(
    (member) =>
      (filter.tier === "all" || member.tier === filter.tier) &&
      (filter.status === "all" || member.status === filter.status),
  );
}

export type MemberPageSlice = {
  items: Member[];
  page: number;
  pageCount: number;
  total: number;
};

/** One page of a locally held list. The page number is clamped to the last page. */
export function paginateMembers(
  members: readonly Member[],
  page: number,
  pageSize: number = MEMBER_PAGE_SIZE,
): MemberPageSlice {
  const total = members.length;
  const pageCount = Math.max(1, Math.ceil(total / pageSize));
  const current = Math.min(Math.max(1, page), pageCount);
  const start = (current - 1) * pageSize;
  return {
    items: members.slice(start, start + pageSize),
    page: current,
    pageCount,
    total,
  };
}
