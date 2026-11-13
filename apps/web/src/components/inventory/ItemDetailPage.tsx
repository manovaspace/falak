"use client";

import { RowList } from "@manovaspace/ui";
import { useEffect, useRef } from "react";
import { useLedgerPage } from "../../lib/data/ledger";
import { formatNumber } from "../../lib/format";
import { useI18n } from "../../lib/i18n";
import { localized } from "../../lib/inventory-view";
import {
  type Item,
  itemBalance,
  itemMovements,
  type StockView,
  stockStatus,
} from "../../lib/store";
import { InlineLoadError } from "../InlineLoadError";
import { ItemAvatar } from "../ItemAvatar";
import { EmptyPanel, IconButton, PageTitle } from "../ui";
import { ItemMovementRow } from "./ItemMovementRow";
import { StockStatusBadge } from "./StockStatusBadge";

const RECENT_MOVEMENT_LIMIT = 10;

export function ItemDetailPage({
  stock,
  item,
  onBack,
}: {
  stock: StockView;
  item: Item;
  onBack: () => void;
}) {
  const { locale, t } = useI18n();
  const category = stock.categories.find(
    (entry) => entry.id === item.categoryId,
  );
  const { transactions, isError, retry } = useLedgerPage(
    { item_ids: item.id },
    RECENT_MOVEMENT_LIMIT,
  );
  const movements = itemMovements(transactions, item.id).slice(
    0,
    RECENT_MOVEMENT_LIMIT,
  );
  const panelRef = useRef<HTMLDivElement>(null);

  // The row that opened this view is gone; put focus on the detail panel so
  // keyboard users stay oriented. InventoryPage returns focus to the row on back.
  useEffect(() => {
    panelRef.current?.focus();
  }, []);

  return (
    <div
      ref={panelRef}
      tabIndex={-1}
      className="page space-y-4 max-w-5xl mx-auto px-4 py-6 focus:outline-none"
    >
      <PageTitle
        title={localized(item, locale)}
        subtitle={category ? localized(category, locale) : undefined}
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
        <ItemAvatar item={item} />
        {stock.balancesVisible ? (
          <dl className="detail-summary__facts">
            <div>
              <dt>{t("totalStock")}</dt>
              <dd>
                {formatNumber(itemBalance(stock, item.id), locale)}{" "}
                {t(item.unit)}
              </dd>
            </div>
            <div>
              <dt>{t("minimumStock")}</dt>
              <dd>
                {item.minStock === undefined
                  ? t("notSet")
                  : `${formatNumber(item.minStock, locale)} ${t(item.unit)}`}
              </dd>
            </div>
            <div>
              <dt>{t("status")}</dt>
              <dd>
                <StockStatusBadge status={stockStatus(stock, item)} />
              </dd>
            </div>
          </dl>
        ) : (
          <p className="text-sm text-muted-foreground">{t("stockHidden")}</p>
        )}
      </section>
      {stock.balancesVisible && (
        <section className="section-block">
          <div className="section-heading">
            <h2>{t("stockByLocation")}</h2>
          </div>
          <div className="management-list">
            {stock.locations.map((location) => (
              <article className="management-row" key={location.id}>
                <span className="list-dot" />
                <span>
                  <strong>{localized(location, locale)}</strong>
                </span>
                <span className="balance-value">
                  <strong>
                    {formatNumber(
                      itemBalance(stock, item.id, location.id),
                      locale,
                    )}
                  </strong>
                  <small>{t(item.unit)}</small>
                </span>
              </article>
            ))}
          </div>
        </section>
      )}
      <section className="section-block">
        <div className="section-heading">
          <h2>{t("recentActivity")}</h2>
        </div>
        {isError ? (
          <InlineLoadError message={t("historyLoadFailed")} onRetry={retry} />
        ) : movements.length ? (
          <RowList variant="inset" className="activity-list">
            {movements.map((movement, index) => (
              <ItemMovementRow
                key={`${movement.transaction.id}-${index}`}
                locations={stock.locations}
                item={item}
                movement={movement}
              />
            ))}
          </RowList>
        ) : (
          <EmptyPanel title={t("noActivity")} />
        )}
      </section>
    </div>
  );
}
