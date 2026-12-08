import type { MessageKey } from "../../../lib/i18n";
import { type ErrorCopy, errorCopyKey } from "../../../shared/errors";

/** Copy for the sales refusals, by machine code. The English server text is never shown. */
const SALES_ERROR_COPY: ErrorCopy<SalesErrorKey> = {
  codes: new Map<string, SalesErrorKey>([
    ["sales_day_close_already_exists", "dayCloseDuplicate"],
    ["sales_day_close_version_conflict", "dayCloseVersionConflict"],
    ["sales_day_close_already_closed", "dayCloseAlreadyClosed"],
    ["sales_day_close_already_open", "dayCloseFailed"],
    [
      "sales_day_close_difference_note_required",
      "dayCloseDifferenceNoteRequired",
    ],
    ["sales_day_close_not_found", "dayCloseNotFound"],
    ["sales_day_close_invalid_payment_method", "dayCloseInvalid"],
    ["sales_payment_method_account_missing", "dayCloseMissingMapping"],
    ["sales_cash_box_not_found", "dayCloseBoxMissing"],
    ["sales_tip_box_not_found", "dayCloseBoxMissing"],
  ]),
  status: { 409: "dayCloseVersionConflict", 400: "dayCloseInvalid" },
  fallback: "dayCloseFailed",
};

export type SalesErrorKey =
  | "dayCloseDuplicate"
  | "dayCloseVersionConflict"
  | "dayCloseAlreadyClosed"
  | "dayCloseDifferenceNoteRequired"
  | "dayCloseNotFound"
  | "dayCloseInvalid"
  | "dayCloseMissingMapping"
  | "dayCloseBoxMissing"
  | "dayCloseFailed";

/** Localized copy key for a failed day close call; shared refusals (scope, plan) keep their own keys. */
export function salesErrorKey(error: unknown): MessageKey {
  return errorCopyKey(error, SALES_ERROR_COPY) as MessageKey;
}

/** The machine code of a refusal, or null; used to pick the 409 branch that needs a reload. */
export function isVersionConflict(error: unknown): boolean {
  return salesErrorKey(error) === "dayCloseVersionConflict";
}
