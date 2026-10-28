"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { opsApi } from "../api";

export const accountKeys = {
  all: ["accounts"] as const,
  list: ["accounts", "list"] as const,
};

/** Accounts for the admin settings list. Needs `users.staff.manage`; the first page holds up to 100 accounts. */
export function useAccounts(enabled: boolean) {
  return useQuery({
    queryKey: accountKeys.list,
    queryFn: () => opsApi.listRoleAssignments({ page_size: 100 }),
    enabled,
  });
}

/** Saves another account's name. Names are shown across receipts and history, so those caches are refreshed too. */
export function useUpdateAccountName() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ subject, name }: { subject: string; name: string }) =>
      opsApi.updateAccountDisplayName(subject, name),
    onSuccess: () => client.invalidateQueries(),
  });
}
