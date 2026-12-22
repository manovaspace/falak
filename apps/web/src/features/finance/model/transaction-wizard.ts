import type { CreateEntryKind } from "../../../lib/entry-rules";

export const MAX_FILE_BYTES = 10 * 1024 * 1024; // 10 MiB
// The API accepts JPEG, PNG and PDF only.
export const ACCEPTED_TYPES = ["image/jpeg", "image/png", "application/pdf"];

/** Whole Toman from the digits PriceInput keeps; 0 when empty. */
export function digitsToNumber(value: string): number {
  return Number.parseInt(value.replace(/\D/g, ""), 10) || 0;
}

/** The i18n key that says why a receipt file is refused, or null when it is accepted. */
export function transactionFileError(file: {
  size: number;
  type: string;
}): "transactionFileTooLarge" | "transactionFileType" | null {
  if (file.size > MAX_FILE_BYTES) return "transactionFileTooLarge";
  if (!ACCEPTED_TYPES.includes(file.type)) return "transactionFileType";
  return null;
}

/**
 * Verifies the leading magic bytes of a file match JPEG, PNG, or PDF so
 * renamed or corrupted files fail fast before upload.
 */
export async function hasAcceptedFileMagicBytes(file: Blob): Promise<boolean> {
  if (
    typeof file.slice !== "function" ||
    typeof file.arrayBuffer !== "function"
  ) {
    return true;
  }
  const header = new Uint8Array(await file.slice(0, 8).arrayBuffer());
  if (header.length < 4) return false;
  // JPEG: FF D8 FF
  if (header[0] === 0xff && header[1] === 0xd8 && header[2] === 0xff) {
    return true;
  }
  // PNG: 89 50 4E 47
  if (
    header[0] === 0x89 &&
    header[1] === 0x50 &&
    header[2] === 0x4e &&
    header[3] === 0x47
  ) {
    return true;
  }
  // PDF: %PDF-
  if (
    header.length >= 5 &&
    header[0] === 0x25 &&
    header[1] === 0x50 &&
    header[2] === 0x44 &&
    header[3] === 0x46 &&
    header[4] === 0x2d
  ) {
    return true;
  }
  return false;
}

/** Whether the fields step can submit; transfers check their own errors. */
export function canSubmitTransactionStep({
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
