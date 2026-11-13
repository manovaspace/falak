import type { MessageKey } from "./i18n";
import type { Receipt } from "./store";

/** Tone classes for the row-level status badge; one badge per row. */
export const RECEIPT_ROW_STATUS_CLASSES = {
  success: "bg-status-success/10 text-success-ink border-status-success/30",
  warning: "bg-status-warning/15 text-status-warning border-status-warning/30",
  danger: "bg-status-danger/10 text-status-danger border-status-danger/30",
  muted: "bg-muted text-muted-foreground border-border",
} as const;

/** Tone classes for the detail sheet's status pill. */
export const RECEIPT_DETAIL_STATUS_CLASSES = {
  success: "bg-status-success/10 text-success-ink",
  warning: "bg-status-warning/10 text-status-warning",
  danger: "bg-status-danger/10 text-status-danger",
  muted: "bg-muted text-muted-foreground",
} as const;

export type ReceiptStatusTone = keyof typeof RECEIPT_ROW_STATUS_CLASSES;

type StatusCopy = {
  labelKey: MessageKey;
  tone: ReceiptStatusTone;
};

/** Row badge copy: overdue first, then paid, partial, unpaid. */
export function receiptRowStatus(
  receipt: Pick<Receipt, "status" | "isOverdue">,
): StatusCopy {
  if (receipt.isOverdue)
    return { labelKey: "receiptStatusOverdue", tone: "danger" };
  if (receipt.status === "paid") {
    return { labelKey: "receiptStatusPaid", tone: "success" };
  }
  if (receipt.status === "partial") {
    return { labelKey: "receiptStatusPartial", tone: "warning" };
  }
  return { labelKey: "receiptStatusUnpaid", tone: "muted" };
}

/** Detail-sheet status pill; the sheet does not repeat the overdue badge. */
export function receiptDetailStatus(
  receipt: Pick<Receipt, "status"> & Partial<Pick<Receipt, "isOverdue">>,
): StatusCopy {
  if (receipt.isOverdue) {
    return { labelKey: "receiptStatusOverdue", tone: "danger" };
  }
  if (receipt.status === "paid") {
    return { labelKey: "statusPaid", tone: "success" };
  }
  if (receipt.status === "partial") {
    return { labelKey: "statusPartial", tone: "warning" };
  }
  return { labelKey: "statusUnpaid", tone: "muted" };
}
