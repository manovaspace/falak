"use client";

import { useTodayCounts } from "../lib/data/reports";
import { type Locale, useI18n } from "../lib/i18n";
import { actionMeta, operationTitles } from "../lib/operations";
import type { ActionType, Store, User } from "../lib/store";
import { ActivityRow } from "./ActivityPage";
import Icon from "./Icon";

function formatNumber(value: number, locale: Locale) {
  return new Intl.NumberFormat(locale === "fa" ? "fa-IR" : "en-US", {
    maximumFractionDigits: 2,
  }).format(value);
}

export type HomePageProps = {
  store: Store;
  user: User;
  onAction: (action: ActionType) => void;
  onViewActivity: () => void;
  onOpenTransaction: (id: string) => void;
};

export default function HomePage({
  store,
  user,
  onAction,
  onViewActivity,
  onOpenTransaction,
}: HomePageProps) {
  const { t, locale } = useI18n();
  const { counts: todayCounts } = useTodayCounts();
  const operations: Exclude<ActionType, "adjust">[] = [
    "receive",
    "transfer",
    "consume",
    "waste",
  ];

  return (
    <div className="page home-page">
      <section className="action-grid" aria-label={t("operations")}>
        {operations.map((action) => {
          const meta = actionMeta[action];
          return (
            <button
              type="button"
              key={action}
              className={`action-card action-card--${meta.tone}`}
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
                    {formatNumber(todayCounts[action], locale)}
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
          <button type="button" onClick={onViewActivity}>
            {t("viewAll")}
          </button>
        </div>
        <div className="activity-list">
          {store.transactions.slice(0, 3).map((transaction) => (
            <ActivityRow
              key={transaction.id}
              transaction={transaction}
              store={store}
              onOpen={() => onOpenTransaction(transaction.id)}
            />
          ))}
        </div>
      </section>
    </div>
  );
}

export { HomePage };
