import type { EntryInstallmentInput } from "@falak/core/api/generated";
import type { MessageKey } from "../../../lib/i18n";
import { digitsToNumber } from "./transaction-wizard";

export type WizardInstallmentDraft = {
  id: string;
  dueOn: string;
  amount: string;
};

export type WizardInstallmentValidation = {
  hasErrors: boolean;
  errorKey?: MessageKey;
  sumToman: number;
};

const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;

/** Validates the optional installment schedule against the entry total. */
export function validateWizardInstallments(
  rows: readonly WizardInstallmentDraft[],
  options: {
    enabled: boolean;
    showInstallments: boolean;
    parsedAmount: number;
  },
): WizardInstallmentValidation {
  if (!options.enabled || !options.showInstallments) {
    return { hasErrors: false, sumToman: 0 };
  }
  if (rows.length === 0) {
    return {
      hasErrors: true,
      errorKey: "installmentInvalidRow",
      sumToman: 0,
    };
  }
  let sumToman = 0;
  for (const row of rows) {
    const amt = digitsToNumber(row.amount);
    if (!DATE_RE.test(row.dueOn.trim()) || amt <= 0) {
      return {
        hasErrors: true,
        errorKey: "installmentInvalidRow",
        sumToman,
      };
    }
    sumToman += amt;
  }
  if (options.parsedAmount <= 0 || sumToman !== options.parsedAmount) {
    return {
      hasErrors: true,
      errorKey: "installmentSumMismatch",
      sumToman,
    };
  }
  return { hasErrors: false, sumToman };
}

/** Converts valid wizard installment drafts into API `EntryInstallmentInput[]`. */
export function wizardInstallmentsToInput(
  rows: readonly WizardInstallmentDraft[],
): EntryInstallmentInput[] {
  return rows.map((row, idx) => ({
    installment_no: idx + 1,
    due_on: row.dueOn.trim(),
    amount_minor_units: String(digitsToNumber(row.amount) * 10),
  }));
}
