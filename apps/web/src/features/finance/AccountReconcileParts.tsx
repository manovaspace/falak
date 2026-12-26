"use client";

import { Alert, AlertDescription } from "@manovaspace/ui";
import Link from "next/link";
import Icon from "../../components/Icon";
import { useI18n } from "../../lib/i18n";
import { useCan } from "../../shared/capabilities";
import { AccountReconciliationHistory } from "./AccountReconciliationHistory";
import type { AccountReconciliation } from "./model/money-account-reconcile";
import type { ReconcileSaved } from "./use-account-reconcile";

/** Inline notice after a reconciliation is recorded, with the discrepancy link when the user may read it. */
export function ReconcileSavedNotice({
  saved,
  canReadDiscrepancies,
}: {
  saved: ReconcileSaved;
  canReadDiscrepancies: boolean;
}) {
  const { t } = useI18n();
  return (
    <p
      role="status"
      aria-live="polite"
      className="m-0 text-xs font-medium text-success-ink"
    >
      <span className="inline-flex flex-wrap items-center gap-1.5">
        <Icon name="check" className="size-4" />
        {saved.differenceMinor === 0
          ? t("reconcileSavedClean")
          : t("reconcileSavedWithDiff")}
        {saved.discrepancyId && canReadDiscrepancies && (
          <Link
            href={`/finance/discrepancies?open=${saved.discrepancyId}`}
            className="font-medium text-primary underline-offset-4 hover:underline"
          >
            {t("reconcileViewDiscrepancy")}
          </Link>
        )}
      </span>
    </p>
  );
}

/** Read-only Day Close note shown in place of the reconcile action on tip-box accounts. */
export function TipBoxReconcileNotice() {
  const { t } = useI18n();
  const can = useCan();
  return (
    <Alert>
      <AlertDescription className="flex flex-wrap items-center gap-x-2 gap-y-1">
        <span>{t("reconcileTipBoxNotice")}</span>
        {can("sales.day_close.read") && (
          <Link
            href="/sales/day-closes"
            className="font-medium text-primary underline-offset-4 hover:underline"
          >
            {t("reconcileTipBoxOpenDayCloses")}
          </Link>
        )}
      </AlertDescription>
    </Alert>
  );
}

/** Reconciliation history section of the detail view. */
export function ReconciliationHistorySection({
  rows,
  currency,
  isLoading,
  isError,
  canReadDiscrepancies,
  onRetry,
}: {
  rows: readonly AccountReconciliation[] | undefined;
  currency: string;
  isLoading: boolean;
  isError: boolean;
  canReadDiscrepancies: boolean;
  onRetry: () => void;
}) {
  const { t } = useI18n();
  return (
    <section className="space-y-2">
      <h3 className="m-0 text-sm font-semibold text-foreground">
        {t("reconcileHistorySection")}
      </h3>
      <AccountReconciliationHistory
        rows={rows}
        currency={currency}
        isLoading={isLoading}
        isError={isError}
        canReadDiscrepancies={canReadDiscrepancies}
        onRetry={onRetry}
      />
    </section>
  );
}
