"use client";

import { EntityPagination, Row, RowList } from "@manovaspace/ui";
import { useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { ToneBadge } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import type { PageSize } from "../../../lib/list";
import { localizedName } from "../../../lib/localized-name";
import type { Item, Store } from "../../../lib/store";
import { useItemBalancesPage } from "../api/detail";
import { useCategories, useNames } from "../api/lookups";
import { ItemUnitConversions } from "./ItemUnitConversions";

export function ItemDetailCards({ item, store }: { item: Item; store: Store }) {
  const { locale, t, localizeDigits } = useI18n();
  const categories = useCategories();
  const category = categories.data?.find((c) => c.id === item.categoryId);
  const stockLabel =
    item.stock === undefined
      ? "—"
      : `${localizeDigits(String(item.stock))} ${t(item.unit)}`;

  return (
    <div className="detail-cards">
      <section className="mt-9 md:mt-12">
        <div className="flex items-center justify-between mb-4">
          <h3>{t("specifications")}</h3>
        </div>
        <div className="detail-grid">
          <div>
            <dt>{t("category")}</dt>
            <dd>{category ? localizedName(category, locale) : "—"}</dd>
          </div>
          <div>
            <dt>{t("unit")}</dt>
            <dd>{t(item.unit)}</dd>
          </div>
          <div>
            <dt>{t("storageCondition")}</dt>
            <dd>{t(item.condition)}</dd>
          </div>
          {store.balancesVisible && (
            <div>
              <dt>{t("totalStock")}</dt>
              <dd>{stockLabel}</dd>
            </div>
          )}
        </div>
      </section>

      {store.balancesVisible && <ItemStockByLocation item={item} />}
      <ItemUnitConversions item={item} />
    </div>
  );
}

/** Stock rows per page in the stock-by-location section. */
const STOCK_PAGE_SIZE: PageSize = 10;

/**
 * Stock of one item at each location that has ledger rows for it. Locations
 * with no movements are not listed; they hold no stock to show. One server
 * page at a time, so an item with many locations is never cut off.
 */
export function ItemStockByLocation({ item }: { item: Item }) {
  const { locale, t, localizeDigits } = useI18n();
  // Stored with the item it belongs to, so a different item starts at page 1.
  const [pageState, setPageState] = useState({ itemId: item.id, page: 1 });
  const page = pageState.itemId === item.id ? pageState.page : 1;
  const setPage = (next: number) =>
    setPageState({ itemId: item.id, page: next });
  const balances = useItemBalancesPage(item.id, page, STOCK_PAGE_SIZE, true);
  const rows = balances.items;
  const totalPages = Math.max(1, Math.ceil(balances.total / STOCK_PAGE_SIZE));
  const names = useNames({
    itemIds: [],
    locationIds: rows.map((row) => row.location_id),
  });

  return (
    <section className="mt-9 md:mt-12">
      <div className="flex items-center justify-between mb-4">
        <h3>{t("stockByLocation")}</h3>
      </div>
      {balances.status === "error" && (
        <InlineLoadError
          message={t("catalogLoadFailed")}
          onRetry={balances.retry}
        />
      )}
      {balances.status === "loading" && (
        <p role="status" className="field-hint">
          {t("loading")}
        </p>
      )}
      {balances.status === "ready" && balances.total === 0 && (
        <p className="field-hint">{t("empty")}</p>
      )}
      {rows.length > 0 && (
        <RowList>
          {rows.map((row) => {
            const location = names.location(row.location_id);
            return (
              <Row
                key={row.location_id}
                trailing={
                  <ToneBadge
                    tone={row.current_stock > 0 ? "default" : "neutral"}
                  >
                    {localizeDigits(String(row.current_stock))} {t(item.unit)}
                  </ToneBadge>
                }
              >
                <span className="min-w-0 flex-1 text-start">
                  <strong>
                    {location ? localizedName(location, locale) : "—"}
                  </strong>
                </span>
              </Row>
            );
          })}
        </RowList>
      )}
      {totalPages > 1 && (
        <EntityPagination
          page={page}
          totalPages={totalPages}
          prevLabel={t("paginationPrevious")}
          nextLabel={t("paginationNext")}
          pageOf={({ page: p, total: tot }) =>
            t("expensesPageOf")
              .replace("{page}", String(p))
              .replace("{of}", String(tot))
          }
          onPageChange={setPage}
          locale={locale === "fa" ? "fa-IR" : "en-US"}
        />
      )}
    </section>
  );
}
