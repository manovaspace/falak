"use client";

import type {
  CurrentAccountDirection,
  GetCurrentAccountData,
  ListCurrentAccountsData,
} from "@falak/core/api/generated";
import { useQuery } from "@tanstack/react-query";
import { canReadCurrentAccounts } from "../../../lib/party-rules";
import { opsApi } from "../../../shared/api";
import { useCan } from "../../../shared/capabilities";
import { currentAccountKeys } from "./keys";

export type CurrentAccountDirectionFilter = "all" | CurrentAccountDirection;

export function useCurrentAccounts(
  query: NonNullable<ListCurrentAccountsData["query"]> = {},
) {
  const can = useCan();
  return useQuery({
    queryKey: currentAccountKeys.list(query),
    queryFn: () => opsApi.listCurrentAccounts({ page_size: 100, ...query }),
    enabled: canReadCurrentAccounts(can),
  });
}

export function currentAccountDetailQueryOptions(
  partyId: string,
  query?: GetCurrentAccountData["query"],
) {
  return {
    queryKey: currentAccountKeys.detail(partyId, query),
    queryFn: () => opsApi.getCurrentAccount(partyId, query),
  };
}

export function useCurrentAccountDetail(
  partyId: string,
  query?: GetCurrentAccountData["query"],
  enabled = true,
) {
  const can = useCan();
  return useQuery({
    ...currentAccountDetailQueryOptions(partyId, query),
    enabled: enabled && Boolean(partyId) && canReadCurrentAccounts(can),
  });
}
