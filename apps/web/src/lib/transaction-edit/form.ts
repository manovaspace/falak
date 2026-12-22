import type { EntryUpdate } from "@falak/core/api/generated";
import type { TransactionUpdateInput } from "../api-types";
import type { MessageKey } from "../i18n";
import { priceDigits } from "../price-format";
import type { Transaction } from "../store";
import { normalizePurchaseInstant } from "./time";

/** Longest title the edit form accepts, in characters. */
export const TRANSACTION_TITLE_MAX = 200;
/** Longest notes text the edit form accepts, in characters. */
export const TRANSACTION_NOTES_MAX = 10_000;

/**
 * Editable fields as the form holds them. Empty strings mean "none" for the
 * optional fields. The amount is the digits PriceInput keeps (whole Toman).
 */
export type TransactionEditForm = {
  title: string;
  amount: string;
  categoryId: string;
  /** Purchase moment as an ISO-8601 UTC instant. */
  purchaseAt: string;
  /** Due day, YYYY-MM-DD; empty when the transaction has none. */
  dueOn: string;
  accountId: string;
  providerId: string;
  siteId: string;
  referenceNo?: string;
  notes: string;
  personPartyId?: string;
  periodFrom?: string;
  periodTo?: string;
  toMoneyAccountId?: string;
};

/** The body a transaction edit sends: changed fields only, plus the version they started from. */
export type TransactionEditBody = TransactionUpdateInput & {
  expected_version: number;
};

/** The PUT /entries/:id body for an M1 entry edit. */
export type EntryUpdateBody = EntryUpdate;

export type TransactionEditErrors = Partial<
  Record<keyof TransactionEditForm | "attachment" | "itemLines", MessageKey>
>;

/** Whole Toman in the amount field; 0 when the field is empty. */
export function transactionEditAmount(form: TransactionEditForm): number {
  return Number(priceDigits(form.amount)) || 0;
}

/** Form values that start from the transaction as it is now. */
export function transactionEditFormFrom(
  transaction: Transaction,
): TransactionEditForm {
  return {
    title: transaction.title ?? "",
    amount: String(Math.round(transaction.amount)),
    categoryId: transaction.categoryId,
    purchaseAt: normalizePurchaseInstant(transaction.purchaseAt),
    dueOn: transaction.dueOn ?? "",
    accountId: transaction.accountId ?? "",
    providerId: transaction.providerId ?? "",
    siteId: transaction.siteId ?? "",
    notes: transaction.notes ?? "",
  };
}

/** Form values for an M1 entry (out / in / transfer), including M1 fields. */
export function entryEditFormFrom(
  transaction: Transaction,
): TransactionEditForm {
  return {
    ...transactionEditFormFrom(transaction),
    referenceNo: transaction.referenceNo ?? "",
    accountId: transaction.moneyAccountId ?? transaction.accountId ?? "",
    providerId: transaction.counterpartyPartyId ?? transaction.providerId ?? "",
    personPartyId: transaction.personPartyId ?? "",
    periodFrom: transaction.periodFrom ?? "",
    periodTo: transaction.periodTo ?? "",
    toMoneyAccountId: transaction.toMoneyAccountId ?? "",
  };
}
