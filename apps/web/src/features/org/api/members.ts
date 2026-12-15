"use client";

import type {
  HandoverOffboardingRequest,
  Member,
  MemberInvite,
  MemberInviteCreated,
  MemberInviteInput,
  MemberTierInput,
  OffboardingChecklist,
} from "@falak/core/api/generated";
import {
  keepPreviousData,
  type QueryClient,
  queryOptions,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import {
  MEMBER_SCAN_PAGE_SIZE,
  type MemberPageQuery,
} from "../../../lib/members";
import { opsApi } from "../../../shared/api";
import { memberKeys } from "./keys";
import { fetchAllMembers } from "./members.fetchers";

/** Every member change can move counts, rows and the caller's own tier. */
function invalidateMembers(client: QueryClient) {
  return client.invalidateQueries({ queryKey: memberKeys.all });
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

export function memberOffboardingQueryOptions(subject: string) {
  return queryOptions({
    queryKey: memberKeys.offboarding(subject),
    queryFn: () => opsApi.getMemberOffboarding(subject),
  });
}

export function useMemberOffboarding(
  subject: string | null,
  initialData?: OffboardingChecklist,
) {
  return useQuery({
    ...memberOffboardingQueryOptions(subject ?? ""),
    enabled: Boolean(subject),
    initialData,
  });
}

export function useHandoverMemberOffboarding(subject: string) {
  const client = useQueryClient();
  return useMutation<OffboardingChecklist, unknown, HandoverOffboardingRequest>(
    {
      mutationFn: (input) => opsApi.handoverMemberOffboarding(subject, input),
      onSuccess: (updated) => {
        client.setQueryData(memberKeys.offboarding(subject), updated);
      },
    },
  );
}
