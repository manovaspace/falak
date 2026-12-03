import type {
  EntryUpdate,
  ExpenseCategory,
  ExpenseUpdateInput,
} from "@falak/core/api/generated";
import { entryCoreFieldErrors, entryFieldVisibility } from "./entry-rules";
import type { MessageKey } from "./i18n";
import { priceDigits } from "./price-format";
import type { Expense } from "./store";

/** Longest title the edit form accepts, in characters. */
export const EXPENSE_TITLE_MAX = 200;
/** Longest notes text the edit form accepts, in characters. */
export const EXPENSE_NOTES_MAX = 10_000;

const BUSINESS_TIME_ZONE = "Asia/Tehran";
const CALENDAR_DAY = /^\d{4}-\d{2}-\d{2}$/;
const ISO_INSTANT =
  /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(:\d{2}(\.\d+)?)?(Z|[+-]\d{2}:\d{2})$/;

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
  Record<keyof ExpenseEditForm, MessageKey>
>;

function tehranDateParts(date: Date) {
  const parts = new Intl.DateTimeFormat("en-US", {
    timeZone: BUSINESS_TIME_ZONE,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  }).formatToParts(date);
  const pick = (type: "year" | "month" | "day" | "hour" | "minute"): number =>
    Number(parts.find((part) => part.type === type)?.value ?? 0);
  return {
    year: pick("year"),
    month: pick("month"),
    day: pick("day"),
    hour: pick("hour") % 24,
    minute: pick("minute"),
  };
}

function pad2(value: number): string {
  return String(value).padStart(2, "0");
}

/** Calendar day (YYYY-MM-DD) of an instant in the business time zone. */
export function tehranCalendarDay(value: string | Date = new Date()): string {
  const date = value instanceof Date ? value : new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  const parts = tehranDateParts(date);
  return `${parts.year}-${pad2(parts.month)}-${pad2(parts.day)}`;
}

/** Shifts a YYYY-MM-DD calendar day by `deltaDays` days. */
export function shiftCalendarDay(day: string, deltaDays: number): string {
  const [year = 1970, month = 1, dayNum = 1] = day.split("-").map(Number);
  const shifted = new Date(Date.UTC(year, month - 1, dayNum + deltaDays));
  return `${shifted.getUTCFullYear()}-${pad2(shifted.getUTCMonth() + 1)}-${pad2(shifted.getUTCDate())}`;
}

/** Converts wall-clock fields in Asia/Tehran to a UTC ISO-8601 instant. */
export function tehranWallTimeToInstant(
  year: number,
  month: number,
  day: number,
  hour: number,
  minute: number,
): string {
  const target = Date.UTC(year, month - 1, day, hour, minute);
  let instant = target;
  for (let attempt = 0; attempt < 3; attempt += 1) {
    const parts = tehranDateParts(new Date(instant));
    const projected = Date.UTC(
      parts.year,
      parts.month - 1,
      parts.day,
      parts.hour,
      parts.minute,
    );
    const adjustment = target - projected;
    instant += adjustment;
    if (adjustment === 0) break;
  }
  return new Date(instant).toISOString();
}

/**
 * Moves an instant to `targetDay` (YYYY-MM-DD) in Asia/Tehran while keeping
 * its Asia/Tehran hour and minute. Falls back to current time if invalid.
 */
export function shiftInstantToTehranDay(
  instant: string,
  targetDay: string,
): string {
  const parsed = new Date(instant);
  const source = Number.isNaN(parsed.getTime()) ? new Date() : parsed;
  const { hour, minute } = tehranDateParts(source);
  const [year = 1970, month = 1, day = 1] = targetDay.split("-").map(Number);
  return tehranWallTimeToInstant(year, month, day, hour, minute);
}

/**
 * Normalizes a stored purchase timestamp to an ISO-8601 UTC instant.
 * Legacy date-only values ("YYYY-MM-DD") map to noon in Asia/Tehran so the
 * calendar day stays stable. Invalid or empty values return "".
 */
