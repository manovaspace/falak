"use client";

import type { TipPayoutInput } from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";

export const tipKeys = {
  balances: (siteId: string) =>
    [...queryRoots.sales, "tips", "balances", siteId] as const,
};

/** Tip balances of one site (`sales.day_close.read` in that site). Amounts are minor units. */
export function useTipBalances(siteId: string, enabled = true) {
  return useQuery({
    queryKey: tipKeys.balances(siteId),
    queryFn: () => opsApi.getTipBalances(siteId),
    enabled: enabled && siteId !== "",
  });
}

/** Pay tips out of the tip box (`sales.tips.payout`); reloads the site's balances on success. */
export function useCreateTipPayout() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: TipPayoutInput) => opsApi.createTipPayout(input),
    onSuccess: (_payout, input) =>
      client.invalidateQueries({
        queryKey: tipKeys.balances(input.site_id),
      }),
  });
}
