import type {
  MoneyAccount as ApiMoneyAccount,
  MoneyAccountKind,
} from "@falak/core/api/generated";
import type { Can } from "../../../lib/capabilities";
import type { MessageKey } from "../../../lib/i18n";
import type { PartyStatusFilter } from "../../../lib/party-status";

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

/** Canonical kinds offered when creating a new account (expand-first simplification). */
export const CREATABLE_MONEY_ACCOUNT_KINDS = [
  "bank_account",
  "cash_box",
  "pos_terminal",
  "marketplace",
  "personal",
] as const satisfies readonly MoneyAccountKind[];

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
  isPettyCash?: boolean;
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
  isPettyCash?: boolean;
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
  isPettyCash?: boolean;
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
    isPettyCash:
      Boolean(
        (account as ApiMoneyAccount & { is_petty_cash?: boolean })
          .is_petty_cash,
      ) || account.kind === "petty_cash",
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
export function canManageMoneyAccounts(can: Can): boolean {
  return can("finance.accounts.manage");
}

/**
 * Whether the caller may edit or toggle a specific money account. Requires
 * `finance.accounts.manage` and, when the server includes `allowedActions`, `"edit"`.
 */
export function canEditMoneyAccount(
  can: Can,
  account?: Pick<MoneyAccount, "allowedActions">,
): boolean {
  if (!canManageMoneyAccounts(can)) return false;
  if (account?.allowedActions === undefined) return true;
  return account.allowedActions.includes("edit");
}

/** Whether the caller may view full unmasked account, card and IBAN numbers. */
export function canReadSensitiveAccountFields(can: Can): boolean {
  return can("parties.sensitive.read");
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

/** Whether `holderPartyId` is required for this kind or petty-cash flag. */
export function requiresHolderBinding(
  kind: MoneyAccountKind,
  isPettyCash = false,
): boolean {
  return isPettyCash || kind === "petty_cash" || kind === "personal";
}

/**
 * The first rule the account form breaks, or null when the form is valid: a
 * label, a site when the kind or tip box needs one, and a holder when the kind
 * or petty-cash flag needs one.
 */
export function moneyAccountProblem(
  input: Pick<
    MoneyAccountInput,
    "kind" | "label" | "siteId" | "holderPartyId" | "isTipBox" | "isPettyCash"
  >,
): { field: "label" | "siteId" | "holderPartyId"; message: MessageKey } | null {
  // The label has no copy of its own: the form keeps the submit button disabled
  // until it is filled, so this message is not shown in practice.
  if (!input.label.trim()) return { field: "label", message: "errorGeneric" };
  const isTipBox = input.kind === "cash_box" && Boolean(input.isTipBox);
  if (requiresSiteBinding(input.kind, isTipBox) && !input.siteId?.trim()) {
    return { field: "siteId", message: "accountSiteRequired" };
  }
  const isPetty =
    input.kind === "petty_cash" ||
    ((input.kind === "bank_account" || input.kind === "cash_box") &&
      Boolean(input.isPettyCash));
  if (
    requiresHolderBinding(input.kind, isPetty) &&
    !input.holderPartyId?.trim()
  ) {
    return { field: "holderPartyId", message: "accountHolderPartyRequired" };
  }
  return null;
}

/** Whether the account form has valid required fields and invariants. */
export function canSaveMoneyAccount(
  input: Pick<
    MoneyAccountInput,
    "kind" | "label" | "siteId" | "holderPartyId" | "isTipBox"
  >,
): boolean {
  return moneyAccountProblem(input) === null;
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
  const isPettyCash =
    input.kind === "petty_cash"
      ? true
      : input.kind === "bank_account" || input.kind === "cash_box"
        ? Boolean(input.isPettyCash)
        : false;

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
  if (isPettyCash !== Boolean(current.isPettyCash)) {
    patch.isPettyCash = isPettyCash;
  }

  if (input.accountNumber !== undefined) {
    const accountNumber = normalizedOpt(input.accountNumber);
    if (options.canReadSensitive) {
      if (accountNumber !== (current.accountNumber ?? "")) {
        patch.accountNumber = accountNumber;
      }
    } else if (accountNumber) {
      patch.accountNumber = accountNumber;
    }
  }
  if (input.cardNumber !== undefined) {
    const cardNumber = normalizedOpt(input.cardNumber);
    if (options.canReadSensitive) {
      if (cardNumber !== (current.cardNumber ?? "")) {
        patch.cardNumber = cardNumber;
      }
    } else if (cardNumber) {
      patch.cardNumber = cardNumber;
    }
  }
  if (input.iban !== undefined) {
    const iban = normalizedOpt(input.iban);
    if (options.canReadSensitive) {
      if (iban !== (current.iban ?? "")) {
        patch.iban = iban;
      }
    } else if (iban) {
      patch.iban = iban;
    }
  }

  return patch;
}
