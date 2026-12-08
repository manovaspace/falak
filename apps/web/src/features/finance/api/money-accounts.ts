"use client";

import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";
import {
  type MoneyAccount,
  type MoneyAccountInput,
  type MoneyAccountPatchInput,
  moneyAccountFromApi,
} from "../model/money-accounts";
import { moneyAccountKeys } from "./keys";

/** Money accounts list; always passes `q` to the server and fetches inactive rows when requested. */
export function useMoneyAccounts(
  options: {
    q?: string;
    includeInactive?: boolean;
    enabled?: boolean;
    /** "Not reconciled for N Tehran days" threshold; the server counts never-reconciled accounts too. */
    staleDays?: number;
    sort?: "oldest_reconciled";
  } = {},
) {
  const search = options.q?.trim() ?? "";
  const includeInactive = options.includeInactive ?? false;
  const staleDays = options.staleDays;
  const sort = options.sort;
  return useQuery({
    queryKey: moneyAccountKeys.list(search, includeInactive, {
      staleDays,
      sort,
    }),
    queryFn: async () => {
      const rows = await opsApi.listMoneyAccounts({
        include_inactive: includeInactive,
        ...(search ? { q: search } : {}),
        ...(staleDays !== undefined ? { not_reconciled_days: staleDays } : {}),
        ...(sort ? { sort } : {}),
      });
      return rows.map(moneyAccountFromApi);
    },
    placeholderData: keepPreviousData,
    enabled: options.enabled ?? true,
  });
}

/** Shared query options for one money account's detail (and hover/tap prefetch). */
export function moneyAccountDetailQueryOptions(id: string) {
  return {
    queryKey: moneyAccountKeys.detail(id),
    queryFn: async () => moneyAccountFromApi(await opsApi.getMoneyAccount(id)),
  };
}

/** One money account with derived balance. */
export function useMoneyAccountDetail(id: string, enabled = true) {
  return useQuery({
    ...moneyAccountDetailQueryOptions(id),
    enabled: enabled && id !== "",
  });
}

function optionalCreateField(value?: string): string | undefined {
  const trimmed = value?.trim();
  return trimmed ? trimmed : undefined;
}

/** Creates a typed money account and invalidates account queries. */
export function useCreateMoneyAccount() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (input: MoneyAccountInput) => {
      const created = await opsApi.createMoneyAccount({
        kind: input.kind,
        label: input.label.trim(),
        notes: optionalCreateField(input.notes),
        site_id: optionalCreateField(input.siteId),
        holder_party_id: optionalCreateField(input.holderPartyId),
        currency: optionalCreateField(input.currency) ?? "IRR",
        bank_code: optionalCreateField(input.bankCode),
        bank_name: optionalCreateField(input.bankName),
        account_number: optionalCreateField(input.accountNumber),
        iban: optionalCreateField(input.iban),
        card_number: optionalCreateField(input.cardNumber),
        is_tip_box: input.kind === "cash_box" ? Boolean(input.isTipBox) : false,
      });
      return moneyAccountFromApi(created);
    },
    onSuccess: (created) => {
      client.setQueryData<MoneyAccount[]>(
        moneyAccountKeys.list("", true),
        (old) =>
          old && [created, ...old.filter((row) => row.id !== created.id)],
      );
      void client.invalidateQueries({ queryKey: moneyAccountKeys.all });
      void client.invalidateQueries({ queryKey: queryRoots.financeAccounts });
    },
  });
}

/** Updates a money account or toggles active state, refreshing lists and detail. */
export function useUpdateMoneyAccount() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (input: {
      id: string;
      patch: MoneyAccountPatchInput;
    }) => {
      const { patch } = input;
      const updated = await opsApi.updateMoneyAccount(input.id, {
        ...(patch.kind !== undefined ? { kind: patch.kind } : {}),
        ...(patch.label !== undefined ? { label: patch.label.trim() } : {}),
        ...(patch.notes !== undefined ? { notes: patch.notes ?? "" } : {}),
        ...(patch.siteId !== undefined ? { site_id: patch.siteId } : {}),
        ...(patch.holderPartyId !== undefined
          ? { holder_party_id: patch.holderPartyId }
          : {}),
        ...(patch.currency !== undefined ? { currency: patch.currency } : {}),
        ...(patch.bankCode !== undefined
          ? { bank_code: patch.bankCode ?? "" }
          : {}),
        ...(patch.bankName !== undefined
          ? { bank_name: patch.bankName ?? "" }
          : {}),
        ...(patch.accountNumber !== undefined
          ? { account_number: patch.accountNumber ?? "" }
          : {}),
        ...(patch.iban !== undefined ? { iban: patch.iban ?? "" } : {}),
        ...(patch.cardNumber !== undefined
          ? { card_number: patch.cardNumber ?? "" }
          : {}),
        ...(patch.isTipBox !== undefined ? { is_tip_box: patch.isTipBox } : {}),
        ...(patch.isActive !== undefined ? { is_active: patch.isActive } : {}),
      });
      return moneyAccountFromApi(updated);
    },
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: moneyAccountKeys.all });
      void client.invalidateQueries({ queryKey: queryRoots.financeAccounts });
    },
  });
}
