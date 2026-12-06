"use client";

import type { ListItemsData } from "@falak/core/api/generated";
import { Button, EmptyState, EntityPagination } from "@manovaspace/ui";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useDialog } from "../../components/Dialog";
import { InlineLoadError } from "../../components/InlineLoadError";
import { ItemAvatar } from "../../components/ItemAvatar";
import { IconButton, ToneBadge } from "../../components/ui";
import { inventoryKeys } from "../../lib/data/inventory";
import { useItemBalancesPage } from "../../lib/data/inventory-detail";
import {
  useCategories,
  useItem,
  useLocation,
  useNames,
} from "../../lib/data/inventory-lookups";
import { useLedgerPage } from "../../lib/data/ledger";
import { itemToUi } from "../../lib/data/mappers";
import { type Locale, useI18n } from "../../lib/i18n";
import type { PageSize } from "../../lib/list";
import { localizedName } from "../../lib/localized-name";
import type {
  CatalogActions,
  CatalogKind,
  Item,
  NamedEntity,
  Store,
} from "../../lib/store";
import { opsApi } from "../../shared/api";
import { apiErrorMessageKey } from "../../shared/errors";

/** Rows per page in the linked-items section of a category or location. */
const LINKED_PAGE_SIZE = 20;

type ItemsQuery = Omit<
  NonNullable<ListItemsData["query"]>,
  "page" | "page_size"
>;

type EntityState = {
  status: "loading" | "ready" | "error" | "missing";
  entity?: Item | NamedEntity;
  retry(): void;
};

/**
 * The entry for `id`, read from its own endpoint: an item or location by id,
 * a category from the category list, a reason from the fixed list.
 */
function useCatalogEntity(
  kind: CatalogKind,
  id: string,
  store: Store,
): EntityState {
  const item = useItem(id, kind === "items");
  const location = useLocation(id, kind === "locations");
  const categories = useCategories(kind === "categories");

  if (kind === "items") {
    return { status: item.status, entity: item.data, retry: item.retry };
  }
  if (kind === "locations") {
    return {
      status: location.status,
      entity: location.data,
      retry: location.retry,
    };
  }
  if (kind === "categories") {
    if (categories.status !== "ready") {
      return { status: categories.status, retry: categories.retry };
    }
    const category = categories.data?.find((entry) => entry.id === id);
    return category
      ? { status: "ready", entity: category, retry: categories.retry }
      : { status: "missing", retry: categories.retry };
  }
  const reason = store.reasons.find((entry) => entry.id === id);
  return reason
    ? { status: "ready", entity: reason, retry: () => undefined }
    : { status: "missing", retry: () => undefined };
}

