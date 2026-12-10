import type { MessageKey } from "./i18n";
import type { IconName } from "./icon-name";
import type { Expense } from "./store";

/** Tone classes for the row-level status badge; one badge per row. */
export const EXPENSE_ROW_STATUS_CLASSES = {
  success: "bg-status-success/10 text-success-ink border-status-success/30",
  warning: "bg-status-warning/15 text-status-warning border-status-warning/30",
  danger: "bg-status-danger/10 text-status-danger border-status-danger/30",
  muted: "bg-muted text-muted-foreground border-border",
} as const;

/** Tone classes for the detail sheet's status pill. */
export const EXPENSE_DETAIL_STATUS_CLASSES = {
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
    className: EXPENSE_DETAIL_STATUS_CLASSES.success,
  },
  partial: {
    icon: "statusPartial",
    labelKey: "statusPartial",
    variant: "secondary",
    className: EXPENSE_DETAIL_STATUS_CLASSES.warning,
  },
  unpaid: {
    icon: "statusUnpaid",
    labelKey: "statusUnpaid",
    variant: "secondary",
    className: EXPENSE_DETAIL_STATUS_CLASSES.muted,
  },
  overdue: {
    icon: "warning",
    labelKey: "expenseStatusOverdue",
    variant: "secondary",
    className: EXPENSE_DETAIL_STATUS_CLASSES.danger,
  },
  void: {
    icon: "statusVoid",
    labelKey: "voidedBadge",
    variant: "outline",
    className: "border-border text-muted-foreground",
  },
};

export type ExpenseStatusTone = keyof typeof EXPENSE_ROW_STATUS_CLASSES;

type StatusCopy = {
  labelKey: MessageKey;
  tone: ExpenseStatusTone;
};

/** Row badge copy: overdue first, then paid, partial, unpaid. */
export function expenseRowStatus(
  expense: Pick<Expense, "status" | "isOverdue">,
): StatusCopy {
  if (expense.isOverdue)
    return { labelKey: "expenseStatusOverdue", tone: "danger" };
  if (expense.status === "paid") {
    return { labelKey: "expenseStatusPaid", tone: "success" };
  }
  if (expense.status === "partial") {
    return { labelKey: "expenseStatusPartial", tone: "warning" };
  }
  return { labelKey: "expenseStatusUnpaid", tone: "muted" };
}

/** Detail-sheet status pill; the sheet does not repeat the overdue badge. */
export function expenseDetailStatus(
  expense: Pick<Expense, "status"> & Partial<Pick<Expense, "isOverdue">>,
): StatusCopy {
  if (expense.isOverdue) {
    return { labelKey: "expenseStatusOverdue", tone: "danger" };
  }
  if (expense.status === "paid") {
    return { labelKey: "statusPaid", tone: "success" };
  }
  if (expense.status === "partial") {
    return { labelKey: "statusPartial", tone: "warning" };
  }
  return { labelKey: "statusUnpaid", tone: "muted" };
}
