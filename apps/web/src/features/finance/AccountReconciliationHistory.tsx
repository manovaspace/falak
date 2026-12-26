"use client";

import { Skeleton } from "@manovaspace/ui";
import Link from "next/link";
import { InlineLoadError } from "../../components/InlineLoadError";
import { ToneBadge } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { formatDateTime } from "../../shared/format-date";
import type { AccountReconciliation } from "./model/money-account-reconcile";
import { MoneyAccountBalance } from "./money-account-helpers";

/**
 * Insert-only reconciliation history of one account, newest first. Rows are
 * read-only; the discrepancy link appears only with `discrepancies.read`.
 */
export function AccountReconciliationHistory({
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
  const { t, locale } = useI18n();

  if (isLoading) {
    return (
      <div className="space-y-2" aria-busy="true">
        <div className="h-16">
          <Skeleton />
        </div>
        <div className="h-16">
          <Skeleton />
        </div>
      </div>
    );
  }
  if (isError) {
    return <InlineLoadError message={t("partyLoadFailed")} onRetry={onRetry} />;
  }
  if (!rows || rows.length === 0) {
    return (
      <p className="m-0 text-sm text-muted-foreground">
        {t("reconcileHistoryEmpty")}
      </p>
    );
  }

  return (
    <ul className="m-0 flex list-none flex-col gap-2 p-0">
      {rows.map((row) => (
        <li
          key={row.id}
          className="flex flex-col gap-1.5 rounded-xl border border-border p-3 text-sm"
        >
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span className="tabular-nums font-medium text-foreground">
              {formatDateTime(row.reconciledAt, locale)}
            </span>
            <span className="text-xs text-muted-foreground">
              {t("reconcileRecordedBy")}: {row.reconciledByName}
            </span>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <span className="text-muted-foreground">
              <MoneyAccountBalance
                balanceMinorUnits={row.countedMinor}
                currency={currency}
                locale={locale}
              />
            </span>
            {row.differenceMinor === 0 ? (
              <ToneBadge tone="neutral">{t("reconcileDiffClean")}</ToneBadge>
            ) : (
              <ToneBadge tone={row.differenceMinor > 0 ? "default" : "danger"}>
                <MoneyAccountBalance
                  balanceMinorUnits={row.differenceMinor}
                  currency={currency}
                  locale={locale}
                />
              </ToneBadge>
            )}
            {row.autoClosed && (
              <ToneBadge tone="success">
                {t("reconcileDiscrepancyResolvedBadge")}
              </ToneBadge>
            )}
          </div>
          {row.reason && (
            <p className="m-0 text-muted-foreground">{row.reason}</p>
          )}
          {row.discrepancyId && canReadDiscrepancies && (
            <Link
              href={`/finance/discrepancies?open=${row.discrepancyId}`}
              className="text-sm font-medium text-primary underline-offset-4 hover:underline"
            >
              {t("reconcileViewDiscrepancy")}
            </Link>
          )}
        </li>
      ))}
    </ul>
  );
}
