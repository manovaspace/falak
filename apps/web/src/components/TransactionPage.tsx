"use client";

import { type Locale, useI18n } from "../lib/i18n";
import { actionMeta } from "../lib/operations";
import type { Store, Transaction } from "../lib/store";
import Icon from "./Icon";
import { Badge, IconButton, PageTitle } from "./ui";
import { ItemAvatar } from "./wizards";

function localized(entity: { name: Record<Locale, string> }, locale: Locale) {
  return entity.name[locale];
}

function formatNumber(value: number, locale: Locale) {
  return new Intl.NumberFormat(locale === "fa" ? "fa-IR" : "en-US", {
    maximumFractionDigits: 2,
  }).format(value);
}

function formatDate(date: string, locale: Locale) {
  return new Intl.DateTimeFormat(locale === "fa" ? "fa-IR" : "en-US", {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(date));
}

export interface TransactionMovementSummaryProps {
  transaction: Transaction;
  store: Store;
}

export function TransactionMovementSummary({
  transaction,
  store,
}: TransactionMovementSummaryProps) {
  const { locale } = useI18n();
  const [firstLine] = transaction.lines;
  if (!firstLine) return <span>—</span>;

  const fromLoc = firstLine.from
    ? store.locations.find((l) => l.id === firstLine.from)
    : undefined;
  const toLoc = firstLine.to
    ? store.locations.find((l) => l.id === firstLine.to)
    : undefined;
  const reason = firstLine.reasonId
    ? store.reasons.find((r) => r.id === firstLine.reasonId)
    : undefined;

  if (transaction.type === "transfer" && fromLoc && toLoc) {
    return (
      <span className="font-mono text-xs">
        {localized(fromLoc, locale)} → {localized(toLoc, locale)}
      </span>
    );
  }

  if (transaction.type === "receive" && toLoc) {
    return <span>{localized(toLoc, locale)}</span>;
  }

  if (fromLoc) {
    return (
      <span>
        {localized(fromLoc, locale)}
        {reason ? ` (${localized(reason, locale)})` : ""}
      </span>
    );
  }

  return reason ? <span>{localized(reason, locale)}</span> : <span>—</span>;
}

export interface TransactionPageProps {
  store: Store;
  transaction: Transaction;
  onBack: () => void;
}

export function TransactionPage({
  store,
  transaction,
  onBack,
}: TransactionPageProps) {
  const { locale, t } = useI18n();
  const meta = actionMeta[transaction.type];
  const user = store.users.find((entry) => entry.id === transaction.userId);

  const nameOf = (entity?: { name: Record<Locale, string> }) =>
    entity ? localized(entity, locale) : "—";

  return (
    <div className="page">
      <PageTitle
        title={t(transaction.type)}
        subtitle={formatDate(transaction.createdAt, locale)}
        leading={
          <IconButton
            className="page-back"
            icon="back"
            label={t("back")}
            onClick={onBack}
          />
        }
      />
      <section className="detail-summary">
        <span className={`activity-row__icon action-card--${meta.tone}`}>
          <Icon name={meta.icon} />
        </span>
        <dl className="detail-summary__facts">
          <div>
            <dt>{t("performedBy")}</dt>
            <dd>{nameOf(user)}</dd>
          </div>
          <div>
            <dt>{t("itemCount")}</dt>
            <dd>{formatNumber(transaction.lines.length, locale)}</dd>
          </div>
        </dl>
        {transaction.flagged && <Badge tone="warning">{t("flagged")}</Badge>}
      </section>
      <div className="transaction-lines">
        {transaction.lines.map((line, index) => {
          const item = store.items.find((entry) => entry.id === line.itemId);
          const reason = store.reasons.find(
            (entry) => entry.id === line.reasonId,
          );
          return (
            <article className="transaction-line" key={index}>
              <div className="transaction-line__head">
                {item && <ItemAvatar item={item} />}
                <strong>{nameOf(item)}</strong>
                <span className="transaction-line__quantity">
                  <strong>{formatNumber(line.quantity, locale)}</strong>
                  <small>{item && t(item.unit)}</small>
                </span>
              </div>
              <dl className="transaction-line__details">
                {line.from && (
                  <div>
                    <dt>{t("source")}</dt>
                    <dd>
                      {nameOf(
                        store.locations.find((entry) => entry.id === line.from),
                      )}
                    </dd>
                  </div>
                )}
                {line.to && (
                  <div>
                    <dt>{t("destination")}</dt>
                    <dd>
                      {nameOf(
                        store.locations.find((entry) => entry.id === line.to),
                      )}
                    </dd>
                  </div>
                )}
                {reason && (
                  <div>
                    <dt>{t("reason")}</dt>
                    <dd>{nameOf(reason)}</dd>
                  </div>
                )}
                {line.description && (
                  <div>
                    <dt>{t("notes")}</dt>
                    <dd>{line.description}</dd>
                  </div>
                )}
              </dl>
            </article>
          );
        })}
      </div>
    </div>
  );
}

export default TransactionPage;
