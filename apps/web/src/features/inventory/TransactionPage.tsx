"use client";

import { Row, RowList } from "@manovaspace/ui";
import { useMemo } from "react";
import Icon from "../../components/Icon";
import { ToneIcon } from "../../components/ToneIcon";
import { BackButton, PageTitle, ToneBadge } from "../../components/ui";
import { ItemAvatar } from "../../components/wizards";
import { type Locale, useI18n } from "../../lib/i18n";
import { localizedName } from "../../lib/localized-name";
import { actionMeta } from "../../lib/operations";
import type { InventoryTransaction, Store } from "../../lib/store";
import { formatNumber } from "../../shared/format";
import { formatDateTime } from "../../shared/format-date";
import { useNames } from "./api/lookups";
import {
  NAME_PLACEHOLDER_CLASS,
  transactionNameRefs,
} from "./model/activity-lookups";
import type { NameLookup } from "./model/lookups";

export interface TransactionMovementSummaryProps {
  transaction: InventoryTransaction;
  store: Store;
  names: NameLookup;
}

export function TransactionMovementSummary({
  transaction,
  store,
  names,
}: TransactionMovementSummaryProps) {
  const { locale } = useI18n();
  const [firstLine] = transaction.lines;
  if (!firstLine) return <span>—</span>;

  const fromLoc = firstLine.from ? names.location(firstLine.from) : undefined;
  const toLoc = firstLine.to ? names.location(firstLine.to) : undefined;
  const reason = firstLine.reasonId
    ? store.reasons.find((r) => r.id === firstLine.reasonId)
    : undefined;
  // Only a location still being fetched shows a placeholder; a name that never
  // resolves falls through to the summary built from what is known.
  const pending =
    names.status === "loading" &&
    ((firstLine.from && !fromLoc) || (firstLine.to && !toLoc));
  if (pending)
    return (
      <span
        data-slot="skeleton"
        className={NAME_PLACEHOLDER_CLASS}
        aria-hidden="true"
      />
    );

  if (transaction.type === "transfer" && fromLoc && toLoc) {
    return (
      <span className="text-xs">
        {localizedName(fromLoc, locale)} → {localizedName(toLoc, locale)}
      </span>
    );
  }

  if (transaction.type === "receive" && toLoc) {
    return <span>{localizedName(toLoc, locale)}</span>;
  }

  if (fromLoc) {
    return (
      <span>
        {localizedName(fromLoc, locale)}
        {reason ? ` (${localizedName(reason, locale)})` : ""}
      </span>
    );
  }

  return reason ? <span>{localizedName(reason, locale)}</span> : <span>—</span>;
}

export interface TransactionPageProps {
  store: Store;
  transaction: InventoryTransaction;
  /** Operator who made the transaction; from the ledger row, not the directory. */
  operatorName?: string;
  /** True when the caller lacks access to some locations in this transaction. */
  hasHiddenLines?: boolean;
  onBack: () => void;
}

export function TransactionPage({
  store,
  transaction,
  operatorName,
  hasHiddenLines,
  onBack,
}: TransactionPageProps) {
  const { locale, t } = useI18n();
  const meta = actionMeta[transaction.type];
  const refs = useMemo(() => transactionNameRefs([transaction]), [transaction]);
  const names = useNames(refs);

  // A name still loading shows a placeholder; one that never resolves (deleted
  // or foreign) shows a dash.
  const pendingPlaceholder = names.status === "loading";
  const nameOrPlaceholder = (entity?: { name: Record<Locale, string> }) => {
    if (entity) return localizedName(entity, locale);
    return pendingPlaceholder ? (
      <span
        data-slot="skeleton"
        className={NAME_PLACEHOLDER_CLASS}
        aria-hidden="true"
      />
    ) : (
      "—"
    );
  };

  return (
    <div className="pt-12 pb-8 max-[35rem]:pt-8">
      <PageTitle
        title={t(transaction.type)}
        subtitle={formatDateTime(transaction.createdAt, locale)}
        leading={<BackButton label={t("back")} onClick={onBack} />}
      />
      <section className="mb-5 flex flex-wrap items-center gap-4 rounded-lg border border-border bg-card px-5 py-4 shadow-sm">
        <ToneIcon tone={meta.tone}>
          <Icon name={meta.icon} />
        </ToneIcon>
        <dl className="m-0 flex flex-1 flex-wrap gap-6">
          <div className="grid">
            <dt className="text-xs text-muted-foreground">
              {t("performedBy")}
            </dt>
            <dd className="mt-0.5 text-sm font-semibold">
              {operatorName ?? "—"}
            </dd>
          </div>
          <div className="grid">
            <dt className="text-xs text-muted-foreground">{t("itemCount")}</dt>
            <dd className="mt-0.5 text-sm font-semibold">
              {formatNumber(transaction.lines.length, locale)}
            </dd>
          </div>
        </dl>
        {transaction.flagged && (
          <ToneBadge tone="warning">{t("flagged")}</ToneBadge>
        )}
      </section>
      {hasHiddenLines && (
        <p
          role="status"
          className="mb-3 rounded-lg border border-border bg-muted/40 px-3 py-2 text-xs text-muted-foreground"
        >
          {t("partialTransactionNotice")}
        </p>
      )}
      <RowList variant="inset">
        {transaction.lines.map((line, index) => {
          const item = names.item(line.itemId);
          const reason = store.reasons.find(
            (entry) => entry.id === line.reasonId,
          );
          return (
            <Row
              key={index}
              leading={item && <ItemAvatar item={item} />}
              trailing={
                <span className="grid text-end">
                  <strong className="text-base">
                    {formatNumber(line.quantity, locale)}
                  </strong>
                  <small className="mt-0.5 text-xs text-muted-foreground">
                    {item && t(item.unit)}
                  </small>
                </span>
              }
            >
              <div className="min-w-0 space-y-1.5">
                <strong className="block text-sm font-semibold">
                  {nameOrPlaceholder(item)}
                </strong>
                {(line.from || line.to || reason || line.description) && (
                  <dl className="grid gap-1 text-xs">
                    {line.from && (
                      <div className="flex items-center justify-between gap-2">
                        <dt className="text-muted-foreground">{t("source")}</dt>
                        <dd className="font-medium text-foreground">
                          {nameOrPlaceholder(names.location(line.from))}
                        </dd>
                      </div>
                    )}
                    {line.to && (
                      <div className="flex items-center justify-between gap-2">
                        <dt className="text-muted-foreground">
                          {t("destination")}
                        </dt>
                        <dd className="font-medium text-foreground">
                          {nameOrPlaceholder(names.location(line.to))}
                        </dd>
                      </div>
                    )}
                    {reason && (
                      <div className="flex items-center justify-between gap-2">
                        <dt className="text-muted-foreground">{t("reason")}</dt>
                        <dd className="font-medium text-foreground">
                          {nameOrPlaceholder(reason)}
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
