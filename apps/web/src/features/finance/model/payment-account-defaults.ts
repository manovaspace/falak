import type {
  ClosedPaymentMethod,
  MoneyAccountKind,
} from "@falak/core/api/generated";
import type { MessageKey } from "../../../lib/i18n";
import type { PaymentInput } from "./entry-input";
import type { MoneyAccount } from "./money-accounts";

/** Picks the initial money account when opening a payment sheet. */
export function pickInitialPaymentAccount<
  T extends Pick<MoneyAccount, "id" | "kind">,
>(accounts: readonly T[], preferredAccountId?: string): T | undefined {
  if (preferredAccountId) {
    const match = accounts.find((a) => a.id === preferredAccountId);
    if (match) return match;
  }
  return accounts.length === 1 ? accounts[0] : undefined;
}

/** Builds the normalized PaymentInput payload from sheet state. */
export function buildPaymentInput(args: {
  amount: number;
  paidAt: string;
  method: ClosedPaymentMethod;
  chequeId?: string;
  moneyAccountId?: string;
  counterpartyPartyId?: string;
  reference: string;
  note: string;
  idempotencyKey: string;
}): PaymentInput {
  const ref = args.reference.trim();
  const note = args.note.trim();
  return {
    amount: args.amount,
    paidAt: args.paidAt,
    method: args.method,
    ...(args.method === "cheque" && args.chequeId
      ? { chequeId: args.chequeId }
      : {}),
    ...(args.moneyAccountId ? { moneyAccountId: args.moneyAccountId } : {}),
    ...(args.counterpartyPartyId
      ? { counterpartyPartyId: args.counterpartyPartyId }
      : {}),
    ...(ref ? { reference: ref } : {}),
    ...(note ? { note } : {}),
    idempotencyKey: args.idempotencyKey,
  };
}

/** Maps a payment submit failure code + fallback kind to localized copy. */
export function paymentSubmitErrorKey(
  code: string | undefined,
  kind: "conflict" | "invalid" | "failed",
): MessageKey {
  switch (code) {
    case "payment_exceeds_remaining":
      return "paymentExceedsRemaining";
    case "cheque_already_linked_to_payment":
      return "chequePayAlreadyLinked";
    case "payment_idempotency_key_conflict":
      return "paymentIdempotencyConflict";
    case "expense_voided":
      return "paymentEntryVoided";
    case "payroll_entry_managed":
      return "paymentPayrollManaged";
    default:
      return kind === "conflict"
        ? "paymentConflict"
        : kind === "invalid"
          ? "paymentInvalid"
          : "paymentFailed";
  }
}

const RECENT_ACCOUNTS_KEY = "falak:finance:recent-payment-accounts";
const MAX_RECENT_ACCOUNTS = 5;

const ACCOUNT_KIND_ORDER: Record<MoneyAccountKind, number> = {
  petty_cash: 0,
  cash_box: 1,
  bank_card: 2,
  bank_account: 3,
  personal: 4,
  pos_terminal: 5,
  marketplace: 6,
};

/**
 * Picks the natural default payment method for a money account kind
 * within the 5 scoped methods used by general payment forms.
 */
export function defaultPaymentMethodForAccount(
  kindOrAccount?: MoneyAccountKind | Pick<MoneyAccount, "kind" | "cardNumber">,
  cardNumber?: string,
): ClosedPaymentMethod {
  const kind =
    typeof kindOrAccount === "object" && kindOrAccount !== null
      ? kindOrAccount.kind
      : kindOrAccount;
  const card =
    typeof kindOrAccount === "object" && kindOrAccount !== null
      ? kindOrAccount.cardNumber
      : cardNumber;
  switch (kind) {
    case "bank_card":
    case "personal":
      return "card_to_card";
    case "bank_account":
      return card?.trim() ? "card_to_card" : "bank_transfer";
    case "pos_terminal":
    case "marketplace":
      return "other";
    default:
      return "cash";
  }
}

/**
 * Sorts accounts for payment pickers: transaction's own account first,
 * then most recently used accounts, then outflow-friendly kind order,
 * then label order.
 */
export function sortAccountsForPayment<
  T extends Pick<MoneyAccount, "id" | "kind" | "label">,
>(
  accounts: readonly T[],
  options: {
    preferredAccountId?: string;
    recentIds?: readonly string[];
  } = {},
): T[] {
  const recentRank = new Map<string, number>();
  options.recentIds?.forEach((id, index) => {
    if (!recentRank.has(id)) recentRank.set(id, index);
  });

  return [...accounts].sort((a, b) => {
    const aPreferred = a.id === options.preferredAccountId ? 0 : 1;
    const bPreferred = b.id === options.preferredAccountId ? 0 : 1;
    if (aPreferred !== bPreferred) return aPreferred - bPreferred;

    const aRecent = recentRank.get(a.id) ?? Number.MAX_SAFE_INTEGER;
    const bRecent = recentRank.get(b.id) ?? Number.MAX_SAFE_INTEGER;
    if (aRecent !== bRecent) return aRecent - bRecent;

    const aKind = ACCOUNT_KIND_ORDER[a.kind] ?? 99;
    const bKind = ACCOUNT_KIND_ORDER[b.kind] ?? 99;
    if (aKind !== bKind) return aKind - bKind;

    return a.label.localeCompare(b.label, "fa");
  });
}

export function readRecentPaymentAccountIds(): string[] {
  try {
    const raw = globalThis.localStorage?.getItem(RECENT_ACCOUNTS_KEY);
    if (!raw) return [];
    const parsed: unknown = JSON.parse(raw);
    return Array.isArray(parsed)
      ? parsed.filter((id): id is string => typeof id === "string")
      : [];
  } catch {
    return [];
  }
}

export function recordRecentPaymentAccountId(accountId: string): void {
  const id = accountId.trim();
  if (!id) return;
  try {
    const next = [
      id,
      ...readRecentPaymentAccountIds().filter((item) => item !== id),
    ].slice(0, MAX_RECENT_ACCOUNTS);
    globalThis.localStorage?.setItem(RECENT_ACCOUNTS_KEY, JSON.stringify(next));
  } catch {
    // Ignore storage errors (private browsing, SSR, quota).
  }
}
