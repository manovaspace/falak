"use client";

import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { requestJson } from "../api";

/** Bank account as the API returns it; `holder_subject` is set only for linked members. */
export type ApiBankAccount = {
  id: string;
  holder_name: string;
  holder_subject: string | null;
  bank_name: string;
  account_ref: string | null;
  is_active: boolean;
  created_at: string;
  updated_at: string;
};

/** Bank account in the UI shape. */
export type BankAccount = {
  id: string;
  holderName: string;
  bankName: string;
  /** Account or card reference; absent when none was recorded. */
  accountRef?: string;
  isActive: boolean;
};

export type BankAccountInput = {
  holderName: string;
  bankName: string;
  accountRef?: string;
};

export function bankAccountToUi(account: ApiBankAccount): BankAccount {
  return {
    id: account.id,
    holderName: account.holder_name,
    bankName: account.bank_name,
    accountRef: account.account_ref ?? undefined,
    isActive: account.is_active,
  };
}

export const bankAccountKeys = {
  all: ["bank-accounts"] as const,
  list: (q: string) => ["bank-accounts", "list", q] as const,
};

/** Active bank accounts, optionally filtered by `q` on the server. */
export function useBankAccounts(q = "", enabled = true) {
  const search = q.trim();
  return useQuery({
    queryKey: bankAccountKeys.list(search),
    queryFn: async () => {
      const params = new URLSearchParams({ include_inactive: "false" });
      if (search) params.set("q", search);
      const rows = await requestJson<ApiBankAccount[]>(
        `/api/v1/bank-accounts?${params.toString()}`,
      );
      return rows.map(bankAccountToUi);
    },
    placeholderData: keepPreviousData,
    enabled,
  });
}

/** Creates a bank account; the new row joins the unfiltered list at once. */
export function useCreateBankAccount() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (input: BankAccountInput) => {
      const accountRef = input.accountRef?.trim();
      const created = await requestJson<ApiBankAccount>(
        "/api/v1/bank-accounts",
        {
          method: "POST",
          body: JSON.stringify({
            holder_name: input.holderName.trim(),
            bank_name: input.bankName.trim(),
            ...(accountRef ? { account_ref: accountRef } : {}),
          }),
        },
      );
      return bankAccountToUi(created);
    },
    onSuccess: (created) => {
      client.setQueryData<BankAccount[]>(
        bankAccountKeys.list(""),
        (old) =>
          old && [created, ...old.filter((row) => row.id !== created.id)],
      );
      void client.invalidateQueries({ queryKey: bankAccountKeys.all });
    },
  });
}
