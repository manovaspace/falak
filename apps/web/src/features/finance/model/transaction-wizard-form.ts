import type { MoneyAccountKind } from "@falak/core/api/generated";
import { z } from "zod";
import {
  type CreateEntryKind,
  entryCoreFieldErrors,
  validateTransferInput,
} from "../../../lib/entry-rules";
import type { MessageKey } from "../../../lib/i18n";
import { NON_CHEQUE_PAYMENT_METHODS } from "../../../lib/payment-rules";
import type { ErrorCopy } from "../../../shared/errors";
import type { TransactionCategory } from "./categories";
import { digitsToNumber } from "./transaction-wizard";

export const WIZARD_PAYMENT_METHODS = NON_CHEQUE_PAYMENT_METHODS;

export type WizardPaymentMethod = (typeof WIZARD_PAYMENT_METHODS)[number];

/** Derives the default wizard payment method from a money account's kind. */
export function defaultPaymentMethodForAccountKind(
  kind?: MoneyAccountKind | string | null,
): WizardPaymentMethod {
  if (kind === "cash_box" || kind === "petty_cash" || kind === "cash") {
    return "cash";
  }
  if (kind === "bank_account" || kind === "bank") {
    return "bank_transfer";
  }
  if (kind === "bank_card" || kind === "pos_terminal" || kind === "card") {
    return "card_to_card";
  }
  return "other";
}

export type TransactionWizardFormValues = {
  amount: string;
  categoryId: string;
  title: string;
  purchaseAt: string;
  accountId: string;
  toMoneyAccountId: string;
  providerId: string;
  personPartyId: string;
  periodFrom: string;
  periodTo: string;
  siteId: string;
  paidAmount: string;
  paidAll: boolean;
  paymentMethod: WizardPaymentMethod;
  paidAt: string;
  dueOn: string;
  referenceNo: string;
  notes: string;
};

export type TransactionWizardValidationContext = {
  entryType: CreateEntryKind;
  selectedCategory:
    | Pick<TransactionCategory, "field_toggles" | "nature">
    | undefined;
  hasAttachment: boolean;
  multiSite: boolean;
};

export type TransactionWizardFieldErrors = Partial<
  Record<keyof TransactionWizardFormValues | "attachment", MessageKey>
>;

/** Initial form values for a blank TransactionWizard. */
export function transactionWizardFormDefaults(
  categories: readonly TransactionCategory[] = [],
  now: () => string = () => new Date().toISOString(),
): TransactionWizardFormValues {
  const purchaseAt = now();
  return {
    amount: "",
    categoryId: categories[0]?.id || "",
    title: "",
    purchaseAt,
    accountId: "",
    toMoneyAccountId: "",
    providerId: "",
    personPartyId: "",
    periodFrom: "",
    periodTo: "",
    siteId: "",
    paidAmount: "",
    paidAll: false,
    paymentMethod: "cash",
    paidAt: purchaseAt,
    dueOn: "",
    referenceNo: "",
    notes: "",
  };
}

/**
 * Pure field-level validation for the TransactionWizard details step. Every message
 * is a `MessageKey` from `lib/i18n`.
 */
