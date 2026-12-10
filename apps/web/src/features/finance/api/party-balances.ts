"use client";

import type {
  ListPartyBalancesResponse,
  PartyBalance,
} from "@falak/core/api/generated";
import { useQuery } from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { useCan } from "../../../shared/capabilities";
import { queryRoots } from "../../../shared/query-keys";

export const partyBalanceKeys = {
  all: [...queryRoots.financeReports, "party-balances"] as const,
};

export function usePartyBalances(enabled = true) {
  const can = useCan();
  const allowed =
    can("finance.entries.read") || can("finance.entries.read.own");
  return useQuery<ListPartyBalancesResponse>({
    queryKey: partyBalanceKeys.all,
    queryFn: () => opsApi.listPartyBalances(),
    enabled: enabled && allowed,
  });
}

export function findPartyBalance(
  items: readonly PartyBalance[] | undefined,
  partyId: string | null | undefined,
): PartyBalance | undefined {
  if (!items || !partyId) return undefined;
  return items.find((item) => item.counterparty_party_id === partyId);
}
