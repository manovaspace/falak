"use client";

import type {
  CurrentAccountDirection,
  GetCurrentAccountData,
  ListCurrentAccountsData,
} from "@falak/core/api/generated";
import { useQuery } from "@tanstack/react-query";
import { opsApi } from "../../shared/api";
import { queryRoots } from "../../shared/query-keys";
import { usePermissions } from "../auth";
import { canReadCurrentAccounts } from "../party-rules";

export type CurrentAccountDirectionFilter = "all" | CurrentAccountDirection;

export const currentAccountKeys = {
  all: queryRoots.currentAccounts,
  list: (query: NonNullable<ListCurrentAccountsData["query"]>) =>
    [...queryRoots.currentAccounts, "list", query] as const,
  detail: (partyId: string, query?: GetCurrentAccountData["query"]) =>
    [...queryRoots.currentAccounts, "detail", partyId, query ?? {}] as const,
};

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
