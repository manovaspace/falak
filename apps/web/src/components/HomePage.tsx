"use client";

import { Skeleton } from "@manovaspace/ui";
import { useLedgerPage } from "../lib/data/ledger";
import { useTodayCounts } from "../lib/data/reports";
import { type Locale, useI18n } from "../lib/i18n";
import { actionMeta, operationTitles } from "../lib/operations";
import { queryViewState } from "../lib/query-state";
import type { ActionType, Store, User } from "../lib/store";
import { ActivityRow } from "./ActivityPage";
import Icon from "./Icon";
import { InlineLoadError } from "./InlineLoadError";
import { useLoadingLabel } from "./loading/LoadingSpinner";
import { ActivityRowSkeleton } from "./loading/Skeletons";
import { EmptyState } from "./ui";

function formatNumber(value: number, locale: Locale) {
  return new Intl.NumberFormat(locale === "fa" ? "fa-IR" : "en-US", {
    maximumFractionDigits: 2,
  }).format(value);
}

const RECENT_ROWS_LIMIT = 20;

export type HomePageProps = {
  store: Store;
  user: User;
  /**
   * Same layout with placeholders for the counts and recent activity while
   * the inventory loads. Keeping one component stops the two drifting apart.
   */
  pending?: boolean;
  onAction: (action: ActionType) => void;
  onViewActivity: () => void;
  onOpenTransaction: (id: string) => void;
};

export default function HomePage({
  store,
  user,
  pending = false,
  onAction,
  onViewActivity,
  onOpenTransaction,
}: HomePageProps) {
  const { t, locale } = useI18n();
  const loadingLabel = useLoadingLabel();
  const {
    counts: todayCounts,
    isLoading: countsLoading,
    isError: countsError,
    retry: retryCounts,
  } = useTodayCounts();
  // Newest rows only; a batch spans several rows, so read more rows than the
  // three transactions shown.
  const {
    transactions: recentTransactions,
    isLoading: recentLoading,
    isError: recentError,
    retry: retryRecent,
  } = useLedgerPage({}, RECENT_ROWS_LIMIT);
  // A failed fetch is not a quiet day: counters and the list each keep their
  // loading, error and genuine-empty states apart.
  const countsState = queryViewState({
    isError: countsError,
    isPending: pending || countsLoading,
    isEmpty: false,
  });
  const recentState = queryViewState({
    isError: recentError,
    isPending: pending || recentLoading,
    isEmpty: recentTransactions.length === 0,
  });
  // One retry covers the whole dashboard; either request may have failed.
  const retryHome = () => {
    retryCounts();
    retryRecent();
  };
  const operations: Exclude<ActionType, "adjust">[] = [
    "receive",
    "transfer",
    "consume",
    "waste",
  ];

  return (
    <div className="page home-page">
      {pending && (
        <span className="sr-only" role="status">
          {loadingLabel}
        </span>
      )}
      {countsState === "error" && (
        <InlineLoadError message={t("homeLoadFailed")} onRetry={retryHome} />
      )}
      <section className="action-grid" aria-label={t("operations")}>
        {operations.map((action) => {
          const meta = actionMeta[action];
          return (
            <button
              type="button"
              key={action}
              className={`action-card action-card--${meta.tone}`}
              disabled={pending}
              onClick={() => onAction(action)}
            >
              <span className="action-card__icon">
                <Icon name={meta.icon} />
              </span>
              <span className="action-card__copy">
                <strong>{t(operationTitles[action])}</strong>
                <small>{t(`${action}Hint` as "receiveHint")}</small>
                <span className="action-card__count">
                  <span className="action-card__count-value">
                    {countsState === "ready" ? (
                      formatNumber(todayCounts[action], locale)
                    ) : countsState === "error" ? (
                      <span aria-hidden="true">—</span>
                    ) : (
                      <Skeleton className="fryto-skeleton h-6 w-10 rounded" />
                    )}
                  </span>
                  <span className="action-card__count-label">
                    {t("todayEntries")}
                  </span>
                </span>
              </span>
              <Icon name="chevron" className="action-card__arrow" />
            </button>
          );
        })}
      </section>
      <section className="section-block">
        {user.role !== "staff" && (
          <button
            type="button"
            className="adjust-strip"
            disabled={pending}
            onClick={() => onAction("adjust")}
          >
            <span className="adjust-strip__icon">
              <Icon name="adjust" />
            </span>
            <span className="adjust-strip__copy">
              <strong>{t("adjust")}</strong>
              <small>{t("adjustHint")}</small>
            </span>
            <Icon name="chevron" className="adjust-strip__arrow" />
          </button>
        )}
        <div className="section-heading">
          <h2>{t("recentActivity")}</h2>
          <button
            type="button"
            className="touch-target-text"
            disabled={pending}
            onClick={onViewActivity}
          >
            {t("viewAll")}
          </button>
        </div>
        <div className="activity-list">
          {recentState === "error" ? (
            <InlineLoadError
              message={t("historyLoadFailed")}
              onRetry={retryHome}
            />
          ) : recentState === "loading" ? (
            Array.from({ length: 3 }, (_, index) => (
              <ActivityRowSkeleton key={index} />
            ))
          ) : recentState === "empty" ? (
            <EmptyState title={t("noActivityToday")} />
          ) : (
            recentTransactions
              .slice(0, 3)
              .map((transaction) => (
                <ActivityRow
                  key={transaction.id}
                  transaction={transaction}
                  store={store}
                  onOpen={() => onOpenTransaction(transaction.id)}
                />
              ))
          )}
        </div>
      </section>
    </div>
  );
}

export { HomePage };
