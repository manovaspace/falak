"use client";

import { Row, RowList } from "@manovaspace/ui";
import { formatNumber } from "../lib/format";
import { type Locale, useI18n } from "../lib/i18n";
import { actionMeta } from "../lib/operations";
import type { Store, Transaction } from "../lib/store";
import Icon from "./Icon";
import { IconButton, PageTitle, ToneBadge } from "./ui";
import { ItemAvatar } from "./wizards";

function localized(entity: { name: Record<Locale, string> }, locale: Locale) {
  return entity.name[locale];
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
      <span className="text-xs">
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
        {transaction.flagged && (
          <ToneBadge tone="warning">{t("flagged")}</ToneBadge>
        )}
      </section>
      <RowList variant="inset" className="transaction-lines">
        {transaction.lines.map((line, index) => {
          const item = store.items.find((entry) => entry.id === line.itemId);
          const reason = store.reasons.find(
            (entry) => entry.id === line.reasonId,
          );
          return (
            <Row
              key={index}
              leading={item && <ItemAvatar item={item} />}
              trailing={
                <span className="transaction-line__quantity">
                  <strong>{formatNumber(line.quantity, locale)}</strong>
                  <small>{item && t(item.unit)}</small>
                </span>
              }
            >
              <div className="min-w-0 space-y-1.5">
                <strong className="block text-sm font-semibold">
                  {nameOf(item)}
                </strong>
                {(line.from || line.to || reason || line.description) && (
                  <dl className="grid gap-1 text-xs">
                    {line.from && (
                      <div className="flex items-center justify-between gap-2">
                        <dt className="text-muted-foreground">{t("source")}</dt>
                        <dd className="font-medium text-foreground">
                          {nameOf(
                            store.locations.find(
                              (entry) => entry.id === line.from,
                            ),
                          )}
                        </dd>
                      </div>
                    )}
                    {line.to && (
                      <div className="flex items-center justify-between gap-2">
                        <dt className="text-muted-foreground">
                          {t("destination")}
                        </dt>
                        <dd className="font-medium text-foreground">
                          {nameOf(
                            store.locations.find(
                              (entry) => entry.id === line.to,
                            ),
                          )}
                        </dd>
                      </div>
                    )}
                    {reason && (
                      <div className="flex items-center justify-between gap-2">
                        <dt className="text-muted-foreground">{t("reason")}</dt>
                        <dd className="font-medium text-foreground">
                          {nameOf(reason)}
                        </dd>
                      </div>
                    )}
                    {line.description && (
                      <div className="flex items-center justify-between gap-2">
                        <dt className="text-muted-foreground">{t("notes")}</dt>
                        <dd className="font-medium text-foreground">
                          {line.description}
                        </dd>
                      </div>
                    )}
                  </dl>
                )}
              </div>
            </Row>
          );
        })}
      </RowList>
    </div>
  );
}

export default TransactionPage;