export function transactionWizardFieldErrors(
  values: TransactionWizardFormValues,
  context: TransactionWizardValidationContext,
): TransactionWizardFieldErrors {
  const { entryType, selectedCategory, hasAttachment, multiSite } = context;
  const parsedAmount = digitsToNumber(values.amount);
  const errors: TransactionWizardFieldErrors = {};

  if (entryType === "transfer") {
    const transfer = validateTransferInput({
      fromAccountId: values.accountId,
      toAccountId: values.toMoneyAccountId,
      amount: parsedAmount,
      occurredAt: values.purchaseAt,
    });
    if (transfer.fromAccountId) errors.accountId = transfer.fromAccountId;
    if (transfer.toAccountId) errors.toMoneyAccountId = transfer.toAccountId;
    if (transfer.amount) errors.amount = transfer.amount;
    if (transfer.occurredAt) errors.purchaseAt = transfer.occurredAt;
    return errors;
  }

  const paidDigits = values.paidAll ? values.amount : values.paidAmount;
  const parsedPaid = digitsToNumber(paidDigits);

  if (parsedAmount <= 0) {
    errors.amount = "transactionEditAmountInvalid";
  }
  if (!values.categoryId) {
    errors.categoryId = "transactionEditCategoryRequired";
  }
  if (parsedPaid > parsedAmount) {
    errors.paidAmount = "transactionPaidExceedsTotal";
  }
  if (parsedPaid > 0 && !values.accountId) {
    errors.accountId = "transactionAccountRequired";
  }

  const core = entryCoreFieldErrors(selectedCategory, {
    hasCounterparty: Boolean(values.providerId),
    hasPerson: Boolean(values.personPartyId),
    hasSite: Boolean(values.siteId),
    hasAttachment,
    periodFrom: values.periodFrom,
    periodTo: values.periodTo,
    multiSite,
  });
  if (core.counterparty) errors.providerId = core.counterparty;
  if (core.person) errors.personPartyId = core.person;
  if (core.site) errors.siteId = core.site;
  if (core.period) errors.periodFrom = core.period;
  if (core.attachment) errors.attachment = core.attachment;
  return errors;
}

/**
 * Zod schema for TransactionWizard, delegating validation to `transactionWizardFieldErrors`
 * so every issue carries its localized `MessageKey`.
 */
export function transactionWizardFormSchema(
  context:
    | TransactionWizardValidationContext
    | (() => TransactionWizardValidationContext),
): z.ZodType<TransactionWizardFormValues> {
  const resolveContext =
    typeof context === "function" ? context : () => context;

  return z
    .object({
      amount: z.string(),
      categoryId: z.string(),
      title: z.string(),
      purchaseAt: z.string(),
      accountId: z.string(),
      toMoneyAccountId: z.string(),
      providerId: z.string(),
      personPartyId: z.string(),
      periodFrom: z.string(),
      periodTo: z.string(),
      siteId: z.string(),
      paidAmount: z.string(),
      paidAll: z.boolean(),
      paymentMethod: z.enum(WIZARD_PAYMENT_METHODS),
      paidAt: z.string(),
      dueOn: z.string(),
      referenceNo: z.string(),
      notes: z.string(),
    })
    .superRefine((values, ctx) => {
      const errors = transactionWizardFieldErrors(values, resolveContext());
      for (const [key, message] of Object.entries(errors)) {
        if (!message) continue;
        ctx.addIssue({
          code: "custom",
          path: key === "attachment" ? ["root"] : [key],
          message,
        });
      }
    });
}

/** Server error copy mapping passed to `applyServerErrors` on wizard submit failure. */
export const TRANSACTION_WIZARD_SERVER_ERRORS: ErrorCopy<MessageKey> = {
  codes: new Map<string, MessageKey>([
    ["payment_account_required", "transactionAccountRequired"],
    ["duplicate_reference_no", "duplicateReferenceNoError"],
    ["expense_core_field_required", "entryCoreFieldRequired"],
    ["expense_core_field_hidden", "entryCoreFieldHidden"],
    ["period_closed", "entryPeriodClosedError"],
    ["entry_owner_party_required", "entryOwnerPartyRequiredError"],
    ["module_not_enabled", "purchaseModuleNotEnabledError"],
    ["expense_lines_disabled", "purchaseLinesDisabledError"],
    ["expense_line_invalid", "purchaseLineInvalidError"],
    ["expense_line_item_unavailable", "purchaseLineItemUnavailableError"],
    ["storage_mismatch", "storageMismatch"],
    ["location_not_found", "purchaseLocationNotFoundError"],
    ["item_not_found", "purchaseItemNotFoundError"],
  ]),
  status: {
    409: "actionConflict",
    400: "actionInvalid",
  },
  fallback: "actionFailedFallback",
};
