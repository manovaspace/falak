"use client";

import type {
  TipPayoutInput,
  TipSplitPreviewInput,
} from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";

export const tipKeys = {
  balances: (siteId: string) =>
    [...queryRoots.sales, "tips", "balances", siteId] as const,
  payouts: (siteId: string) =>
    [...queryRoots.sales, "tips", "payouts", siteId] as const,
};

/** Tip balances of one site (`sales.day_close.read` in that site). Amounts are minor units. */
export function useTipBalances(siteId: string, enabled = true) {
  return useQuery({
    queryKey: tipKeys.balances(siteId),
    queryFn: () => opsApi.getTipBalances(siteId),
    enabled: enabled && siteId !== "",
  });
}

/** Recent recorded tip payouts for one site, newest first (`sales.tips.payout`). */
export function useTipPayouts(siteId: string, enabled = true) {
  return useQuery({
    queryKey: tipKeys.payouts(siteId),
    queryFn: () => opsApi.listTipPayouts({ siteId, limit: 50 }),
    enabled: enabled && siteId !== "",
  });
}

/** Dry-run preview of a shared tip pool split without posting any payout (`sales.tips.payout`). */
export function usePreviewTipSplit() {
  return useMutation({
    mutationFn: (input: TipSplitPreviewInput) => opsApi.previewTipSplit(input),
  });
}

/** Pay tips out of the tip box (`sales.tips.payout`); reloads the site's balances and payout history on success. */
export function useCreateTipPayout() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: TipPayoutInput) => opsApi.createTipPayout(input),
    onSuccess: (_payout, input) =>
      Promise.all([
        client.invalidateQueries({
          queryKey: tipKeys.balances(input.site_id),
        }),
        client.invalidateQueries({
          queryKey: tipKeys.payouts(input.site_id),
        }),
      ]),
  });
}
