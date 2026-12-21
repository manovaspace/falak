"use client";

import type {
  PutPaymentMethodAccountsInput,
  SalesChannelCreateInput,
  SalesChannelUpdateInput,
} from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";
import { salesKeys } from "./keys";

/** Active and inactive sales channels for settings management. */
export function useAllSalesChannels(enabled: boolean) {
  return useQuery({
    queryKey: [...queryRoots.sales, "channels", "all"] as const,
    queryFn: () => opsApi.listSalesChannels(true),
    enabled,
  });
}

/** Active money accounts for mapping payment methods to accounts. */
export function useMoneyAccountOptions(enabled: boolean) {
  return useQuery({
    queryKey: [...queryRoots.sales, "money-accounts"] as const,
    queryFn: async () => {
      const page = await opsApi.listMoneyAccounts({ include_inactive: false });
      return page ?? [];
    },
    enabled,
  });
}

export function useCreateSalesChannel() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: SalesChannelCreateInput) =>
      opsApi.createSalesChannel(body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.sales });
    },
  });
}

export function useUpdateSalesChannel() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { id: string; body: SalesChannelUpdateInput }) =>
      opsApi.updateSalesChannel(input.id, input.body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.sales });
    },
  });
}

export function useSaveSiteMappings() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: {
      siteId: string;
      body: PutPaymentMethodAccountsInput;
    }) => opsApi.replaceSitePaymentMethodAccounts(input.siteId, input.body),
    onSuccess: (saved, variables) => {
      client.setQueryData(salesKeys.mappings(variables.siteId), saved);
      void client.invalidateQueries({
        queryKey: salesKeys.mappings(variables.siteId),
      });
    },
  });
}
