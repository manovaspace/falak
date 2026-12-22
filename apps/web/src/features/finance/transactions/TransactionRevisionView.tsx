"use client";

import { apiErrorCode } from "@falak/core";
import {
  Alert,
  AlertDescription,
  Button,
  ConfirmDialog,
  Skeleton,
} from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import { useState } from "react";
import { useLoadingLabel } from "../../../components/loading/LoadingSpinner";
import { SKELETON_DELAY_MS } from "../../../components/loading/min-skeleton";
import { PriceValue } from "../../../components/PriceValue";
import { SheetFooterSlot } from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import { asTransactionId } from "../../../lib/list/types";
import type { Transaction } from "../../../lib/store";
import { apiErrorMessageKey } from "../../../shared/errors";
import {
  useRestoreTransactionRevision,
  useTransactionRevision,
} from "../api/entries";
import { ChangeValueText } from "./TransactionHistoryView";
import {
  paymentAmountToman,
  paymentMethodText,
  revisionStateLine,
  snapshotRows,
  voidReasonText,
} from "./transaction-history-copy";
import { useTransactionHistoryContext } from "./use-transaction-history-context";

export type TransactionRevisionViewProps = {
  transaction: Transaction;
  revision: number;
  /** Holders of `finance.history.restore` may restore. */
  canRestore: boolean;
  /** Called after the restore is stored; the message is the inline confirmation. */
  onRestored: (message: string) => void;
};

/**
 * One past version of the transaction, read only. Payment actions show their
 * amount, method and void reason here (the history list does not carry them).
 * A restore asks first, then sends the version the view was opened on.
 */
