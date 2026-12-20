"use client";

import type {
  CreatePartyInput,
  ListPartiesData,
  LookupPartiesData,
  Party,
  PartyKind,
  PartyPaymentDetailInput,
  PartyRole,
  PartyRoleInput,
  UpdatePartyInput,
} from "@falak/core/api/generated";
import {
  keepPreviousData,
  type QueryClient,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { useCan } from "../../../shared/capabilities";
import { partyDirectoryKeys } from "./keys";

export type PartyOption = {
  id: string;
  displayName: string;
  kind: Party["kind"];
  isActive: boolean;
};

function invalidatePartyQueries(client: QueryClient, partyId?: string) {
  void client.invalidateQueries({ queryKey: partyDirectoryKeys.all });
  if (partyId) {
    void client.invalidateQueries({
      queryKey: partyDirectoryKeys.detail(partyId),
    });
  }
}

/**
 * Loads organization parties for holder pickers and name resolution. Always
 * gate `enabled` on `can("parties.read")` so roles without party
 * read (e.g. accountant) never trigger 403s.
 */
export function usePartyOptions(
  options: { includeInactive?: boolean; enabled?: boolean } = {},
) {
  const includeInactive = options.includeInactive ?? true;
  const query = useQuery({
    queryKey: partyDirectoryKeys.options(includeInactive),
    queryFn: async () => {
      const page = await opsApi.listParties({
        include_inactive: includeInactive,
        page_size: 100,
      });
      return (page.items ?? []).map(
        (party): PartyOption => ({
          id: party.id,
          displayName: party.display_name,
          kind: party.kind,
          isActive: party.is_active,
        }),
      );
    },
    staleTime: 5 * 60_000,
    enabled: options.enabled ?? true,
  });
  return {
    parties: query.data ?? [],
    isPending: query.isPending,
    isError: query.isError,
    refetch: query.refetch,
  };
}

/**
 * Looks up active organization party names via `GET /parties/lookup`, gated by
 * `can("parties.names.read") || can("parties.read")` so pickers work for
 * roles like accountant without triggering 403s on the full directory.
 */
export function usePartyLookup(
  options: {
    q?: string;
    type?: PartyKind;
    role?: PartyRole;
    limit?: number;
    enabled?: boolean;
  } = {},
) {
  const can = useCan();
  const canLookup = can("parties.names.read") || can("parties.read");
  const queryParams: NonNullable<LookupPartiesData["query"]> = {
    ...(options.q ? { q: options.q } : {}),
    ...(options.type ? { type: options.type } : {}),
    ...(options.role ? { role: options.role } : {}),
    limit: options.limit ?? 50,
  };
  const query = useQuery({
    queryKey: partyDirectoryKeys.lookup(queryParams),
    queryFn: async () => {
      const page = await opsApi.lookupParties(queryParams);
      return (page.items ?? []).map(
        (party): PartyOption => ({
          id: party.id,
          displayName: party.name,
          kind: party.type,
          isActive: party.status === "active",
        }),
      );
    },
    staleTime: 5 * 60_000,
    enabled: canLookup && (options.enabled ?? true),
  });
  return {
    parties: query.data ?? [],
    isPending: query.isPending,
    isError: query.isError,
    refetch: query.refetch,
  };
}

export function usePartiesDirectory(
  query: NonNullable<ListPartiesData["query"]>,
  enabled = true,
) {
  return useQuery({
    queryKey: partyDirectoryKeys.list(query),
    queryFn: () => opsApi.listParties({ page_size: 100, ...query }),
    placeholderData: keepPreviousData,
    enabled,
  });
}

export function partyDetailQueryOptions(id: string) {
  return {
    queryKey: partyDirectoryKeys.detail(id),
    queryFn: () => opsApi.getParty(id),
  };
}

export function usePartyDetail(id: string, enabled = true) {
  return useQuery({
    ...partyDetailQueryOptions(id),
    enabled: enabled && id !== "",
  });
}

export function useCreateParty() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: CreatePartyInput) => opsApi.createParty(input),
    onSuccess: (created) => invalidatePartyQueries(client, created.id),
  });
}

export function useUpdateParty() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, input }: { id: string; input: UpdatePartyInput }) =>
      opsApi.updateParty(id, input),
    onSuccess: (updated) => invalidatePartyQueries(client, updated.id),
  });
}

export function useLinkPartyMember() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, subject }: { id: string; subject: string }) =>
      opsApi.linkPartyMember(id, { subject }),
    onSuccess: (updated) => invalidatePartyQueries(client, updated.id),
  });
}

export function useAddPartyRole() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, input }: { id: string; input: PartyRoleInput }) =>
      opsApi.addPartyRole(id, input),
    onSuccess: (_res, vars) => invalidatePartyQueries(client, vars.id),
  });
}

export function useRemovePartyRole() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, role }: { id: string; role: PartyRole }) =>
      opsApi.removePartyRole(id, role),
    onSuccess: (_res, vars) => invalidatePartyQueries(client, vars.id),
  });
}

export function usePartyPaymentDetails(
  id: string,
  includeInactive = true,
  enabled = true,
) {
  return useQuery({
    queryKey: partyDirectoryKeys.paymentDetails(id, includeInactive),
    queryFn: () => opsApi.listPartyPaymentDetails(id, includeInactive),
    enabled: enabled && id !== "",
  });
}

export function useAddPartyPaymentDetail() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({
      id,
      input,
    }: {
      id: string;
      input: PartyPaymentDetailInput;
    }) => opsApi.addPartyPaymentDetail(id, input),
    onSuccess: (_res, vars) => invalidatePartyQueries(client, vars.id),
  });
}

export function useReplacePartyPaymentDetail() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({
      partyId,
      detailId,
      input,
    }: {
      partyId: string;
      detailId: string;
      input: PartyPaymentDetailInput;
    }) => opsApi.replacePartyPaymentDetail(partyId, detailId, input),
    onSuccess: (_res, vars) => invalidatePartyQueries(client, vars.partyId),
  });
}

export function useDeactivatePartyPaymentDetail() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({
      partyId,
      detailId,
    }: {
      partyId: string;
      detailId: string;
    }) => opsApi.deactivatePartyPaymentDetail(partyId, detailId),
    onSuccess: (_res, vars) => invalidatePartyQueries(client, vars.partyId),
  });
}
