import type { ChequeDirection } from "@falak/core/api/generated";
import type { MessageKey } from "../../../../lib/i18n/messages";

/** One footer button: the transition kind the API allowed, and its label. */
export type ChequeActionButton = {
  kind: string;
  labelKey: MessageKey;
};

const SHARED_LABELS: Record<string, MessageKey> = {
  register: "chequesActionRegister",
  deliver: "chequesActionDeliver",
  confirm: "chequesActionConfirm",
  deposit: "chequesActionDeposit",
  bounce: "chequesActionBounce",
  transfer: "chequesActionTransfer",
  cancel: "chequesActionCancel",
  return: "chequesActionReturn",
  reverse_bounce: "chequesActionReverseBounce",
};

/**
 * The label of one allowed transition, by direction. `clear` reads as
 * "cleared" on an issued cheque and "collected" on a received one. Returns null
 * for a kind this screen does not know, so the caller drops it.
 */
export function actionLabelKey(
  direction: ChequeDirection,
  kind: string,
): MessageKey | null {
  if (kind === "clear") {
    return direction === "received"
      ? "chequesActionClearReceived"
      : "chequesActionClearIssued";
  }
  return SHARED_LABELS[kind] ?? null;
}

/**
 * Maps `allowed_actions` from the API to footer buttons, in the order the API
 * sent them. The UI never decides an action itself. Unknown kinds are
 * dropped, and a repeated kind shows once.
 */
export function chequeActionButtons(
  allowedActions: readonly string[],
  direction: ChequeDirection,
): ChequeActionButton[] {
  const seen = new Set<string>();
  const buttons: ChequeActionButton[] = [];
  for (const kind of allowedActions) {
    if (seen.has(kind)) continue;
    const labelKey = actionLabelKey(direction, kind);
    if (!labelKey) continue;
    seen.add(kind);
    buttons.push({ kind, labelKey });
  }
  return buttons;
}

/**
 * The footer shows the first allowed action as its primary button. The rest
 * sit in the «more actions» menu (layout: m4-layouts/cheques-register).
 */
export function splitActions(buttons: readonly ChequeActionButton[]): {
  primary: ChequeActionButton | null;
  more: ChequeActionButton[];
} {
  const [primary = null, ...more] = buttons;
  return { primary, more };
}
