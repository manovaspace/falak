import type { ExpenseCategory } from "@falak/core/api/generated";
import { entryCoreFieldErrors, entryFieldVisibility } from "../entry-rules";
import type { Expense } from "../store";
import {
  EXPENSE_NOTES_MAX,
  EXPENSE_TITLE_MAX,
  type ExpenseEditErrors,
  type ExpenseEditForm,
  expenseEditAmount,
} from "./form";

const ISO_INSTANT =
  /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(:\d{2}(\.\d+)?)?(Z|[+-]\d{2}:\d{2})$/;

function isValidPurchaseInstant(value: string): boolean {
  const trimmed = value.trim();
  return ISO_INSTANT.test(trimmed) && !Number.isNaN(Date.parse(trimmed));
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
  if (vis.attachment !== "hidden" && coreErrors.attachment) {
    errors.attachment = coreErrors.attachment;
  }
  if (vis.period !== "hidden" && coreErrors.period) {
    errors.periodFrom = coreErrors.period;
  }
  if (
    category?.field_toggles?.item_lines === "required" &&
    (original.lines?.length ?? 0) === 0
  ) {
    errors.itemLines = "entryCoreFieldRequired";
  }
  return errors;
}