export function normalizePurchaseInstant(
  value: string | null | undefined,
): string {
  const trimmed = value?.trim() ?? "";
  if (!trimmed) return "";
  if (CALENDAR_DAY.test(trimmed)) {
    const [year = 1970, month = 1, day = 1] = trimmed.split("-").map(Number);
    return tehranWallTimeToInstant(year, month, day, 12, 0);
  }
  const ms = Date.parse(trimmed);
  return Number.isNaN(ms) ? "" : new Date(ms).toISOString();
}

function isValidPurchaseInstant(value: string): boolean {
  const trimmed = value.trim();
  return ISO_INSTANT.test(trimmed) && !Number.isNaN(Date.parse(trimmed));
}

function sameMinute(a: string, b: string): boolean {
  return (
    Math.floor(Date.parse(a) / 60_000) === Math.floor(Date.parse(b) / 60_000)
  );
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
    accountId: expense.moneyAccountId ?? expense.accountId ?? "",
    providerId: expense.counterpartyPartyId ?? expense.providerId ?? "",
    personPartyId: expense.personPartyId ?? "",
    periodFrom: expense.periodFrom ?? "",
    periodTo: expense.periodTo ?? "",
    toMoneyAccountId: expense.toMoneyAccountId ?? "",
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
  const nextPurchaseAt = normalizePurchaseInstant(form.purchaseAt);
  const origPurchaseAt = normalizePurchaseInstant(original.purchaseAt);
  if (
    nextPurchaseAt &&
    (!origPurchaseAt || !sameMinute(nextPurchaseAt, origPurchaseAt))
  ) {
    body.purchase_at = nextPurchaseAt;
  }
  if (form.dueOn !== (original.dueOn ?? "")) {
    body.due_on = form.dueOn || null;
  }
  if (form.accountId !== (original.accountId ?? "")) {
    body.account_id = form.accountId || null;
  }
  if (form.providerId !== (original.providerId ?? "")) {
    body.provider_id = form.providerId || null;
  }
  if (form.siteId !== (original.siteId ?? "")) {
    body.site_id = form.siteId || null;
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
  if (!isValidPurchaseInstant(form.purchaseAt)) {
    errors.purchaseAt = "expenseEditDateRequired";
  }
  if (original.paid > 0 && !form.accountId) {
    errors.accountId = "expenseAccountRequired";
  }
  if (form.notes.trim().length > EXPENSE_NOTES_MAX) {
    errors.notes = "expenseEditNotesTooLong";
  }
  return errors;
}

/** Diff body for `PUT /api/v1/entries/:id` supporting out, in, and transfer entries. */
export function entryUpdateBody(
  original: Expense,
  form: ExpenseEditForm,
  category?: Pick<ExpenseCategory, "field_toggles"> | null,
): EntryUpdateBody {
  const body: EntryUpdateBody = { expected_version: original.version };
  const entryType = original.type ?? "out";
  const amount = expenseEditAmount(form);
  if (amount !== Math.round(original.amount)) body.amount = String(amount);

  const title = form.title.trim();
  if (title !== (original.title ?? "").trim()) body.title = title || null;

  const nextOccurredAt = normalizePurchaseInstant(form.purchaseAt);
  const origOccurredAt = normalizePurchaseInstant(original.purchaseAt);
  if (
    nextOccurredAt &&
    (!origOccurredAt || !sameMinute(nextOccurredAt, origOccurredAt))
  ) {
    body.occurred_at = nextOccurredAt;
  }

  const notes = form.notes.trim();
  if (notes !== (original.notes ?? "").trim()) body.notes = notes || null;

  const origAccountId = original.moneyAccountId ?? original.accountId ?? "";
  if (form.accountId !== origAccountId) {
    body.money_account_id = form.accountId || null;
  }

  if (entryType === "transfer") {
    if ((form.toMoneyAccountId ?? "") !== (original.toMoneyAccountId ?? "")) {
      body.to_money_account_id = form.toMoneyAccountId || null;
    }
    return body;
  }

  const vis = entryFieldVisibility(category, entryType);
  if (form.categoryId !== original.categoryId) {
    body.category_id = form.categoryId;
  }
  if (form.dueOn !== (original.dueOn ?? "")) {
    body.due_on = form.dueOn || null;
  }
  if (vis.counterparty !== "hidden") {
    const origCounterparty =
      original.counterpartyPartyId ?? original.providerId ?? "";
    if (form.providerId !== origCounterparty) {
      body.counterparty_party_id = form.providerId || null;
    }
  }
  if (vis.person !== "hidden") {
    if ((form.personPartyId ?? "") !== (original.personPartyId ?? "")) {
      body.person_party_id = form.personPartyId || null;
    }
  }
  if (vis.site !== "hidden") {
    if (form.siteId !== (original.siteId ?? "")) {
      body.site_id = form.siteId || null;
    }
  }
  if (vis.period !== "hidden") {
    if ((form.periodFrom ?? "") !== (original.periodFrom ?? "")) {
      body.period_from = form.periodFrom || null;
    }
    if ((form.periodTo ?? "") !== (original.periodTo ?? "")) {
      body.period_to = form.periodTo || null;
    }
  }

  return body;
}

export function entryEditHasChanges(
  original: Expense,
  form: ExpenseEditForm,
  category?: Pick<ExpenseCategory, "field_toggles"> | null,
): boolean {
  const { expected_version: _version, ...changes } = entryUpdateBody(
    original,
    form,
    category,
  );
  return Object.keys(changes).length > 0;
}

export function entryEditErrors(
  original: Expense,
  form: ExpenseEditForm,
  category?: Pick<ExpenseCategory, "field_toggles" | "nature"> | null,
  options?: { multiSite?: boolean },
): ExpenseEditErrors {
  const entryType = original.type ?? "out";
  if (entryType === "transfer") {
    const errors: ExpenseEditErrors = {};
    if (form.title.trim().length > EXPENSE_TITLE_MAX) {
      errors.title = "expenseEditTitleTooLong";
    }
    const amount = expenseEditAmount(form);
    if (amount <= 0) {
      errors.amount = "expenseEditAmountInvalid";
    }
    if (!isValidPurchaseInstant(form.purchaseAt)) {
      errors.purchaseAt = "expenseEditDateRequired";
    }
    if (!form.accountId) errors.accountId = "expenseAccountRequired";
    if (!form.toMoneyAccountId) {
      errors.toMoneyAccountId = "expenseAccountRequired";
    } else if (form.accountId && form.toMoneyAccountId === form.accountId) {
      errors.toMoneyAccountId = "transferAccountsMustDiffer";
    }
    if (form.notes.trim().length > EXPENSE_NOTES_MAX) {
      errors.notes = "expenseEditNotesTooLong";
    }
    return errors;
  }

  const errors = expenseEditErrors(original, form);
  const vis = entryFieldVisibility(category, entryType);
  const hasAttachments =
    (original.attachments?.length ?? 0) > 0 ||
    (original.attachmentCount ?? 0) > 0 ||
    Boolean(original.originalFilename);
  const coreErrors = entryCoreFieldErrors(category, {
    hasCounterparty: Boolean(form.providerId),
    hasPerson: Boolean(form.personPartyId),
    hasSite: Boolean(form.siteId),
    hasAttachment: hasAttachments || original.hasReceipt === true,
    periodFrom: form.periodFrom ?? "",
    periodTo: form.periodTo ?? "",
    multiSite: Boolean(options?.multiSite),
  });
  if (vis.counterparty !== "hidden" && coreErrors.counterparty) {
    errors.providerId = coreErrors.counterparty;
  }
  if (vis.person !== "hidden" && coreErrors.person) {
    errors.personPartyId = coreErrors.person;
  }
  if (vis.site !== "hidden" && coreErrors.site) {
    errors.siteId = coreErrors.site;
  }
  if (vis.period !== "hidden" && coreErrors.period) {
    errors.periodFrom = coreErrors.period;
  }
  return errors;
}