export default function CatalogDetailPanel({
  kind,
  id,
  store,
  catalog,
  onBack,
  onEdit,
}: {
  kind: CatalogKind;
  id: string;
  store: Store;
  catalog: CatalogActions;
  onBack: () => void;
  onEdit: (entity: Item | NamedEntity) => void;
}) {
  const { locale, t } = useI18n();
  const { confirm } = useDialog();
  const state = useCatalogEntity(kind, id, store);
  const entity = state.entity;

  if (state.status !== "ready" || !entity) {
    const missingTitle =
      kind === "items"
        ? t("itemNotFound")
        : kind === "locations"
          ? t("locationNotFound")
          : t("catalogEntryNotFound");
    return (
      <div className="page catalog-detail">
        <div className="catalog-detail__header">
          <IconButton
            className="page-back border-border bg-card"
            icon="back"
            label={t("back")}
            onClick={onBack}
          />
        </div>
        {state.status === "loading" && (
          <p role="status" className="field-hint">
            {t("loading")}
          </p>
        )}
        {state.status === "error" && (
          <InlineLoadError
            message={t("catalogLoadFailed")}
            onRetry={state.retry}
          />
        )}
        {state.status === "missing" && <EmptyState title={missingTitle} />}
      </div>
    );
  }

  const isActive = entity.active !== false;
  // Waste reasons are a fixed list owned by the API; catalog writes need the
  // manage permission even if the route guard was bypassed.
  const readOnly = kind === "reasons" || !store.canManageCatalog;

  const handleToggleActive = async () => {
    if (isActive) {
      const ok = await confirm({
        title: t("deactivateConfirmTitle"),
        body: t("deactivateConfirmBody"),
        confirmLabel: t("deactivate"),
        tone: "warning",
      });
      if (!ok) return;
    }
    try {
      await catalog.setActive(kind, id, !isActive);
    } catch (error) {
      await confirm({
        title: t("actionFailedTitle"),
        body: t(apiErrorMessageKey(error)),
        confirmLabel: t("close"),
        cancelLabel: "",
        tone: "warning",
      });
    }
  };

  return (
    <div className="page catalog-detail">
      <div className="catalog-detail__header">
        <IconButton
          className="page-back border-border bg-card"
          icon="back"
          label={t("back")}
          onClick={onBack}
        />
        {kind === "items" && <ItemAvatar item={entity as Item} />}
        <div className="catalog-detail__title-wrap">
          <h2>{localizedName(entity, locale)}</h2>
          <div className="catalog-detail__tags">
            <ToneBadge tone={isActive ? "success" : "neutral"}>
              {isActive ? t("active") : t("inactive")}
            </ToneBadge>
            <span className="catalog-detail__subtext">{t(kind)}</span>
          </div>
        </div>
      </div>

      {!readOnly && (
        <div className="catalog-detail__action-bar">
          <Button variant="secondary" onClick={() => onEdit(entity)}>
            {t("edit")}
          </Button>
          <Button variant="secondary" onClick={handleToggleActive}>
            {isActive ? t("deactivate") : t("activate")}
          </Button>
        </div>
      )}

      <div className="catalog-detail__body">
        {kind === "items" && (
          <ItemDetailCards item={entity as Item} store={store} />
        )}
        {kind === "locations" && (
          <LocationDetailCards
            location={entity as NamedEntity}
            store={store}
            locale={locale}
          />
        )}
        {kind === "categories" && (
          <CategoryDetailCards category={entity as NamedEntity} />
        )}
        {kind === "reasons" && (
          <ReasonDetailCards reason={entity as NamedEntity} locale={locale} />
        )}
      </div>
    </div>
  );
}

