import type { CreateEntryKind } from "../../../lib/entry-rules";

export const MAX_FILE_BYTES = 10 * 1024 * 1024; // 10 MiB
// The API accepts JPEG, PNG and PDF only.
export const ACCEPTED_TYPES = ["image/jpeg", "image/png", "application/pdf"];

/** Whole Toman from the digits PriceInput keeps; 0 when empty. */
export function digitsToNumber(value: string): number {
  return Number.parseInt(value.replace(/\D/g, ""), 10) || 0;
}

/** The i18n key that says why a receipt file is refused, or null when it is accepted. */
export function expenseFileError(file: {
  size: number;
  type: string;
}): "expenseFileTooLarge" | "expenseFileType" | null {
  if (file.size > MAX_FILE_BYTES) return "expenseFileTooLarge";
  if (!ACCEPTED_TYPES.includes(file.type)) return "expenseFileType";
  return null;
}

/** Whether the fields step can submit; transfers check their own errors. */
export function canSubmitExpenseStep({
  entryType,
  transferErrors,
  coreErrors,
  parsedAmount,
  categoryId,
  paidExceedsTotal,
  parsedPaid,
  accountId,
}: {
  entryType: CreateEntryKind;
  transferErrors: object;
  coreErrors: object;
  parsedAmount: number;
  categoryId: string;
  paidExceedsTotal: boolean;
  parsedPaid: number;
  accountId: string;
}): boolean {
  return entryType === "transfer"
    ? Object.keys(transferErrors).length === 0
    : Boolean(
        parsedAmount > 0 &&
          categoryId &&
          !paidExceedsTotal &&
          (parsedPaid === 0 || accountId) &&
          Object.keys(coreErrors).length === 0,
      );
}
