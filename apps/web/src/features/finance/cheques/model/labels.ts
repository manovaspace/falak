import type { ChequeDirection, ChequeStatus } from "@falak/core/api/generated";
import type { MessageKey } from "../../../../lib/i18n/messages";

export const STATUS_LABEL_KEYS: Record<ChequeStatus, MessageKey> = {
  drafted: "chequesStatusDrafted",
  registered: "chequesStatusRegistered",
  delivered: "chequesStatusDelivered",
  received: "chequesStatusReceived",
  confirmed: "chequesStatusConfirmed",
  deposited: "chequesStatusDeposited",
  cleared: "chequesStatusCleared",
  bounced: "chequesStatusBounced",
  transferred: "chequesStatusTransferred",
  cancelled: "chequesStatusCancelled",
  returned: "chequesStatusReturned",
};

export type ChequeTone = "neutral" | "success" | "warning" | "danger";

/** Tone of the status badge: money that moved is green, failed or ended is red. */
export function statusTone(status: ChequeStatus): ChequeTone {
  switch (status) {
    case "cleared":
    case "deposited":
    case "confirmed":
      return "success";
    case "bounced":
    case "cancelled":
    case "returned":
      return "danger";
    case "delivered":
    case "registered":
      return "warning";
    default:
      return "neutral";
  }
}

export function directionLabelKey(direction: ChequeDirection): MessageKey {
  return direction === "received"
    ? "chequesDirectionReceived"
    : "chequesDirectionIssued";
}
