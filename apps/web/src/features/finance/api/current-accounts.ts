"use client";

import type {
  CurrentAccountDirection,
  GetCurrentAccountData,
  ListCurrentAccountsData,
} from "@falak/core/api/generated";
import { useQuery } from "@tanstack/react-query";
import { usePermissions } from "../../../lib/auth";
import { canReadCurrentAccounts } from "../../../lib/party-rules";
import { opsApi } from "../../../shared/api";
import { currentAccountKeys } from "./keys";

export type CurrentAccountDirectionFilter = "all" | CurrentAccountDirection;

export function useCurrentAccounts(
  query: NonNullable<ListCurrentAccountsData["query"]> = {},
) {
  const permissions = usePermissions();
  return useQuery({
    queryKey: currentAccountKeys.list(query),
    queryFn: () => opsApi.listCurrentAccounts({ page_size: 100, ...query }),
    enabled: canReadCurrentAccounts(permissions),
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
  const permissions = usePermissions();
  return useQuery({
    ...currentAccountDetailQueryOptions(partyId, query),
    enabled: enabled && Boolean(partyId) && canReadCurrentAccounts(permissions),
  });
}
