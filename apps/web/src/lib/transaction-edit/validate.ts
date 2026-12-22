import type { TransactionCategory } from "../api-types";
import { entryCoreFieldErrors, entryFieldVisibility } from "../entry-rules";
import type { Transaction } from "../store";
import {
  TRANSACTION_NOTES_MAX,
  TRANSACTION_TITLE_MAX,
  type TransactionEditErrors,
  type TransactionEditForm,
  transactionEditAmount,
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
export function transactionEditErrors(
  original: Transaction,
  form: TransactionEditForm,
): TransactionEditErrors {
  const errors: TransactionEditErrors = {};
  if (form.title.trim().length > TRANSACTION_TITLE_MAX) {
    errors.title = "transactionEditTitleTooLong";
  }
  const amount = transactionEditAmount(form);
  if (amount <= 0) {
    errors.amount = "transactionEditAmountInvalid";
  } else if (amount < original.paid) {
    errors.amount = "transactionEditAmountBelowPaid";
  }
  if (!form.categoryId) errors.categoryId = "transactionEditCategoryRequired";
  if (!isValidPurchaseInstant(form.purchaseAt)) {
    errors.purchaseAt = "transactionEditDateRequired";
  }
  if (original.paid > 0 && !form.accountId) {
    errors.accountId = "transactionAccountRequired";
  }
  if (form.notes.trim().length > TRANSACTION_NOTES_MAX) {
    errors.notes = "transactionEditNotesTooLong";
  }
  return errors;
}

export function entryEditErrors(
  original: Transaction,
  form: TransactionEditForm,
  category?: Pick<TransactionCategory, "field_toggles" | "nature"> | null,
  options?: { multiSite?: boolean },
): TransactionEditErrors {
  const entryType = original.type ?? "out";
  if (entryType === "transfer") {
    const errors: TransactionEditErrors = {};
    if (form.title.trim().length > TRANSACTION_TITLE_MAX) {
      errors.title = "transactionEditTitleTooLong";
    }
    const amount = transactionEditAmount(form);
    if (amount <= 0) {
      errors.amount = "transactionEditAmountInvalid";
    }
    if (!isValidPurchaseInstant(form.purchaseAt)) {
      errors.purchaseAt = "transactionEditDateRequired";
    }
    if (!form.accountId) errors.accountId = "transactionAccountRequired";
    if (!form.toMoneyAccountId) {
      errors.toMoneyAccountId = "transactionAccountRequired";
    } else if (form.accountId && form.toMoneyAccountId === form.accountId) {
      errors.toMoneyAccountId = "transferAccountsMustDiffer";
    }
    if (form.notes.trim().length > TRANSACTION_NOTES_MAX) {
      errors.notes = "transactionEditNotesTooLong";
    }
    return errors;
  }

  const errors = transactionEditErrors(original, form);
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
