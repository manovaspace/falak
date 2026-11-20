"use client";

import { useEffect, useState } from "react";
import { useI18n } from "../../lib/i18n";
import type { Expense, ExpensePayment } from "../../lib/store";
import { useSavedNotice } from "../people/saved-notice";
import ResponsiveSheet from "../Sheet";
import { IconButton } from "../ui";
import { ExpenseDetailView } from "./ExpenseDetailView";
import { ExpenseEditView } from "./ExpenseEditView";
import { ExpenseHistoryView } from "./ExpenseHistoryView";
import { ExpenseRevisionView } from "./ExpenseRevisionView";

/** Where the dialog is: the expense itself, or one of its sub-views. */
export type ExpenseDialogView =
  | { kind: "detail" }
  | { kind: "edit" }
  | { kind: "history" }
  | { kind: "revision"; revision: number };

export type ExpenseDialogBodyProps = {
  expense: Expense;
  /** The active view, owned by ExpenseDetailDialog. */
  view: ExpenseDialogView;
  onViewChange: (view: ExpenseDialogView) => void;
  categoryName: string | undefined;
  uploaderName: string;
  canRecord: boolean;
  /** Holders of `expenses.history.restore` may restore an older version. */
  canRestore: boolean;
  detailStatus: "disabled" | "loading" | "ready" | "error";
  onRetryDetail: () => void;
  onRecordPayment: () => void;
  onVoid: (payment: ExpensePayment) => void;
};

export type ExpenseDetailDialogProps = Omit<
  ExpenseDialogBodyProps,
  "expense" | "view" | "onViewChange"
> & {
  expense: Expense | null;
  open: boolean;
  onClose: () => void;
  /** Holders of `expenses.write` may edit fields. */
  canEdit: boolean;
  /** Holders of `expenses.history.read` may open the version history. */
  canReadHistory: boolean;
};

/**
 * The expense sheet and its in-sheet views. Full screen at every width below
 * `md`, with the header X as the close control. Each open or change of
 * expense starts on the detail view, and so does each close.
 */
export function ExpenseDetailDialog({
  expense,
  open,
  onClose,
  canEdit,
  canReadHistory,
  detailStatus,
  ...body
}: ExpenseDetailDialogProps) {
  const { t, localizeDigits } = useI18n();
  const [view, setView] = useState<ExpenseDialogView>({ kind: "detail" });
  const expenseId = expense?.id;

  // A different expense (or none) starts on the detail view.
  // biome-ignore lint/correctness/useExhaustiveDependencies: expenseId changes exactly when the expense changes; the effect only resets the view.
  useEffect(() => {
    setView((current) =>
      current.kind === "detail" ? current : { kind: "detail" },
    );
  }, [expenseId]);

  const viewKey =
    view.kind === "revision" ? `revision-${view.revision}` : view.kind;

  const title =
    view.kind === "edit"
      ? t("expenseEditTitle")
      : view.kind === "history"
        ? t("expenseHistoryTitle")
        : view.kind === "revision"
          ? t("expenseRevisionTitle").replace(
              "{n}",
              localizeDigits(String(view.revision)),
            )
          : t("expenseDetails");

  const backTo: ExpenseDialogView =
    view.kind === "revision" ? { kind: "history" } : { kind: "detail" };

  const handleClose = () => {
    setView({ kind: "detail" });
    onClose();
  };

  return (
    <ResponsiveSheet
      variant="full"
      title={title}
      open={open}
      onClose={handleClose}
      onBack={view.kind === "detail" ? undefined : () => setView(backTo)}
      actions={
        <>
          {view.kind === "detail" && canEdit && detailStatus === "ready" && (
            <IconButton
              type="button"
              icon="edit"
              label={t("expenseEdit")}
              className="size-11 shrink-0 shadow-none border-0 bg-transparent hover:bg-muted"
              onClick={() => setView({ kind: "edit" })}
            />
          )}
          {view.kind === "detail" && canReadHistory && (
            <IconButton
              type="button"
              icon="history"
              label={t("expenseHistory")}
              className="size-11 shrink-0 shadow-none border-0 bg-transparent hover:bg-muted"
              onClick={() => setView({ kind: "history" })}
            />
          )}
        </>
      }
      focusKey={viewKey}
    >
      {expense && (
        <ExpenseDialogBody
          key={expense.id}
          expense={expense}
          view={view}
          onViewChange={setView}
          detailStatus={detailStatus}
          {...body}
        />
      )}
    </ResponsiveSheet>
  );
}

/**
 * The active view of one expense. A pure content renderer: the view state and
 * its header controls live in ExpenseDetailDialog. Exported so its wiring can
 * be checked from source.
 */
export function ExpenseDialogBody({
  expense,
  view,
  onViewChange,
  categoryName,
  uploaderName,
  canRecord,
  canRestore,
  detailStatus,
  onRetryDetail,
  onRecordPayment,
  onVoid,
}: ExpenseDialogBodyProps) {
  const saved = useSavedNotice();

  return (
    <>
      {view.kind === "detail" && (
        <ExpenseDetailView
          expense={expense}
          categoryName={categoryName}
          uploaderName={uploaderName}
          canRecord={canRecord}
          detailStatus={detailStatus}
          notice={saved.notice?.message ?? null}
          onRetryDetail={onRetryDetail}
          onRecordPayment={onRecordPayment}
          onVoid={onVoid}
        />
      )}
      {view.kind === "edit" && (
        <ExpenseEditView
          expense={expense}
          onCancel={() => onViewChange({ kind: "detail" })}
          onSaved={(message) => {
            onViewChange({ kind: "detail" });
            saved.show(message);
          }}
        />
      )}
      {view.kind === "history" && (
        <ExpenseHistoryView
          expense={expense}
          onOpenRevision={(revision) =>
            onViewChange({ kind: "revision", revision })
          }
        />
      )}
      {view.kind === "revision" && (
        <ExpenseRevisionView
          expense={expense}
          revision={view.revision}
          canRestore={canRestore}
          onRestored={(message) => {
            onViewChange({ kind: "detail" });
            saved.show(message);
          }}
        />
      )}
    </>
  );
}
