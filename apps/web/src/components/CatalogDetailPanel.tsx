"use client";

import { type Locale, useI18n } from "../lib/i18n";
import {
  type CatalogKind,
  canDeleteCatalogEntity,
  deleteCatalogEntity,
  type Item,
  itemBalance,
  type NamedEntity,
  type Store,
  setCatalogEntityActive,
} from "../lib/store";
import { useDialog } from "./Dialog";
import { Badge, Button, IconButton } from "./ui";

function localized(entity: { name: Record<Locale, string> }, locale: Locale) {
  return entity.name[locale];
}

export default function CatalogDetailPanel({
  kind,
  id,
  store,
  update,
  onBack,
  onEdit,
}: {
  kind: CatalogKind;
  id: string;
  store: Store;
  update: (updater: (store: Store) => Store) => void;
  onBack: () => void;
  onEdit: () => void;
}) {
  const { locale, t } = useI18n();
  const { confirm } = useDialog();

  const entity =
    kind === "items"
      ? store.items.find((i) => i.id === id)
      : (store[kind] as NamedEntity[]).find((e) => e.id === id);

  if (!entity) return null;

  const isActive = entity.active !== false;
  const deleteCheck = canDeleteCatalogEntity(store, kind, id);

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
    update((current) => setCatalogEntityActive(current, kind, id, !isActive));
  };

  const handleDelete = async () => {
    if (!deleteCheck.allowed) {
      const reasonKey =
        deleteCheck.reasonCode === "has_balance" ||
        deleteCheck.reasonCode === "has_transactions"
          ? "cannotDeleteItemWithTransactions"
          : deleteCheck.reasonCode === "has_linked_items"
            ? "cannotDeleteCategoryWithItems"
            : deleteCheck.reasonCode === "has_location_stock"
              ? "cannotDeleteLocationWithStock"
              : "cannotDeleteReasonWithMovements";

      await confirm({
        title: t("cannotDeleteTitle"),
        body: t(reasonKey),
        confirmLabel: t("close"),
        cancelLabel: "",
        tone: "warning",
      });
      return;
    }

    const ok = await confirm({
      title: t("deleteConfirmTitle"),
      body: t("deleteConfirmBody"),
      confirmLabel: t("delete"),
      tone: "danger",
    });
    if (!ok) return;

    update((current) => deleteCatalogEntity(current, kind, id));
    onBack();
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
        <div className="catalog-detail__title-wrap">
          <h2>{localized(entity, locale)}</h2>
          <div className="catalog-detail__tags">
            <Badge tone={isActive ? "success" : "neutral"}>
              {isActive ? t("active") : t("inactive")}
            </Badge>
            <span className="catalog-detail__subtext">{t(kind)}</span>
          </div>
        </div>
      </div>

      <div className="catalog-detail__action-bar">
        <Button variant="secondary" onClick={onEdit}>
          {t("edit")}
        </Button>
        <Button variant="secondary" onClick={handleToggleActive}>
          {isActive ? t("deactivate") : t("activate")}
        </Button>
        <Button
          variant="danger"
          onClick={handleDelete}
          title={!deleteCheck.allowed ? t("cannotDeleteTitle") : undefined}
        >
          {t("delete")}
        </Button>
      </div>

      <div className="catalog-detail__body">
        {kind === "items" && (
          <ItemDetailCards
            item={entity as Item}
            store={store}
            locale={locale}
          />
        )}
        {kind === "locations" && (
          <LocationDetailCards
            location={entity as NamedEntity}
            store={store}
            locale={locale}
          />
        )}
        {kind === "categories" && (
          <CategoryDetailCards
            category={entity as NamedEntity}
            store={store}
            locale={locale}
          />
        )}
        {kind === "reasons" && (
          <ReasonDetailCards
            reason={entity as NamedEntity}
            store={store}
            locale={locale}
          />
        )}
      </div>
    </div>
  );
}

