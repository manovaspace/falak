"use client";

import type {
  MoneyAccount as ApiMoneyAccount,
  MoneyAccountKind,
} from "@falak/core/api/generated";
import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { opsApi } from "../../shared/api";
import { queryRoots } from "../../shared/query-keys";
import type { PartyStatusFilter } from "../party-status";

export type { MoneyAccountKind };

/** Closed set of typed M1 money account kinds. */
export const MONEY_ACCOUNT_KINDS = [
  "cash_box",
  "petty_cash",
  "bank_account",
  "bank_card",
  "pos_terminal",
  "marketplace",
  "personal",
] as const satisfies readonly MoneyAccountKind[];

export type MoneyAccountKindFilter = "all" | MoneyAccountKind;

/** UI representation of a typed money account. */
export type MoneyAccount = {
  id: string;
  kind: MoneyAccountKind;
  label: string;
  notes?: string;
  siteId?: string;
  holderPartyId?: string;
  currency: string;
  bankCode?: string;
  bankName?: string;
  accountNumber?: string;
  iban?: string;
  cardNumber?: string;
  isTipBox: boolean;
  lastReconciledAt?: string;
  lastReconciledDiffMinor?: number;
  balanceMinorUnits: number;
  isActive: boolean;
  createdAt: string;
  updatedAt: string;
  allowedActions?: string[];
};

export type MoneyAccountInput = {
  kind: MoneyAccountKind;
  label: string;
  notes?: string;
  siteId?: string;
  holderPartyId?: string;
  currency?: string;
  bankCode?: string;
  bankName?: string;
  accountNumber?: string;
  iban?: string;
  cardNumber?: string;
  isTipBox?: boolean;
};

export type MoneyAccountPatchInput = {
  kind?: MoneyAccountKind;
  label?: string;
  notes?: string | null;
  siteId?: string | null;
  holderPartyId?: string | null;
  currency?: string;
  bankCode?: string | null;
  bankName?: string | null;
  accountNumber?: string | null;
  iban?: string | null;
  cardNumber?: string | null;
  isTipBox?: boolean;
  isActive?: boolean;
};

/** Maps an API MoneyAccount to the UI shape. */
export function moneyAccountFromApi(account: ApiMoneyAccount): MoneyAccount {
  return {
    id: account.id,
    kind: account.kind,
    label: account.label,
    notes: account.notes ?? undefined,
    siteId: account.site_id ?? undefined,
    holderPartyId: account.holder_party_id ?? undefined,
    currency: account.currency,
    bankCode: account.bank_code ?? undefined,
    bankName: account.bank_name ?? undefined,
    accountNumber: account.account_number ?? undefined,
    iban: account.iban ?? undefined,
    cardNumber: account.card_number ?? undefined,
    isTipBox: account.is_tip_box,
    lastReconciledAt: account.last_reconciled_at ?? undefined,
    lastReconciledDiffMinor: account.last_reconciled_diff_minor ?? undefined,
    balanceMinorUnits: account.balance_minor_units,
    isActive: account.is_active,
    createdAt: account.created_at,
    updatedAt: account.updated_at,
    allowedActions: account.allowed_actions,
  };
}

/** Whether the caller may create or manage money accounts (`finance.accounts.manage`). */
export function canManageMoneyAccounts(
  permissions: ReadonlySet<string>,
): boolean {
  return permissions.has("finance.accounts.manage");
}

/**
 * Whether the caller may edit or toggle a specific money account. Requires
 * `finance.accounts.manage` and, when the server includes `allowedActions`, `"edit"`.
 */
export function canEditMoneyAccount(
  permissions: ReadonlySet<string>,
  account?: Pick<MoneyAccount, "allowedActions">,
): boolean {
  if (!canManageMoneyAccounts(permissions)) return false;
  if (account?.allowedActions === undefined) return true;
  return account.allowedActions.includes("edit");
}

/** Whether the caller may view full unmasked account, card and IBAN numbers. */
export function canReadSensitiveAccountFields(
  permissions: ReadonlySet<string>,
): boolean {
  return permissions.has("parties.sensitive.read");
}

/**
 * Shows full account/card/IBAN only when `canReadSensitive` is true; otherwise
 * masks to the last 4 characters (`****1234`), matching the backend masking rule.
 */
export function maskAccountIdentifier(
  value: string | null | undefined,
  canReadSensitive: boolean,
): string | undefined {
  const trimmed = value?.trim();
  if (!trimmed) return undefined;
  if (canReadSensitive) return trimmed;
  if (/^\*{4}.{0,4}$/.test(trimmed)) return trimmed;
  const chars = Array.from(trimmed);
  if (chars.length <= 4) return "****";
  return `****${chars.slice(-4).join("")}`;
}

/** Last four digits of the primary account identifier (card, account number, or IBAN). */
export function accountEndingDigits(
  account: Pick<MoneyAccount, "cardNumber" | "accountNumber" | "iban">,
): string | undefined {
  const raw = account.cardNumber || account.accountNumber || account.iban;
  const cleaned = raw?.replace(/[\s-*]/g, "").trim();
  if (!cleaned) return undefined;
  return cleaned.slice(-4);
}

