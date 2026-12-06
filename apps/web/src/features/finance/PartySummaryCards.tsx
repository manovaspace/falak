"use client";

import { Skeleton, Stat } from "@manovaspace/ui";
import { useMinimumVisible } from "@manovaspace/ui/loading";
import { InlineLoadError } from "../../components/InlineLoadError";
import { MIN_SKELETON_MS } from "../../components/loading/min-skeleton";
import { PriceValue } from "../../components/PriceValue";
import type { PartySummary } from "../../lib/data/expense-mappers";
import { useI18n } from "../../lib/i18n";
import { partySummaryView } from "./party-summary";

/**
 * The figures of a party's expenses: the total with the expense count under it,
 * and the unpaid remainder with the open count under it. The two cards stack
 * below `sm`, so a large Toman amount always has the full width. While
 * loading, two cards of the same size are the only content; a failed summary gets its own retry, and the
 * facts below the cards still show from the list row.
 */
export function PartySummaryCards({
  summary,
  pending,
  failed,
  onRetry,
}: {
  summary: PartySummary | undefined;
  /** The summary request is in flight and has no data yet. */
  pending: boolean;
  failed: boolean;
  onRetry: () => void;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const showSkeleton = useMinimumVisible(pending, MIN_SKELETON_MS);

  if (showSkeleton) {
    return (
      <div
        className="grid grid-cols-1 gap-2 sm:grid-cols-2"
        aria-busy="true"
        data-testid="party-summary-skeleton"
      >
        {[0, 1].map((card) => (
          <Skeleton key={card} className="h-24 rounded-xl" />
        ))}
      </div>
    );
  }

  if (!summary) {
    return failed ? (
      <InlineLoadError message={t("partySummaryFailed")} onRetry={onRetry} />
    ) : null;
  }

  const view = partySummaryView(summary);
  const toman = (amount: number) => (
    <span className="inline-flex items-baseline gap-1">
      <PriceValue amount={amount} locale={locale} />
      <span className="text-xs font-normal text-muted-foreground">
        {t("toman")}
      </span>
    </span>
  );

  return (
    <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
      <Stat
        className="min-h-24"
        label={t("partyTotalSpent")}
        value={toman(view.total)}
        description={t("partyExpenseCount").replace(
          "{n}",
          localizeDigits(String(view.expenseCount)),
        )}
      />
      <Stat
        className="min-h-24"
        label={t("partyUnpaid")}
        value={toman(view.remaining)}
        description={
          view.showUnpaidNote
            ? t("partyOpenExpenses").replace(
                "{n}",
                localizeDigits(String(view.unpaidCount)),
              )
            : undefined
        }
      />
    </div>
  );
}