function ItemDetailCards({
  item,
  store,
  locale,
}: {
  item: Item;
  store: Store;
  locale: Locale;
}) {
  const { t, localizeDigits } = useI18n();
  const category = store.categories.find((c) => c.id === item.categoryId);
  const total = itemBalance(store, item.id);

  return (
    <div className="detail-cards">
      <section className="section-block">
        <div className="section-heading">
          <h3>{t("specifications")}</h3>
        </div>
        <div className="detail-grid">
          <div>
            <dt>{t("category")}</dt>
            <dd>{category ? localized(category, locale) : "—"}</dd>
          </div>
          <div>
            <dt>{t("unit")}</dt>
            <dd>{t(item.unit)}</dd>
          </div>
          <div>
            <dt>{t("storageCondition")}</dt>
            <dd>{t(item.condition)}</dd>
          </div>
          <div>
            <dt>{t("totalStock")}</dt>
            <dd>
              {localizeDigits(String(total))} {t(item.unit)}
            </dd>
          </div>
        </div>
      </section>

      <section className="section-block">
        <div className="section-heading">
          <h3>{t("stockByLocation")}</h3>
        </div>
        <div className="management-list">
          {store.locations.map((loc) => {
            const bal = store.balances[`${item.id}:${loc.id}`] || 0;
            return (
              <div key={loc.id} className="management-row">
                <span>
                  <strong>{localized(loc, locale)}</strong>
                </span>
                <Badge tone={bal > 0 ? "default" : "neutral"}>
                  {localizeDigits(String(bal))} {t(item.unit)}
                </Badge>
              </div>
            );
          })}
        </div>
      </section>
    </div>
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
  const storedItems = store.items.filter(
    (item) => (store.balances[`${item.id}:${location.id}`] || 0) > 0,
  );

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
          <div>
            <dt>{t("skuCount")}</dt>
            <dd>{localizeDigits(String(storedItems.length))}</dd>
          </div>
        </div>
      </section>

      <section className="section-block">
        <div className="section-heading">
          <h3>{t("storedItems")}</h3>
        </div>
        <div className="management-list">
          {storedItems.length === 0 && (
            <p className="field-hint">{t("empty")}</p>
          )}
          {storedItems.map((item) => {
            const bal = store.balances[`${item.id}:${location.id}`] || 0;
            return (
              <div key={item.id} className="management-row">
                <span>
                  <strong>{localized(item, locale)}</strong>
                </span>
                <Badge tone="default">
                  {localizeDigits(String(bal))} {t(item.unit)}
                </Badge>
              </div>
            );
          })}
        </div>
      </section>
    </div>
  );
}

function CategoryDetailCards({
  category,
  store,
  locale,
}: {
  category: NamedEntity;
  store: Store;
  locale: Locale;
}) {
  const { t, localizeDigits } = useI18n();
  const linkedItems = store.items.filter(
    (item) => item.categoryId === category.id,
  );

  return (
    <div className="detail-cards">
      <section className="section-block">
        <div className="section-heading">
          <h3>
            {t("itemsInCategory")} ({localizeDigits(String(linkedItems.length))}
            )
          </h3>
        </div>
        <div className="management-list">
          {linkedItems.length === 0 && (
            <p className="field-hint">{t("empty")}</p>
          )}
          {linkedItems.map((item) => (
            <div key={item.id} className="management-row">
              <span>
                <strong>{localized(item, locale)}</strong>
              </span>
              <Badge tone={item.active !== false ? "success" : "neutral"}>
                {item.active !== false ? t("active") : t("inactive")}
              </Badge>
            </div>
          ))}
        </div>
      </section>
    </div>
  );
}

function ReasonDetailCards({
  reason,
  store,
  locale: _locale,
}: {
  reason: NamedEntity;
  store: Store;
  locale?: Locale;
}) {
  const { t, localizeDigits } = useI18n();
  const usageCount = store.transactions.reduce(
    (count, tx) =>
      count +
      tx.lines.filter((l) => l.reason === reason.id || l.reasonId === reason.id)
        .length,
    0,
  );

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
