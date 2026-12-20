"use client";

import type { ReconcileMoneyAccountInput } from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";
import {
  type AccountReconciliation,
  reconciliationFromApi,
} from "../model/money-account-reconcile";
import { moneyAccountKeys } from "./keys";

/** Shared query options for one money account's reconciliation history (newest first, first page). */
export function moneyAccountReconciliationsQueryOptions(id: string) {
  return {
    queryKey: moneyAccountKeys.reconciliations(id),
    queryFn: async (): Promise<AccountReconciliation[]> => {
      const page = await opsApi.listMoneyAccountReconciliations(id, {
        page_size: 20,
      });
      return page.items.map(reconciliationFromApi);
    },
  };
}

/** Reconciliation history of one money account, newest first (first page). */
export function useMoneyAccountReconciliations(id: string, enabled = true) {
  return useQuery({
    ...moneyAccountReconciliationsQueryOptions(id),
    enabled: enabled && id !== "",
  });
}

/** Records a reconciliation; the server stamps the current time and, on a difference, posts the adjustment. */
export function useReconcileMoneyAccount() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (input: {
      id: string;
      body: ReconcileMoneyAccountInput;
    }) =>
      reconciliationFromApi(
        await opsApi.reconcileMoneyAccount(input.id, input.body),
      ),
    onSuccess: (_row, input) => {
      void client.invalidateQueries({ queryKey: moneyAccountKeys.all });
      void client.invalidateQueries({ queryKey: queryRoots.financeAccounts });
      void client.invalidateQueries({
        queryKey: moneyAccountKeys.reconciliations(input.id),
      });
    },
  });
}