export function TransactionRevisionView({
  transaction,
  revision,
  canRestore,
  onRestored,
}: TransactionRevisionViewProps) {
  const { locale, t, localizeDigits } = useI18n();
  const ctx = useTransactionHistoryContext(transaction);
  const detail = useTransactionRevision(
    asTransactionId(transaction.id),
    revision,
  );
  // Delayed skeleton: avoids flash on fast responses while content/error wait for settlement.
  const showSkeleton = useDelayedLoading(detail.isPending, SKELETON_DELAY_MS);
  const restore = useRestoreTransactionRevision();
  const [confirming, setConfirming] = useState(false);
  const [conflict, setConflict] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);

  const data = detail.data;
  const restorable =
    canRestore &&
    transaction.recordStatus !== "void" &&
    revision !== transaction.version;
  const digits = localizeDigits(String(revision));
  const isPayment =
    data?.action === "payment_recorded" || data?.action === "payment_voided";
  const toman = data ? paymentAmountToman(data.details) : null;
  const method = data ? paymentMethodText(data.details, t) : null;
  const reason = data ? voidReasonText(data.details) : null;

  async function confirmRestore() {
    setConfirming(false);
    setConflict(false);
    setFailure(null);
    try {
      await restore.mutateAsync({
        id: transaction.id,
        revision,
        expectedVersion: transaction.version,
      });
      onRestored(t("transactionRevisionRestored").replace("{n}", digits));
    } catch (error) {
      if (apiErrorCode(error) === "expense_version_conflict") {
        setConflict(true);
        return;
      }
      setFailure(t(apiErrorMessageKey(error)));
    }
  }

  return (
    <>
      <div className="space-y-4">
        {showSkeleton && <TransactionRevisionSkeleton />}

        {!showSkeleton && detail.isError && (
          <div
            role="alert"
            className="flex flex-col items-start gap-2 rounded-xl border border-destructive/30 p-3 text-xs text-destructive"
          >
            <span>
              {apiErrorCode(detail.error) === "expense_revision_not_found"
                ? t("transactionRevisionNotFound")
                : t("transactionRevisionLoadFailed")}
            </span>
            <Button
              type="button"
              variant="outline"
              size="touch"
              onClick={() => void detail.refetch()}
            >
              <span className="text-xs">{t("retry")}</span>
            </Button>
          </div>
        )}

        {!showSkeleton && data && (
          <>
            <p className="m-0 text-xs text-muted-foreground tabular-nums">
              {revisionStateLine(data.revision, data.created_at, ctx)}
            </p>

            {conflict && (
              <Alert variant="destructive" role="alert">
                <AlertDescription>
                  {t("transactionVersionConflict")}
                </AlertDescription>
              </Alert>
            )}
            {failure && (
              <Alert variant="destructive" role="alert">
                <AlertDescription>{failure}</AlertDescription>
              </Alert>
            )}

            {isPayment && (
              <div className="space-y-2 rounded-xl border border-border bg-muted/30 p-3 text-xs text-foreground">
                {toman !== null && (
                  <p className="m-0 flex flex-wrap items-baseline gap-x-1.5">
                    <span className="font-semibold">
                      {t("transactionRevisionPaymentAmount")}:
                    </span>
                    <span className="tabular-nums">
                      <PriceValue amount={toman} locale={locale} /> {t("toman")}
                    </span>
                  </p>
                )}
                {method && <p className="m-0">{method}</p>}
                {reason && <p className="m-0 break-words">{reason}</p>}
              </div>
            )}

            {data.snapshot ? (
              <dl className="m-0 grid grid-cols-1 gap-2 sm:grid-cols-2">
                {snapshotRows(data.snapshot, ctx).map((row) => (
                  <div key={row.field} className="rounded-lg bg-muted/40 p-2.5">
                    <dt className="block text-xs text-muted-foreground">
                      {row.label}
                    </dt>
                    <dd className="m-0 mt-0.5 text-xs font-semibold text-foreground">
                      <ChangeValueText
                        value={row.value}
                        locale={locale}
                        toman={t("toman")}
                      />
                    </dd>
                  </div>
                ))}
              </dl>
            ) : (
              <p className="py-6 text-center text-sm text-muted-foreground">
                {t("transactionRevisionNoSnapshot")}
              </p>
            )}
          </>
        )}
      </div>

      {!showSkeleton && restorable && data && (
        <>
          <SheetFooterSlot>
            <Button
              type="button"
              variant="default"
              size="default"
              className="min-h-11"
              disabled={restore.isPending}
              onClick={() => setConfirming(true)}
            >
              <span className="text-xs">{t("transactionRevisionRestore")}</span>
            </Button>
          </SheetFooterSlot>
          <ConfirmDialog
            open={confirming}
            onOpenChange={setConfirming}
            title={t("transactionRevisionRestoreTitle").replace("{n}", digits)}
            description={t("transactionRevisionRestoreDescription")}
            confirmLabel={t("transactionRevisionRestoreConfirm")}
            cancelLabel={t("cancel")}
            onConfirm={() => void confirmRestore()}
          />
        </>
      )}
    </>
  );
}

function SkeletonBox({ className }: { className: string }) {
  return (
    <div className={`flex overflow-hidden rounded ${className}`}>
      <Skeleton className="w-full" />
    </div>
  );
}

/**
 * Placeholder shaped like the revision view: the state line, then the field
 * cards in the same two-column grid as the snapshot.
 */
function TransactionRevisionSkeleton({ cells = 4 }: { cells?: number }) {
  const label = useLoadingLabel();
  return (
    <div className="space-y-3" aria-busy="true">
      <span className="sr-only" role="status">
        {label}
      </span>
      <div aria-hidden="true" className="space-y-3">
        <SkeletonBox className="h-3 w-1/2" />
        <dl className="m-0 grid grid-cols-1 gap-2 sm:grid-cols-2">
          {Array.from({ length: cells }, (_, cell) => (
            <div
              key={cell}
              className="space-y-1.5 rounded-lg bg-muted/40 p-2.5"
            >
              <SkeletonBox className="h-2.5 w-16" />
              <SkeletonBox className="h-3.5 w-3/4" />
            </div>
          ))}
        </dl>
      </div>
    </div>
  );
}
