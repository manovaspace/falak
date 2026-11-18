import type { ExpenseUpdateInput } from "@falak/core/api/generated";
import type { MessageKey } from "./i18n";
import { priceDigits } from "./price-format";
import type { Expense } from "./store";

/** Longest title the edit form accepts, in characters. */
export const EXPENSE_TITLE_MAX = 200;
/** Longest notes text the edit form accepts, in characters. */
export const EXPENSE_NOTES_MAX = 10_000;

const BUSINESS_TIME_ZONE = "Asia/Tehran";
const CALENDAR_DAY = /^\d{4}-\d{2}-\d{2}$/;

/**
 * Editable fields as the form holds them. Empty strings mean "none" for the
 * optional fields. The amount is the digits PriceInput keeps (whole Toman).
 */
export type ExpenseEditForm = {
  title: string;
  amount: string;
  categoryId: string;
  /** Purchase day, YYYY-MM-DD in the business time zone. */
  purchaseDate: string;
  /** Due day, YYYY-MM-DD; empty when the expense has none. */
  dueOn: string;
  payerAccountId: string;
  receiverId: string;
  notes: string;
};

/** The body a expense edit sends: changed fields only, plus the version they started from. */
export type ExpenseEditBody = ExpenseUpdateInput & { expected_version: number };

export type ExpenseEditErrors = Partial<
  Record<keyof ExpenseEditForm, MessageKey>
>;

/** Calendar day (YYYY-MM-DD) of an instant in the business time zone. */
export function expensePurchaseDay(purchaseAt: string): string {
  const parts = new Intl.DateTimeFormat("en-US", {
    timeZone: BUSINESS_TIME_ZONE,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).formatToParts(new Date(purchaseAt));
  const pick = (type: "year" | "month" | "day") =>
    parts.find((part) => part.type === type)?.value ?? "";
  return `${pick("year")}-${pick("month")}-${pick("day")}`;
}

/**
 * Instant an edit sends for a chosen day. Noon UTC keeps the day stable in
 * every business time zone offset, the same way the upload wizard sends it.
 */
export function purchaseInstantForDay(day: string): string {
  return `${day}T12:00:00.000Z`;
}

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
    purchaseDate: expensePurchaseDay(expense.purchaseAt),
    dueOn: expense.dueOn ?? "",
    payerAccountId: expense.payerAccountId ?? "",
    receiverId: expense.receiverId ?? "",
    notes: expense.notes ?? "",
  };
}

/**
 * The PUT body for an edit: only the fields that differ from the expense, and
 * `expected_version` so a stale edit is refused. A cleared optional field is
 * sent as null. Title and notes compare trimmed, since the form trims them.
 */
export function expenseEditBody(
  original: Expense,
  form: ExpenseEditForm,
): ExpenseEditBody {
  const body: ExpenseEditBody = { expected_version: original.version };
  const title = form.title.trim();
  if (title !== (original.title ?? "").trim()) body.title = title || null;
  if (form.categoryId !== original.categoryId) {
    body.category_id = form.categoryId;
  }
  const amount = expenseEditAmount(form);
  if (amount !== Math.round(original.amount)) body.amount = String(amount);
  if (form.purchaseDate !== expensePurchaseDay(original.purchaseAt)) {
    body.purchase_at = purchaseInstantForDay(form.purchaseDate);
  }
  if (form.dueOn !== (original.dueOn ?? "")) {
    body.due_on = form.dueOn || null;
  }
  if (form.payerAccountId !== (original.payerAccountId ?? "")) {
    body.payer_account_id = form.payerAccountId || null;
  }
  if (form.receiverId !== (original.receiverId ?? "")) {
    body.receiver_id = form.receiverId || null;
  }
  const notes = form.notes.trim();
  if (notes !== (original.notes ?? "").trim()) body.notes = notes || null;
  return body;
}

/** True when the edit would change at least one field. */
export function expenseEditHasChanges(
  original: Expense,
  form: ExpenseEditForm,
): boolean {
  const { expected_version: _version, ...changes } = expenseEditBody(
    original,
    form,
  );
  return Object.keys(changes).length > 0;
}

/**
 * Inline validation messages, keyed by field. Empty when the form can be
 * saved. The server enforces the same rules; these keep the copy localized
 * and next to the field.
 */
export function expenseEditErrors(
  original: Expense,
  form: ExpenseEditForm,
): ExpenseEditErrors {
  const errors: ExpenseEditErrors = {};
  if (form.title.trim().length > EXPENSE_TITLE_MAX) {
    errors.title = "expenseEditTitleTooLong";
  }
  const amount = expenseEditAmount(form);
  if (amount <= 0) {
    errors.amount = "expenseEditAmountInvalid";
  } else if (amount < original.paid) {
    errors.amount = "expenseEditAmountBelowPaid";
  }
  if (!form.categoryId) errors.categoryId = "expenseEditCategoryRequired";
  if (!CALENDAR_DAY.test(form.purchaseDate)) {
    errors.purchaseDate = "expenseEditDateRequired";
  }
  if (original.paid > 0 && !form.payerAccountId) {
    errors.payerAccountId = "expensePayerRequired";
  }
  if (form.notes.trim().length > EXPENSE_NOTES_MAX) {
    errors.notes = "expenseEditNotesTooLong";
  }
  return errors;
}
