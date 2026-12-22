import type { MessageKey } from "./i18n";
import type { IconName } from "./icon-name";
import type { Transaction } from "./store";

/** Tone classes for the detail sheet's status pill. */
export const TRANSACTION_DETAIL_STATUS_CLASSES = {
  success: "bg-status-success/10 text-success-ink",
  warning: "bg-status-warning/10 text-warning-ink",
  danger: "bg-status-danger/10 text-danger-ink",
  muted: "bg-muted text-muted-foreground",
} as const;

export type EntryStatusPillMeta = {
  icon: IconName;
  labelKey: MessageKey;
  variant: "secondary" | "outline";
  className: string;
};

export type EntryStatusPillState =
  | "paid"
  | "partial"
  | "unpaid"
  | "overdue"
  | "void";

/** Visual metadata (icon, copy key, badge variant, and token classes) for row and detail status pills. */
export const ENTRY_STATUS_PILL_META: Record<
  EntryStatusPillState,
  EntryStatusPillMeta
> = {
  paid: {
    icon: "check",
    labelKey: "statusPaid",
    variant: "secondary",
    className: TRANSACTION_DETAIL_STATUS_CLASSES.success,
  },
  partial: {
    icon: "statusPartial",
    labelKey: "statusPartial",
    variant: "secondary",
    className: TRANSACTION_DETAIL_STATUS_CLASSES.warning,
  },
  unpaid: {
    icon: "statusUnpaid",
    labelKey: "statusUnpaid",
    variant: "secondary",
    className: TRANSACTION_DETAIL_STATUS_CLASSES.muted,
  },
  overdue: {
    icon: "warning",
    labelKey: "transactionStatusOverdue",
    variant: "secondary",
    className: TRANSACTION_DETAIL_STATUS_CLASSES.danger,
  },
  void: {
    icon: "statusVoid",
    labelKey: "voidedBadge",
    variant: "outline",
    className: "border-border text-muted-foreground",
  },
};

export type TransactionStatusTone =
  keyof typeof TRANSACTION_DETAIL_STATUS_CLASSES;

type StatusCopy = {
  labelKey: MessageKey;
  tone: TransactionStatusTone;
};

/** Detail-sheet status pill; the sheet does not repeat the overdue badge. */
export function transactionDetailStatus(
  transaction: Pick<Transaction, "status"> &
    Partial<Pick<Transaction, "isOverdue">>,
): StatusCopy {
  if (transaction.isOverdue) {
    return { labelKey: "transactionStatusOverdue", tone: "danger" };
  }
  if (transaction.status === "paid") {
    return { labelKey: "statusPaid", tone: "success" };
  }
  if (transaction.status === "partial") {
    return { labelKey: "statusPartial", tone: "warning" };
  }
  return { labelKey: "statusUnpaid", tone: "muted" };
}
