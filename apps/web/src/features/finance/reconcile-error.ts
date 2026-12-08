import type { MessageKey } from "../../lib/i18n";
import { errorCopyKey } from "../../shared/errors";

const RECONCILE_ERROR_CODES = new Map<string, MessageKey>([
  ["money_account_tip_box_reconcile_forbidden", "reconcileTipBoxForbidden"],
]);

/** Localized copy for a failed reconciliation, chosen by machine code or status; never the server's English text. */
export function reconcileErrorKey(error: unknown): MessageKey {
  return errorCopyKey<MessageKey>(error, {
    codes: RECONCILE_ERROR_CODES,
    status: { 403: "reconcileForbidden" },
    fallback: "reconcileSaveFailed",
  });
}
