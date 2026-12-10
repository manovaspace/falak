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
    <div className="flex flex-col gap-6">
      <section className="mt-9 md:mt-12">
        <div className="flex items-center justify-between mb-4">
          <h3>{t("specifications")}</h3>
        </div>
        <dl className="m-0 grid grid-cols-2 gap-4 rounded-xl border border-border bg-card p-4">
          <div>
            <dt className="mb-1 text-xs text-muted-foreground">
              {t("storageCondition")}
            </dt>
            <dd className="m-0 text-sm font-semibold">
              {location.type ? t(location.type) : t("ambient")}
            </dd>
          </div>
          {store.balancesVisible && location.itemCount !== undefined && (
            <div>
              <dt className="mb-1 text-xs text-muted-foreground">
                {t("skuCount")}
              </dt>
              <dd className="m-0 text-sm font-semibold">
                {localizeDigits(String(location.itemCount))}
              </dd>
            </div>
          )}
        </dl>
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
