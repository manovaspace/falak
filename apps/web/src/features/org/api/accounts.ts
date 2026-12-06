"use client";

import {
  type QueryClient,
  useMutation,
  useQueryClient,
} from "@tanstack/react-query";
import { inventoryKeys } from "../../../lib/data/inventory";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";
import { accountKeys, memberKeys } from "./keys";

/** Mutation options shared by the hook and its test. */
export function accountNameMutationOptions(client: QueryClient) {
  return {
    mutationFn: ({ subject, name }: { subject: string; name: string }) =>
      opsApi.updateAccountDisplayName(subject, name),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: accountKeys.all });
      void client.invalidateQueries({ queryKey: memberKeys.all });
      void client.invalidateQueries({ queryKey: queryRoots.expenses });
      void client.invalidateQueries({ queryKey: inventoryKeys.movements });
      void client.invalidateQueries({ queryKey: inventoryKeys.operators });
    },
  };
}

/** Saves another account's name. Names are shown across expenses and history, so those caches are refreshed too. */
export function useUpdateAccountName() {
  const client = useQueryClient();
  return useMutation(accountNameMutationOptions(client));
}
