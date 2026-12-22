"use client";

import { useDelayedLoading } from "@manovaspace/ui/loading";
import { useEffect, useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { SKELETON_DELAY_MS } from "../../../components/loading/min-skeleton";
import ResponsiveSheet from "../../../components/Sheet";
import { IconButton } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import type { Transaction, TransactionPayment } from "../../../lib/store";
import { useSavedNotice } from "../../../shared/saved-notice";
import { TransactionDetailView } from "./TransactionDetailView";
import {
  TransactionEditSkeleton,
  TransactionEditView,
} from "./TransactionEditView";
import { TransactionHistoryView } from "./TransactionHistoryView";
import { TransactionRevisionView } from "./TransactionRevisionView";
import {
  showsEditAction,
  transactionEditBodyState,
} from "./transaction-edit-gate";

/** Where the dialog is: the transaction itself, or one of its sub-views. */
export type TransactionDialogView =
  | { kind: "detail" }
  | { kind: "edit" }
  | { kind: "history" }
  | { kind: "revision"; revision: number };

export type TransactionDialogBodyProps = {
  transaction: Transaction;
  /** The active view, owned by TransactionDetailDialog. */
  view: TransactionDialogView;
  onViewChange: (view: TransactionDialogView) => void;
  categoryName: string | undefined;
  uploaderName: string;
  canRecord: boolean;
  /** Holders of `finance.history.restore` may restore an older version. */
  canRestore: boolean;
  detailStatus: "disabled" | "loading" | "ready" | "error";
  onRetryDetail: () => void;
  onRecordPayment: () => void;
  onVoid: (payment: TransactionPayment) => void;
};

export type TransactionDetailDialogProps = Omit<
  TransactionDialogBodyProps,
  "transaction" | "view" | "onViewChange"
> & {
  transaction: Transaction | null;
  open: boolean;
  onClose: () => void;
  /** Holders of `finance.entries.write` may edit fields. */
  canEdit: boolean;
  /** Holders of `finance.history.read` may open the version history. */
  canReadHistory: boolean;
};

/**
 * The transaction sheet and its in-sheet views. Full screen at every width below
 * `md`, with the header X as the close control. Each open or change of
 * transaction starts on the detail view, and so does each close.
 */
export function TransactionDetailDialog({
  transaction,
  open,
  onClose,
  canEdit,
  canReadHistory,
  detailStatus,
  ...body
}: TransactionDetailDialogProps) {
  const { t, localizeDigits } = useI18n();
  const [view, setView] = useState<TransactionDialogView>({ kind: "detail" });
  const transactionId = transaction?.id;

  // A different transaction (or none) starts on the detail view.
  // biome-ignore lint/correctness/useExhaustiveDependencies: transactionId changes exactly when the transaction changes; the effect only resets the view.
  useEffect(() => {
    setView((current) =>
      current.kind === "detail" ? current : { kind: "detail" },
    );
  }, [transactionId]);

  const viewKey =
    view.kind === "revision" ? `revision-${view.revision}` : view.kind;

  const title =
    view.kind === "edit"
      ? t("transactionEditTitle")
      : view.kind === "history"
        ? t("transactionHistoryTitle")
        : view.kind === "revision"
          ? t("transactionRevisionTitle").replace(
              "{n}",
              localizeDigits(String(view.revision)),
            )
          : t("transactionDetails");

  const backTo: TransactionDialogView =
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
          {showsEditAction(view, canEdit) && (
            <IconButton
              type="button"
              icon="edit"
              label={t("transactionEdit")}
              className="size-11 shrink-0 shadow-none border-0 bg-transparent hover:bg-muted"
              onClick={() => setView({ kind: "edit" })}
            />
          )}
          {view.kind === "detail" && canReadHistory && (
            <IconButton
              type="button"
              icon="history"
              label={t("transactionHistory")}
              className="size-11 shrink-0 shadow-none border-0 bg-transparent hover:bg-muted"
              onClick={() => setView({ kind: "history" })}
            />
          )}
        </>
      }
      focusKey={viewKey}
    >
      {transaction && (
        <TransactionDialogBody
          key={transaction.id}
          transaction={transaction}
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
 * The active view of one transaction. A pure content renderer: the view state and
 * its header controls live in TransactionDetailDialog. Exported so its wiring can
 * be checked from source.
 */
export function TransactionDialogBody({
  transaction,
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
}: TransactionDialogBodyProps) {
  const saved = useSavedNotice();
  const { t } = useI18n();
  const editState = transactionEditBodyState(detailStatus);
  // The edit form needs the fresh detail (its version). The skeleton waits
  // for SKELETON_DELAY_MS so fast responses skip the flash; the form mounts
  // only from the fresh detail. No version key: a 409 refetch must reach the
  // mounted form so it can say so.
  const showEditSkeleton = useDelayedLoading(
    view.kind === "edit" && editState === "skeleton",
    SKELETON_DELAY_MS,
  );

  return (
    <>
      {view.kind === "detail" && (
        <TransactionDetailView
          transaction={transaction}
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
      {view.kind === "edit" && editState === "error" && (
        <InlineLoadError
          message={t("transactionsLoadFailed")}
          onRetry={onRetryDetail}
        />
      )}
      {view.kind === "edit" && editState !== "error" && showEditSkeleton && (
        <TransactionEditSkeleton />
      )}
      {view.kind === "edit" && editState === "form" && !showEditSkeleton && (
        <TransactionEditView
          transaction={transaction}
          onCancel={() => onViewChange({ kind: "detail" })}
          onSaved={(message) => {
            onViewChange({ kind: "detail" });
            saved.show(message);
          }}
        />
      )}
      {view.kind === "history" && (
        <TransactionHistoryView
          transaction={transaction}
          onOpenRevision={(revision) =>
            onViewChange({ kind: "revision", revision })
          }
        />
      )}
      {view.kind === "revision" && (
        <TransactionRevisionView
          transaction={transaction}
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
