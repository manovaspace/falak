"use client";

import { type Locale, useI18n } from "../../../lib/i18n";
import type { NamedEntity, Store } from "../../../lib/store";
import { LinkedItems } from "./LinkedItems";

export function LocationDetailCards({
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
