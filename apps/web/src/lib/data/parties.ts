"use client";

import type { Party } from "@falak/core/api/generated";
import { useQuery } from "@tanstack/react-query";
import { opsApi } from "../api";

export type PartyOption = {
  id: string;
  displayName: string;
  kind: Party["kind"];
  isActive: boolean;
};

export const partyDirectoryKeys = {
  all: ["parties"] as const,
  options: (includeInactive: boolean) =>
    ["parties", "options", includeInactive] as const,
};

/**
 * Loads organization parties for holder pickers and name resolution. Always
 * gate `enabled` on `permissions.has("parties.read")` so roles without party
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
    enabled: options.enabled ?? true,
  });
  return {
    parties: query.data ?? [],
    isPending: query.isPending,
    isError: query.isError,
    refetch: query.refetch,
  };
}
