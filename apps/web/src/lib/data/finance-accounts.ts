"use client";

import type {
  Account as ApiFinanceAccount,
  AccountDetail as ApiFinanceAccountDetail,
} from "@falak/core/api/generated";
import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { opsApi } from "../../shared/api";
import { queryRoots } from "../../shared/query-keys";
import { type PartySummary, partySummaryToUi } from "./expense-mappers";

/** Finance account (who the expense was paid from) in the UI shape. */
export type FinanceAccount = {
  id: string;
  holderName: string;
  bankName: string;
  /** Account or card reference; absent when none was recorded. */
  accountRef?: string;
  isActive: boolean;
};

/** Finance account with the summary of the expenses that name it. */
export type FinanceAccountDetail = FinanceAccount & {
  summary: PartySummary;
};

export type FinanceAccountInput = {
  holderName: string;
  bankName: string;
  accountRef?: string;
};

/** Partial edit; an empty optional string clears the stored value. */
export type FinanceAccountPatch = {
  holderName?: string;
  bankName?: string;
  accountRef?: string | null;
  isActive?: boolean;
};

export function financeAccountToUi(account: ApiFinanceAccount): FinanceAccount {
  return {
    id: account.id,
    holderName: account.holder_name,
    bankName: account.bank_name,
    accountRef: account.account_ref ?? undefined,
    isActive: account.is_active,
  };
}

/** Label of a finance account everywhere it is named: holder name · bank name. */
export function financeAccountLabel(account: {
  holderName: string;
  bankName: string;
}): string {
  return `${account.holderName} · ${account.bankName}`;
}

/** Last four characters of an account or card reference, shown after the "ending in" label. */
export function accountRefEnding(accountRef: string): string {
  return accountRef.replace(/[\s-]/g, "").slice(-4);
}

export function financeAccountDetailToUi(
  account: ApiFinanceAccountDetail,
): FinanceAccountDetail {
  return {
    ...financeAccountToUi(account),
    summary: partySummaryToUi(account.summary),
  };
}

export const financeAccountKeys = {
  all: queryRoots.financeAccounts,
  list: (q: string, includeInactive: boolean) =>
    [...queryRoots.financeAccounts, "list", q, includeInactive] as const,
  detail: (id: string) =>
    [...queryRoots.financeAccounts, "detail", id] as const,
};

/** Finance accounts, optionally filtered by `q` on the server; inactive ones only with `includeInactive`. */
export function useFinanceAccounts(
  options: { q?: string; includeInactive?: boolean; enabled?: boolean } = {},
) {
  const search = options.q?.trim() ?? "";
  const includeInactive = options.includeInactive ?? false;
  return useQuery({
    queryKey: financeAccountKeys.list(search, includeInactive),
    queryFn: async () => {
      const rows = await opsApi.listAccounts({
        include_inactive: includeInactive,
        ...(search ? { q: search } : {}),
      });
      return rows.map(financeAccountToUi);
    },
    placeholderData: keepPreviousData,
    enabled: options.enabled ?? true,
  });
}

/** Query options of one finance account with its expense summary; shared by the hook and prefetch. */
export function financeAccountDetailQueryOptions(id: string) {
  return {
    queryKey: financeAccountKeys.detail(id),
    queryFn: async () => financeAccountDetailToUi(await opsApi.getAccount(id)),
  };
}

/** One finance account with its expense summary; inactive accounts are included. */
export function useFinanceAccountDetail(id: string, enabled = true) {
  return useQuery({
    ...financeAccountDetailQueryOptions(id),
    enabled: enabled && id !== "",
  });
}

/** Creates a finance account; the new row joins the unfiltered active list at once. */
export function useCreateFinanceAccount() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (input: FinanceAccountInput) => {
      const accountRef = input.accountRef?.trim();
      const created = await opsApi.createAccount({
        holder_name: input.holderName.trim(),
        bank_name: input.bankName.trim(),
        ...(accountRef ? { account_ref: accountRef } : {}),
      });
      return financeAccountToUi(created);
    },
    onSuccess: (created) => {
      client.setQueryData<FinanceAccount[]>(
        financeAccountKeys.list("", false),
        (old) =>
          old && [created, ...old.filter((row) => row.id !== created.id)],
      );
      void client.invalidateQueries({ queryKey: financeAccountKeys.all });
    },
  });
}

/** Edits a finance account or toggles `isActive`; refreshes its lists, its detail and the expenses that name it. */
export function useUpdateFinanceAccount() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (input: { id: string; patch: FinanceAccountPatch }) => {
      const { patch } = input;
      const updated = await opsApi.updateAccount(input.id, {
        ...(patch.holderName !== undefined
          ? { holder_name: patch.holderName.trim() }
          : {}),
        ...(patch.bankName !== undefined
          ? { bank_name: patch.bankName.trim() }
          : {}),
        ...(patch.accountRef !== undefined
          ? { account_ref: patch.accountRef?.trim() || null }
          : {}),
        ...(patch.isActive !== undefined ? { is_active: patch.isActive } : {}),
      });
      return financeAccountToUi(updated);
    },
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: financeAccountKeys.all });
      void client.invalidateQueries({ queryKey: queryRoots.expenses });
    },
  });
}
