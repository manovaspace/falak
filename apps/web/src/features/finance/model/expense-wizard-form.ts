import type {
  ClosedPaymentMethod,
  MoneyAccountKind,
} from "@falak/core/api/generated";
import { z } from "zod";
import {
  type CreateEntryKind,
  entryCoreFieldErrors,
  validateTransferInput,
} from "../../../lib/entry-rules";
import type { MessageKey } from "../../../lib/i18n";
import type { ErrorCopy } from "../../../shared/errors";
import type { ExpenseCategory } from "./categories";
import { digitsToNumber } from "./expense-wizard";

export const WIZARD_PAYMENT_METHODS = [
  "cash",
  "bank_transfer",
  "card_on_pos",
  "other",
] as const satisfies readonly ClosedPaymentMethod[];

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
    return "card_on_pos";
  }
  return "other";
}

export type ExpenseWizardFormValues = {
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

export type ExpenseWizardValidationContext = {
  entryType: CreateEntryKind;
  selectedCategory:
    | Pick<ExpenseCategory, "field_toggles" | "nature">
    | undefined;
  hasAttachment: boolean;
  multiSite: boolean;
};

export type ExpenseWizardFieldErrors = Partial<
  Record<keyof ExpenseWizardFormValues | "attachment", MessageKey>
>;

/** Initial form values for a blank ExpenseWizard. */
export function expenseWizardFormDefaults(
  categories: readonly ExpenseCategory[] = [],
  now: () => string = () => new Date().toISOString(),
): ExpenseWizardFormValues {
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
 * Pure field-level validation for the ExpenseWizard details step. Every message
 * is a `MessageKey` from `lib/i18n`.
 */
export function expenseWizardFieldErrors(
  values: ExpenseWizardFormValues,
  context: ExpenseWizardValidationContext,
): ExpenseWizardFieldErrors {
  const { entryType, selectedCategory, hasAttachment, multiSite } = context;
  const parsedAmount = digitsToNumber(values.amount);
  const errors: ExpenseWizardFieldErrors = {};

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
    errors.amount = "expenseEditAmountInvalid";
  }
  if (!values.categoryId) {
    errors.categoryId = "expenseEditCategoryRequired";
  }
  if (parsedPaid > parsedAmount) {
    errors.paidAmount = "expensePaidExceedsTotal";
  }
  if (parsedPaid > 0 && !values.accountId) {
    errors.accountId = "expenseAccountRequired";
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
 * Zod schema for ExpenseWizard, delegating validation to `expenseWizardFieldErrors`
 * so every issue carries its localized `MessageKey`.
 */
export function expenseWizardFormSchema(
  context:
    | ExpenseWizardValidationContext
    | (() => ExpenseWizardValidationContext),
): z.ZodType<ExpenseWizardFormValues> {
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
      const errors = expenseWizardFieldErrors(values, resolveContext());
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
export const EXPENSE_WIZARD_SERVER_ERRORS: ErrorCopy<MessageKey> = {
  codes: new Map<string, MessageKey>([
    ["payment_account_required", "expenseAccountRequired"],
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
