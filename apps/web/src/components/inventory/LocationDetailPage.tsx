"use client";

import { useEffect, useRef } from "react";
import { countLabel } from "../../lib/count-label";
import { formatNumber } from "../../lib/format";
import { useI18n } from "../../lib/i18n";
import { localized } from "../../lib/inventory-view";
import { itemBalance, type NamedEntity, type StockView } from "../../lib/store";
import { ItemAvatar } from "../ItemAvatar";
import { ClocheEmptyState, IconButton, PageTitle } from "../ui";

export function LocationDetailPage({
  stock,
  location,
  onBack,
}: {
  stock: StockView;
  location: NamedEntity;
  onBack: () => void;
}) {
  const { locale, t } = useI18n();
  const rows = stock.items
    .map((item) => ({
      item,
      balance: itemBalance(stock, item.id, location.id),
    }))
    .filter((row) => row.balance !== 0);
  const panelRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    panelRef.current?.focus();
  }, []);

  // A location page is a balance page; without the permission it would show an
  // empty shelf for every location.
  if (!stock.balancesVisible) {
    return (
      <div className="page space-y-4 max-w-5xl mx-auto px-4 py-6">
        <PageTitle
          title={localized(location, locale)}
          leading={
            <IconButton
              className="page-back"
              icon="back"
              label={t("back")}
              onClick={onBack}
            />
          }
        />
        <ClocheEmptyState
          title={t("stockHidden")}
          description={t("stockHiddenHint")}
        />
      </div>
    );
  }

  return (
    <div
      ref={panelRef}
      tabIndex={-1}
      className="page space-y-4 max-w-5xl mx-auto px-4 py-6 focus:outline-none"
    >
      <PageTitle
        title={localized(location, locale)}
        subtitle={`${formatNumber(rows.length, locale)} ${countLabel("item", rows.length, t)}`}
        leading={
          <IconButton
            className="page-back"
            icon="back"
            label={t("back")}
            onClick={onBack}
          />
        }
      />
      {rows.length ? (
        <div className="management-list">
          {rows.map(({ item, balance }) => {
            const category = stock.categories.find(
              (c) => c.id === item.categoryId,
            );
            return (
              <article className="management-row" key={item.id}>
                <ItemAvatar item={item} />
                <span>
                  <strong>{localized(item, locale)}</strong>
                  {category && <small>{localized(category, locale)}</small>}
                </span>
                <span className="balance-value">
                  <strong>{formatNumber(balance, locale)}</strong>
                  <small>{t(item.unit)}</small>
                </span>
              </article>
            );
          })}
        </div>
      ) : (
        <ClocheEmptyState
          title={t("noStockInLocation")}
          description={t("noStockInLocationHint")}
        />
      )}
    </div>
  );
}
