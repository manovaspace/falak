import type { Member } from "@falak/core/api/generated";
import { MEMBER_SCAN_PAGE_SIZE } from "../../../lib/members";
import { opsApi } from "../../../shared/api";

/** Upper bound on pages read by one scan, so a wrong total cannot loop forever. */
const MEMBER_SCAN_MAX_PAGES = 50;

/** Every member of one search, read page by page in the API's order. */
export async function fetchAllMembers(q: string): Promise<Member[]> {
  const members: Member[] = [];
  for (let page = 1; page <= MEMBER_SCAN_MAX_PAGES; page += 1) {
    const result = await opsApi.listMembers({
      ...(q ? { q } : {}),
      page,
      page_size: MEMBER_SCAN_PAGE_SIZE,
    });
    members.push(...result.items);
    if (result.items.length === 0 || members.length >= result.total) break;
  }
  return members;
}
