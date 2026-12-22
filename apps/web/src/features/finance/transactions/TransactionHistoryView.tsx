"use client";

import { Button, Row, RowList, Skeleton } from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import { useLoadingLabel } from "../../../components/loading/LoadingSpinner";
import { SKELETON_DELAY_MS } from "../../../components/loading/min-skeleton";
import { PriceValue } from "../../../components/PriceValue";
import { useI18n } from "../../../lib/i18n";
import { asTransactionId } from "../../../lib/list/types";
import type { Transaction } from "../../../lib/store";
import { useTransactionRevisions } from "../api/entries";
import {
  type ChangeLine,
  type ChangeValue,
  changeLine,
  EMPTY_MARK,
  type HistoryCopyContext,
  paymentAmountToman,
  paymentMethodText,
  revisionActionText,
  revisionActorText,
  revisionDateText,
  revisionVersionText,
  voidReasonText,
} from "./transaction-history-copy";
import { useTransactionHistoryContext } from "./use-transaction-history-context";

export type TransactionHistoryViewProps = {
  transaction: Transaction;
  /** Opens one revision's snapshot. Not called for the current version. */
  onOpenRevision: (revision: number) => void;
};

/** Renders one change value: a Toman amount, a text, or the dash for nothing. */
export function ChangeValueText({
  value,
  locale,
  toman,
}: {
  value: ChangeValue;
  locale: HistoryCopyContext["locale"];
  toman: string;
}) {
  if (value.kind === "empty") return <span>{EMPTY_MARK}</span>;
  if (value.kind === "toman") {
    return (
      <span className="tabular-nums">
        <PriceValue amount={value.amount} locale={locale} /> {toman}
      </span>
    );
  }
  return <span className="line-clamp-2 break-words">{value.text}</span>;
}

/** One changed field: `label: before → after`, or `label: changed` for structural fields. */
export function ChangeLineText({
  line,
  ctx,
}: {
  line: ChangeLine;
  ctx: HistoryCopyContext;
}) {
  if (line.kind === "changed") {
    return (
      <p className="m-0 text-xs text-foreground">
        <span className="font-semibold">{line.label}</span>:{" "}
        <span className="text-muted-foreground">
          {ctx.t("transactionHistoryChanged")}
        </span>
      </p>
    );
  }
  return (
    <div className="flex flex-wrap items-baseline gap-x-1.5 text-xs text-foreground">
      <span className="font-semibold">{line.label}:</span>
      <ChangeValueText
        value={line.before}
        locale={ctx.locale}
        toman={ctx.t("toman")}
      />
      <span
        aria-hidden="true"
        className="inline-block rtl:-scale-x-100 text-muted-foreground"
      >
        →
      </span>
      <ChangeValueText
        value={line.after}
        locale={ctx.locale}
        toman={ctx.t("toman")}
      />
    </div>
  );
}

/** Amount, method and void reason of a payment entry; nothing for other actions. */
function PaymentFacts({
  entry,
  ctx,
}: {
  entry: { action: string; details?: Record<string, unknown> | null };
  ctx: HistoryCopyContext;
}) {
  if (
    entry.action !== "payment_recorded" &&
    entry.action !== "payment_voided"
  ) {
    return null;
  }
  const details = entry.details ?? undefined;
  const toman = paymentAmountToman(details);
  const method = paymentMethodText(details, ctx.t);
  const reason = voidReasonText(details);
  if (toman === null && !method && !reason) return null;
  return (
    <div className="space-y-0.5 pt-1 text-xs text-foreground">
      {(toman !== null || method) && (
        <p className="m-0 tabular-nums">
          {toman !== null && (
            <ChangeValueText
              value={{ kind: "toman", amount: toman }}
              locale={ctx.locale}
              toman={ctx.t("toman")}
            />
          )}
          {toman !== null && method && " · "}
          {method}
        </p>
      )}
      {reason && (
        <p className="m-0 line-clamp-2 break-words text-muted-foreground">
          {reason}
        </p>
      )}
    </div>
  );
}

/**
 * Newest-first timeline of the transaction's versions. The current version is shown
 * but not opened; every older one opens its snapshot.
 */
