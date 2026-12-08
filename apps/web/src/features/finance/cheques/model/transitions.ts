import { apiErrorCode } from "@falak/core";
import type { MessageKey } from "../../../../lib/i18n/messages";

const TRANSITION_ERROR_KEYS: Record<string, MessageKey> = {
  cheque_invalid_transition: "chequesStateChanged",
  version_conflict: "chequesVersionConflict",
  cheque_duplicate_sayad_id: "chequesDuplicateSayad",
  cheque_sayad_id_required: "chequesSayadRequired",
  reason_required: "chequesReasonRequired",
  cheque_owner_required: "chequesOwnerOnly",
  cheque_bank_fee_category_not_found: "chequesNoFeeCategory",
  cheque_certificate_attachment_invalid: "chequesCertInvalid",
  period_closed: "chequesPeriodClosed",
};

/** Maps a cheque transition API error to its localized message key. */
export function transitionErrorKey(error: unknown): MessageKey {
  const code = apiErrorCode(error);
  if (code && code in TRANSITION_ERROR_KEYS) {
    return TRANSITION_ERROR_KEYS[code] as MessageKey;
  }
  return "chequesTransitionFailed";
}

/** Normalizes Persian/Arabic-Indic digits and checks for a 16-digit Sayad ID. */
export function normalizeDigits(raw: string): string {
  return raw
    .replace(/[\u06F0-\u06F9]/g, (d) => String(d.charCodeAt(0) - 0x06f0))
    .replace(/[\u0660-\u0669]/g, (d) => String(d.charCodeAt(0) - 0x0660))
    .trim();
}

export function isValidSayad16(raw: string): boolean {
  return /^\d{16}$/.test(normalizeDigits(raw));
}
