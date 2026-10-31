"use client";

import { Button } from "@manovaspace/ui";
import { useCallback, useState } from "react";
import { describeSubmitError } from "../../lib/errors";
import { type Locale, useI18n } from "../../lib/i18n";
import { type Item, itemBalance, type Store } from "../../lib/store";
import { getOnlineSnapshot } from "../../lib/use-online";
import { useAdaptiveList } from "../../lib/useAdaptiveList";
import Icon, { type IconName } from "../Icon";
import { ItemAvatar } from "../ItemAvatar";
import { SearchField } from "../ui";

export { ItemAvatar };

export type DraftLine = {
  quantity: string;
  destination: string;
  reason: string;
  description: string;
};

export function createDraftLine(destination = ""): DraftLine {
  return { quantity: "", destination, reason: "", description: "" };
}

export function localized(
  entity: { name: Record<Locale, string> },
  locale: Locale,
) {
  return entity.name[locale];
}

export function categoryOptions(store: Store, locale: Locale) {
  return store.categories.map((category) => ({
    value: category.id,
    label: localized(category, locale),
  }));
}

export function formatNumber(value: number, locale: Locale) {
  return new Intl.NumberFormat(locale === "fa" ? "fa-IR" : "en-US", {
    maximumFractionDigits: 2,
  }).format(value);
}

export function LocationSelector({
  store,
  value,
  onChange,
}: {
  store: Store;
  value: string;
  onChange: (id: string) => void;
}) {
  const { locale, t } = useI18n();
  const { query, setQuery, visibleItems, hasMore, loadMore, remainingCount } =
    useAdaptiveList(store.locations, {
      filter: (entry, q) =>
        localized(entry, locale).toLowerCase().includes(q.toLowerCase()),
      chunkSize: 12,
    });

  return (
    <>
      <SearchField
        value={query}
        onChange={(event) => setQuery(event.target.value)}
        placeholder={t("searchLocations")}
      />
      <div className="location-grid">
        {visibleItems.map((location) => (
          <button
            type="button"
            key={location.id}
            className={
              value === location.id
                ? "location-card is-selected"
                : "location-card"
            }
            onClick={() => onChange(location.id)}
          >
            <span>
              <Icon name="location" />
            </span>
            <strong>{localized(location, locale)}</strong>
            {value === location.id && <Icon name="check" />}
          </button>
        ))}
      </div>
      {hasMore && (
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={loadMore}
          className="w-full mt-2 text-xs"
        >
          {t("showMore")} (+{remainingCount})
        </Button>
      )}
    </>
  );
}

export function ItemSelectCard({
  item,
  store,
  source,
  selected,
  counted = false,
  balanceVisible = true,
  onClick,
}: {
  item: Item;
  store: Store;
  source?: string;
  selected: boolean;
  counted?: boolean;
  /** False when this flow may not know the item's stock at the source. */
  balanceVisible?: boolean;
  onClick: () => void;
}) {
  const { locale, t } = useI18n();
  const category = store.categories.find(
    (entry) => entry.id === item.categoryId,
  )!;
  return (
    <button
      type="button"
      className={
        selected
          ? "entity-card selectable is-selected"
          : "entity-card selectable"
      }
      aria-pressed={selected}
      onClick={onClick}
    >
      <ItemAvatar item={item} />
      <span className="entity-card__copy">
        <strong>{localized(item, locale)}</strong>
        <small>{localized(category, locale)}</small>
        {counted && (
          <small className="font-semibold text-success-ink">
            {t("counted")}
          </small>
        )}
      </span>
      {source && balanceVisible && (
        <span className="balance-value">
          <strong>
            {formatNumber(itemBalance(store, item.id, source), locale)}
          </strong>
          <small>{t(item.unit)}</small>
        </span>
      )}
      <span className="selection-check">
        <Icon name="check" />
      </span>
    </button>
  );
}

export function ReviewContext({
  icon,
  label,
  value,
}: {
  icon: IconName;
  label: string;
  value: string;
}) {
  return (
    <div className="review-context">
      <Icon name={icon} />
      <span>
        <small>{label}</small>
        <strong>{value}</strong>
      </span>
    </div>
  );
}

/** Tracks an async submit so wizards can block double sends and show failures. */
export function useSubmitState() {
  const { t } = useI18n();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");
  const run = useCallback(
    async (action: () => Promise<void>) => {
      if (pending) return false;
      setPending(true);
      setError("");
      try {
        await action();
        return true;
      } catch (failure) {
        setError(
          describeSubmitError(failure, {
            online: getOnlineSnapshot(),
            networkError: t("networkError"),
            offlineError: t("offlineError"),
            actionFailedFallback: t("actionFailedFallback"),
          }),
        );
        return false;
      } finally {
        setPending(false);
      }
    },
    [pending, t],
  );
  return { pending, error, run };
}

/**
 * A failed submit with an explicit retry. The retry is opt-in: the wizard
 * passes its own submit function, so nothing is re-sent automatically.
 */
export function SubmitError({
  message,
  onRetry,
}: {
  message: string;
  onRetry?: () => void;
}) {
  const { t } = useI18n();
  if (!message) return null;
  return (
    <div
      role="alert"
      className="mb-2 flex flex-col gap-2 text-sm sm:flex-row sm:items-center sm:justify-between"
    >
      <p className="font-medium text-destructive">{message}</p>
      {onRetry ? (
        <Button
          type="button"
          variant="outline"
          size="sm"
          className="self-start shrink-0 sm:self-auto"
          onClick={onRetry}
        >
          {t("retry")}
        </Button>
      ) : null}
    </div>
  );
}
