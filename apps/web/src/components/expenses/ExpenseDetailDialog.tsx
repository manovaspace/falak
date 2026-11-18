"use client";

import {
  Button,
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@manovaspace/ui";
import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../lib/i18n";
import type { Expense, ExpensePayment } from "../../lib/store";
import Icon from "../Icon";
import { useSavedNotice } from "../people/saved-notice";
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
  categoryName: string | undefined;
  uploaderName: string;
  canRecord: boolean;
  /** Holders of `expenses.write` may edit fields. */
  canEdit: boolean;
  /** Holders of `expenses.history.read` may open the version history. */
  canReadHistory: boolean;
  /** Holders of `expenses.history.restore` may restore an older version. */
  canRestore: boolean;
  detailStatus: "disabled" | "loading" | "ready" | "error";
  onClose: () => void;
  onRetryDetail: () => void;
  onRecordPayment: () => void;
  onVoid: (payment: ExpensePayment) => void;
};

export type ExpenseDetailDialogProps = Omit<
  ExpenseDialogBodyProps,
  "expense"
> & {
  expense: Expense | null;
  open: boolean;
  onClosed: () => void;
};

/**
 * The expense dialog and its in-dialog views. Full screen on phones, a centred
 * panel from `md`. The header X is the only close control. Each open or change
 * of expense starts on the detail view.
 */
export function ExpenseDetailDialog({
  expense,
  open,
  onClose,
  onClosed,
  ...body
}: ExpenseDetailDialogProps) {
  return (
    <Dialog open={open} onOpenChange={(next: boolean) => !next && onClose()}>
      <DialogContent
        showCloseButton={false}
        aria-modal="true"
        onOpenAutoFocus={(event) => {
          // The body focuses its title itself once it mounts.
          event.preventDefault();
        }}
        onCloseAutoFocus={(event) => {
          event.preventDefault();
          onClosed();
        }}
        className="max-md:fixed max-md:inset-0 max-md:start-0 max-md:end-0 max-md:top-0 max-md:translate-x-0 max-md:rtl:translate-x-0 max-md:translate-y-0 max-md:max-h-dvh max-md:h-dvh max-md:w-full max-md:max-w-none max-md:rounded-none max-md:border-0 max-md:p-0 md:max-w-lg md:w-full md:max-h-[90vh] md:rounded-2xl md:p-0 bg-card text-foreground shadow-xl border border-border flex flex-col overflow-hidden"
      >
        {expense && (
          <ExpenseDialogBody
            key={expense.id}
            expense={expense}
            onClose={onClose}
            {...body}
          />
        )}
      </DialogContent>
    </Dialog>
  );
}

/**
 * Header, view navigator and the active view of one expense. Rendered inside
 * the dialog content; it is exported so its markup can be tested.
 */
export function ExpenseDialogBody({
  expense,
  categoryName,
  uploaderName,
  canRecord,
  canEdit,
  canReadHistory,
  canRestore,
  detailStatus,
  onClose,
  onRetryDetail,
  onRecordPayment,
  onVoid,
}: ExpenseDialogBodyProps) {
  const { t, localizeDigits } = useI18n();
  const [view, setView] = useState<ExpenseDialogView>({ kind: "detail" });
  const saved = useSavedNotice();
  const titleRef = useRef<HTMLHeadingElement>(null);
  const viewKey =
    view.kind === "revision" ? `revision-${view.revision}` : view.kind;

  // Moving between views (and opening the dialog) puts focus on the new title.
  // biome-ignore lint/correctness/useExhaustiveDependencies: viewKey changes exactly when the view changes; the effect only refocuses the title.
  useEffect(() => {
    titleRef.current?.focus();
  }, [viewKey]);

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

  return (
    <>
      <DialogHeader className="flex flex-row items-center gap-2 p-4 border-b border-border text-start shrink-0">
        {view.kind !== "detail" && (
          <Button
            type="button"
            variant="ghost"
            size="icon"
            aria-label={t("back")}
            title={t("back")}
            className="size-11 shrink-0"
            onClick={() => setView(backTo)}
          >
            <Icon name="back" className="rtl:-scale-x-100" />
          </Button>
        )}
        <DialogTitle
          ref={titleRef}
          tabIndex={-1}
          className="min-w-0 flex-1 text-base font-bold text-foreground m-0 focus:outline-none"
        >
          {title}
        </DialogTitle>
        {view.kind === "detail" && canEdit && detailStatus === "ready" && (
          <IconButton
            type="button"
            icon="edit"
            label={t("expenseEdit")}
            className="size-11 shrink-0"
            onClick={() => setView({ kind: "edit" })}
          />
        )}
        {view.kind === "detail" && canReadHistory && (
          <IconButton
            type="button"
            icon="history"
            label={t("expenseHistory")}
            className="size-11 shrink-0"
            onClick={() => setView({ kind: "history" })}
          />
        )}
        <IconButton
          type="button"
          icon="close"
          label={t("close")}
          className="size-11 shrink-0"
          onClick={onClose}
        />
      </DialogHeader>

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
          onCancel={() => setView({ kind: "detail" })}
          onSaved={(message) => {
            setView({ kind: "detail" });
            saved.show(message);
          }}
        />
      )}
      {view.kind === "history" && (
        <ExpenseHistoryView
          expense={expense}
          onOpenRevision={(revision) => setView({ kind: "revision", revision })}
        />
      )}
      {view.kind === "revision" && (
        <ExpenseRevisionView
          expense={expense}
          revision={view.revision}
          canRestore={canRestore}
          onRestored={(message) => {
            setView({ kind: "detail" });
            saved.show(message);
          }}
        />
      )}
    </>
  );
}