/** Whether `siteId` is required for this kind/tip-box combination. */
export function requiresSiteBinding(
  kind: MoneyAccountKind,
  isTipBox = false,
): boolean {
  return kind === "cash_box" || kind === "pos_terminal" || isTipBox;
}

/** Whether `holderPartyId` is required for this kind. */
export function requiresHolderBinding(kind: MoneyAccountKind): boolean {
  return kind === "petty_cash" || kind === "personal";
}

/** Whether the account form has valid required fields and invariants. */
export function canSaveMoneyAccount(
  input: Pick<
    MoneyAccountInput,
    "kind" | "label" | "siteId" | "holderPartyId" | "isTipBox"
  >,
): boolean {
  if (!input.label.trim()) return false;
  const isTipBox = input.kind === "cash_box" && Boolean(input.isTipBox);
  if (requiresSiteBinding(input.kind, isTipBox) && !input.siteId?.trim()) {
    return false;
  }
  if (requiresHolderBinding(input.kind) && !input.holderPartyId?.trim()) {
    return false;
  }
  return true;
}

/** Converts minor units to the display amount (Rial -> Toman for IRR). */
export function minorUnitsToDisplayAmount(
  balanceMinorUnits: number,
  currency = "IRR",
): { amount: number; isToman: boolean; currency: string } {
  const normalizedCurrency = currency.trim().toUpperCase() || "IRR";
  if (normalizedCurrency === "IRR") {
    return {
      amount: balanceMinorUnits / 10,
      isToman: true,
      currency: "IRR",
    };
  }
  return {
    amount: balanceMinorUnits,
    isToman: false,
    currency: normalizedCurrency,
  };
}

/** Client-side filter by active status and optional account kind. */
export function filterMoneyAccounts(
  rows: readonly MoneyAccount[],
  status: PartyStatusFilter,
  kind: MoneyAccountKindFilter = "all",
): MoneyAccount[] {
  return rows.filter((row) => {
    if (status === "active" && !row.isActive) return false;
    if (status === "inactive" && row.isActive) return false;
    if (kind !== "all" && row.kind !== kind) return false;
    return true;
  });
}

function normalizedOpt(value?: string): string {
  return value?.trim() ?? "";
}

/**
 * Computes the minimal patch from `current` to `input`. When `canReadSensitive`
 * is false, empty sensitive inputs leave existing server values untouched rather
 * than clearing them.
 */
export function moneyAccountPatch(
  current: MoneyAccount,
  input: MoneyAccountInput,
  options: { canReadSensitive: boolean },
): MoneyAccountPatchInput {
  const patch: MoneyAccountPatchInput = {};
  const label = input.label.trim();
  const notes = normalizedOpt(input.notes);
  const siteId = normalizedOpt(input.siteId);
  const holderPartyId = normalizedOpt(input.holderPartyId);
  const bankName = normalizedOpt(input.bankName);
  const bankCode = normalizedOpt(input.bankCode);
  const isTipBox = input.kind === "cash_box" ? Boolean(input.isTipBox) : false;

  if (input.kind !== current.kind) patch.kind = input.kind;
  if (label !== current.label) patch.label = label;
  if (notes !== (current.notes ?? "")) patch.notes = notes;
  if (siteId !== (current.siteId ?? "")) patch.siteId = siteId || null;
  if (holderPartyId !== (current.holderPartyId ?? "")) {
    patch.holderPartyId = holderPartyId || null;
  }
  if (bankName !== (current.bankName ?? "")) patch.bankName = bankName;
  if (bankCode !== (current.bankCode ?? "")) patch.bankCode = bankCode;
  if (isTipBox !== current.isTipBox) patch.isTipBox = isTipBox;

  const accountNumber = normalizedOpt(input.accountNumber);
  const cardNumber = normalizedOpt(input.cardNumber);
  const iban = normalizedOpt(input.iban);

  if (options.canReadSensitive) {
    if (accountNumber !== (current.accountNumber ?? "")) {
      patch.accountNumber = accountNumber;
    }
    if (cardNumber !== (current.cardNumber ?? "")) {
      patch.cardNumber = cardNumber;
    }
    if (iban !== (current.iban ?? "")) {
      patch.iban = iban;
    }
  } else {
    if (accountNumber) patch.accountNumber = accountNumber;
    if (cardNumber) patch.cardNumber = cardNumber;
    if (iban) patch.iban = iban;
  }

  return patch;
}

export const moneyAccountKeys = {
  all: queryRoots.moneyAccounts,
  list: (q: string, includeInactive: boolean) =>
    [...queryRoots.moneyAccounts, "list", q, includeInactive] as const,
  detail: (id: string) => [...queryRoots.moneyAccounts, "detail", id] as const,
};

/** Money accounts list; always passes `q` to the server and fetches inactive rows when requested. */
export function useMoneyAccounts(
  options: { q?: string; includeInactive?: boolean; enabled?: boolean } = {},
) {
  const search = options.q?.trim() ?? "";
  const includeInactive = options.includeInactive ?? false;
  return useQuery({
    queryKey: moneyAccountKeys.list(search, includeInactive),
    queryFn: async () => {
      const rows = await opsApi.listMoneyAccounts({
        include_inactive: includeInactive,
        ...(search ? { q: search } : {}),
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
