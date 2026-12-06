"use client";

import type {
  Member,
  MemberInvite,
  MemberInviteCreated,
  MemberInviteInput,
  MemberTierInput,
} from "@falak/core/api/generated";
import {
  keepPreviousData,
  type QueryClient,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { opsApi } from "../../shared/api";
import { queryRoots } from "../../shared/query-keys";
import { MEMBER_SCAN_PAGE_SIZE, type MemberPageQuery } from "../members";

/** Upper bound on pages read by one scan, so a wrong total cannot loop forever. */
const MEMBER_SCAN_MAX_PAGES = 50;

export const memberKeys = {
  all: queryRoots.members,
  page: (query: MemberPageQuery | null) =>
    query
      ? ([
          ...queryRoots.members,
          "page",
          query.q ?? "",
          query.page,
          query.page_size,
        ] as const)
      : ([...queryRoots.members, "page", "idle"] as const),
  scan: (q: string | null) =>
    q === null
      ? ([...queryRoots.members, "scan", "idle"] as const)
      : ([...queryRoots.members, "scan", q] as const),
  self: (subject: string) => [...queryRoots.members, "self", subject] as const,
  invites: [...queryRoots.members, "invites"] as const,
};

/** Every member change can move counts, rows and the caller's own tier. */
function invalidateMembers(client: QueryClient) {
  return client.invalidateQueries({ queryKey: memberKeys.all });
}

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

/** One server page of the search. Pass null to stay idle. */
export function useMemberPage(query: MemberPageQuery | null) {
  return useQuery({
    queryKey: memberKeys.page(query),
    queryFn: () => opsApi.listMembers(query ?? undefined),
    enabled: query !== null,
    placeholderData: keepPreviousData,
  });
}

/** Every member of the search, for a list that filters or pages locally. Pass null to stay idle. */
export function useMemberScan(q: string | null) {
  return useQuery({
    queryKey: memberKeys.scan(q),
    queryFn: () => fetchAllMembers(q ?? ""),
    enabled: q !== null,
  });
}

/**
 * The signed-in account's own row, found by its subject. It carries the tier
 * that decides what the screen offers. Null when the account is not listed.
 */
export function useSelfMember(subject: string | null) {
  return useQuery({
    queryKey: memberKeys.self(subject ?? ""),
    queryFn: async (): Promise<Member | null> => {
      const result = await opsApi.listMembers({
        q: subject ?? "",
        page: 1,
        page_size: MEMBER_SCAN_PAGE_SIZE,
      });
      return result.items.find((item) => item.subject === subject) ?? null;
    },
    enabled: Boolean(subject),
  });
}

export function useMemberInvites(enabled: boolean) {
  return useQuery({
    queryKey: memberKeys.invites,
    queryFn: () => opsApi.listMemberInvites(),
    enabled,
  });
}

/** Creates an invite. The response carries the token, which callers show once and never store. */
export function useCreateMemberInvite() {
  const client = useQueryClient();
  return useMutation<MemberInviteCreated, unknown, MemberInviteInput>({
    mutationFn: (input) => opsApi.createMemberInvite(input),
    onSuccess: () => client.invalidateQueries({ queryKey: memberKeys.invites }),
  });
}

export function useRevokeMemberInvite() {
  const client = useQueryClient();
  return useMutation<unknown, unknown, MemberInvite["id"]>({
    mutationFn: (id) => opsApi.revokeMemberInvite(id),
    onSuccess: () => client.invalidateQueries({ queryKey: memberKeys.invites }),
  });
}

export function useSetMemberTier() {
  const client = useQueryClient();
  return useMutation<
    unknown,
    unknown,
    { subject: string; tier: MemberTierInput["tier"] }
  >({
    mutationFn: ({ subject, tier }) => opsApi.setMemberTier(subject, { tier }),
    onSuccess: () => invalidateMembers(client),
  });
}

export function useReactivateMember() {
  const client = useQueryClient();
  return useMutation<unknown, unknown, string>({
    mutationFn: (subject) => opsApi.reactivateMember(subject),
    onSuccess: () => invalidateMembers(client),
  });
}

export function useSuspendMember() {
  const client = useQueryClient();
  return useMutation<unknown, unknown, string>({
    mutationFn: (subject) => opsApi.suspendMember(subject),
    onSuccess: () => invalidateMembers(client),
  });
}

export function useRemoveMember() {
  const client = useQueryClient();
  return useMutation<unknown, unknown, string>({
    mutationFn: (subject) => opsApi.removeMember(subject),
    onSuccess: () => invalidateMembers(client),
  });
}