function ItemDetailCards({ item, store }: { item: Item; store: Store }) {
  const { locale, t, localizeDigits } = useI18n();
  const categories = useCategories();
  const category = categories.data?.find((c) => c.id === item.categoryId);
  const stockLabel =
    item.stock === undefined
      ? "—"
      : `${localizeDigits(String(item.stock))} ${t(item.unit)}`;

  return (
    <div className="detail-cards">
      <section className="section-block">
        <div className="section-heading">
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
function ItemStockByLocation({ item }: { item: Item }) {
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
    <section className="section-block">
      <div className="section-heading">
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
      <div className="management-list">
        {rows.map((row) => {
          const location = names.location(row.location_id);
          return (
            <div key={row.location_id} className="management-row">
              <span>
                <strong>
                  {location ? localizedName(location, locale) : "—"}
                </strong>
              </span>
              <ToneBadge tone={row.current_stock > 0 ? "default" : "neutral"}>
                {localizeDigits(String(row.current_stock))} {t(item.unit)}
              </ToneBadge>
            </div>
          );
        })}
      </div>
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

function LocationDetailCards({
  location,
  store,
  locale,
}: {
  location: NamedEntity;
  store: Store;
  locale: Locale;
}) {
  const { t, localizeDigits } = useI18n();

  return (
    <div className="detail-cards">
      <section className="section-block">
        <div className="section-heading">
          <h3>{t("specifications")}</h3>
        </div>
        <div className="detail-grid">
          <div>
            <dt>{t("storageCondition")}</dt>
            <dd>{location.type ? t(location.type) : t("ambient")}</dd>
          </div>
          {store.balancesVisible && location.itemCount !== undefined && (
            <div>
              <dt>{t("skuCount")}</dt>
              <dd>{localizeDigits(String(location.itemCount))}</dd>
            </div>
          )}
        </div>
      </section>

      {store.balancesVisible && (
        <LinkedItems
          heading={t("storedItems")}
          query={{ location_id: location.id, in_stock: true, sort: "name_asc" }}
          rowEnd="stock"
          locale={locale}
        />
      )}
    </div>
  );
}

function CategoryDetailCards({ category }: { category: NamedEntity }) {
  const { locale, t } = useI18n();

  return (
    <div className="detail-cards">
      <LinkedItems
        heading={t("itemsInCategory")}
        query={{ category_id: category.id, sort: "name_asc" }}
        rowEnd="status"
        showCount
        locale={locale}
      />
    </div>
  );
}

/**
 * One server page of items linked to a category or location. Counts and rows
 * come from `/items` with the link as its filter; nothing is read from the
 * preloaded catalog.
 */
function LinkedItems({
  heading,
  query,
  rowEnd,
  showCount = false,
  locale,
}: {
  heading: string;
  query: ItemsQuery;
  rowEnd: "stock" | "status";
  showCount?: boolean;
  locale: Locale;
}) {
  const { t, localizeDigits } = useI18n();
  const [page, setPage] = useState(1);
  const params = { ...query, page, page_size: LINKED_PAGE_SIZE };
  const result = useQuery({
    queryKey: [...inventoryKeys.items, "linked", params],
    queryFn: () => opsApi.listItems(params),
    placeholderData: (previous) => previous,
  });
  const items = (result.data?.items ?? []).map(itemToUi);
  const total = result.data?.total ?? 0;
  const totalPages = Math.max(1, Math.ceil(total / LINKED_PAGE_SIZE));
  const count =
    showCount && result.data ? ` (${localizeDigits(String(total))})` : "";

  return (
    <section className="section-block">
      <div className="section-heading">
        <h3>
          {heading}
          {count}
        </h3>
      </div>
      {result.isError && (
        <InlineLoadError
          message={t("catalogLoadFailed")}
          onRetry={() => void result.refetch()}
        />
      )}
      <div className="management-list">
        {result.data && total === 0 && (
          <p className="field-hint">{t("empty")}</p>
        )}
        {items.map((item) => (
          <div key={item.id} className="management-row">
            <span>
              <strong>{localizedName(item, locale)}</strong>
            </span>
            {rowEnd === "stock" ? (
              item.stock === undefined ? null : (
                <ToneBadge tone="default">
                  {localizeDigits(String(item.stock))} {t(item.unit)}
                </ToneBadge>
              )
            ) : (
              <ToneBadge tone={item.active !== false ? "success" : "neutral"}>
                {item.active !== false ? t("active") : t("inactive")}
              </ToneBadge>
            )}
          </div>
        ))}
      </div>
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

function ReasonDetailCards({
  reason,
  locale: _locale,
}: {
  reason: NamedEntity;
  locale?: Locale;
}) {
  const { t, localizeDigits } = useI18n();
  // The API counts every ledger line recorded with this reason, across all history.
  const { total: usageCount } = useLedgerPage({ reason_code: reason.id }, 1);

  return (
    <div className="detail-cards">
      <section className="section-block">
        <div className="section-heading">
          <h3>{t("specifications")}</h3>
        </div>
        <div className="detail-grid">
          <div>
            <dt>{t("reasonType")}</dt>
            <dd>{reason.type ? t(reason.type) : "—"}</dd>
          </div>
          <div>
            <dt>{t("requiresDescription")}</dt>
            <dd>{reason.isOther ? t("yes") : t("no")}</dd>
          </div>
          <div>
            <dt>{t("usageCount")}</dt>
            <dd>{localizeDigits(String(usageCount))}</dd>
          </div>
        </div>
      </section>
    </div>
  );
}