export function TransactionHistoryView({
  transaction,
  onOpenRevision,
}: TransactionHistoryViewProps) {
  const { locale, t } = useI18n();
  const history = useTransactionRevisions(asTransactionId(transaction.id));
  const ctx = useTransactionHistoryContext(transaction);

  const entries = history.data?.pages.flatMap((page) => page.items) ?? [];
  // Delayed skeleton: avoids flash on fast responses while error/empty wait for settlement.
  const showSkeleton = useDelayedLoading(history.isPending, SKELETON_DELAY_MS);

  return (
    <div className="space-y-3">
      {showSkeleton && <TransactionHistorySkeleton />}

      {!showSkeleton && history.isError && (
        <div
          role="alert"
          className="flex flex-col items-start gap-2 rounded-xl border border-destructive/30 p-3 text-xs text-destructive"
        >
          <span>{t("transactionHistoryLoadFailed")}</span>
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={() => void history.refetch()}
          >
            {t("retry")}
          </Button>
        </div>
      )}

      {!showSkeleton && history.isSuccess && entries.length === 0 && (
        <p className="py-6 text-center text-sm text-muted-foreground">
          {t("transactionHistoryEmpty")}
        </p>
      )}

      {!showSkeleton && entries.length > 0 && (
        <RowList variant="inset">
          {entries.map((entry) => {
            const current = entry.revision === transaction.version;
            const body = (
              <>
                <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                  <span className="text-sm font-semibold text-foreground">
                    {revisionActionText(entry, ctx)}
                  </span>
                  <span className="text-xs text-muted-foreground tabular-nums">
                    {revisionVersionText(entry.revision, ctx)}
                  </span>
                  {current && (
                    <span className="rounded-md bg-primary/10 px-1.5 py-0.5 text-xs font-semibold text-primary">
                      {t("transactionHistoryCurrentVersion")}
                    </span>
                  )}
                </div>
                <p className="m-0 text-xs text-muted-foreground tabular-nums">
                  {revisionActorText(entry.actor, t)} ·{" "}
                  {revisionDateText(entry.created_at, locale)}
                </p>
                <PaymentFacts entry={entry} ctx={ctx} />
                {entry.changes.length > 0 && (
                  <div className="space-y-1 pt-1">
                    {entry.changes.map((change) => (
                      <ChangeLineText
                        key={change.field}
                        line={changeLine(change, ctx)}
                        ctx={ctx}
                      />
                    ))}
                  </div>
                )}
              </>
            );
            return (
              <Row
                key={entry.revision}
                onPress={
                  current ? undefined : () => onOpenRevision(entry.revision)
                }
              >
                <div className="min-h-11 space-y-1.5 py-1.5">{body}</div>
              </Row>
            );
          })}
        </RowList>
      )}

      {history.hasNextPage && (
        <Button
          type="button"
          variant="outline"
          size="touch"
          className="w-full"
          disabled={history.isFetchingNextPage}
          onClick={() => void history.fetchNextPage()}
        >
          {t("transactionHistoryLoadMore")}
        </Button>
      )}
    </div>
  );
}

/** Sizing wrapper around kit Skeleton so height and radius live on the wrapper. */
function SkeletonBox({ className }: { className: string }) {
  return (
    <div className={`flex overflow-hidden rounded ${className}`}>
      <Skeleton className="w-full" />
    </div>
  );
}

/**
 * Placeholder for the history list: three inset rows shaped like a history
 * entry (action and version, actor and date, one change line).
 */
function TransactionHistorySkeleton({ rows = 3 }: { rows?: number }) {
  const label = useLoadingLabel();
  return (
    <div aria-busy="true">
      <span className="sr-only" role="status">
        {label}
      </span>
      <RowList variant="inset" aria-hidden="true">
        {Array.from({ length: rows }, (_, row) => (
          <Row key={row} aria-hidden="true">
            <div className="w-full space-y-1.5">
              <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                <SkeletonBox className="h-4 w-2/5" />
                <SkeletonBox className="h-3 w-12" />
              </div>
              <SkeletonBox className="h-3 w-1/2" />
              <SkeletonBox className="h-3 w-3/5" />
            </div>
          </Row>
        ))}
      </RowList>
    </div>
  );
}
