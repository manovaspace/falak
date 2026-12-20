import type {
  EntryUpdate,
  ExpenseUpdateInput,
} from "@falak/core/api/generated";
import type { MessageKey } from "../i18n";
import { priceDigits } from "../price-format";
import type { Expense } from "../store";
import { normalizePurchaseInstant } from "./time";

/** Longest title the edit form accepts, in characters. */
export const EXPENSE_TITLE_MAX = 200;
/** Longest notes text the edit form accepts, in characters. */
export const EXPENSE_NOTES_MAX = 10_000;

/**
 * Editable fields as the form holds them. Empty strings mean "none" for the
 * optional fields. The amount is the digits PriceInput keeps (whole Toman).
 */
export type ExpenseEditForm = {
  title: string;
  amount: string;
  categoryId: string;
  /** Purchase moment as an ISO-8601 UTC instant. */
  purchaseAt: string;
  /** Due day, YYYY-MM-DD; empty when the expense has none. */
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

/** The body a expense edit sends: changed fields only, plus the version they started from. */
export type ExpenseEditBody = ExpenseUpdateInput & { expected_version: number };

/** The PUT /entries/:id body for an M1 entry edit. */
export type EntryUpdateBody = EntryUpdate;

export type ExpenseEditErrors = Partial<
  Record<keyof ExpenseEditForm | "attachment" | "itemLines", MessageKey>
>;

/** Whole Toman in the amount field; 0 when the field is empty. */
export function expenseEditAmount(form: ExpenseEditForm): number {
  return Number(priceDigits(form.amount)) || 0;
}

/** Form values that start from the expense as it is now. */
export function expenseEditFormFrom(expense: Expense): ExpenseEditForm {
  return {
    title: expense.title ?? "",
    amount: String(Math.round(expense.amount)),
    categoryId: expense.categoryId,
    purchaseAt: normalizePurchaseInstant(expense.purchaseAt),
    dueOn: expense.dueOn ?? "",
    accountId: expense.accountId ?? "",
    providerId: expense.providerId ?? "",
    siteId: expense.siteId ?? "",
    notes: expense.notes ?? "",
  };
}

/** Form values for an M1 entry (out / in / transfer), including M1 fields. */
export function entryEditFormFrom(expense: Expense): ExpenseEditForm {
  return {
    ...expenseEditFormFrom(expense),
    referenceNo: expense.referenceNo ?? "",
    accountId: expense.moneyAccountId ?? expense.accountId ?? "",
    providerId: expense.counterpartyPartyId ?? expense.providerId ?? "",
    personPartyId: expense.personPartyId ?? "",
    periodFrom: expense.periodFrom ?? "",
    periodTo: expense.periodTo ?? "",
    toMoneyAccountId: expense.toMoneyAccountId ?? "",
  };
}
