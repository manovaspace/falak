"use client";

import { Button, Row, SearchInput } from "@manovaspace/ui";
import { useCallback, useRef, useState } from "react";
import { describeSubmitError, isStorageMismatch } from "../../lib/errors";
import { formatNumber } from "../../lib/format";
import { type Locale, useI18n } from "../../lib/i18n";
import { localizedName } from "../../lib/localized-name";
import { type Item, itemBalance, type Store } from "../../lib/store";
import { getOnlineSnapshot } from "../../lib/use-online";
import { useAdaptiveList } from "../../lib/useAdaptiveList";
import Icon, { type IconName } from "../Icon";
import { ItemAvatar } from "../ItemAvatar";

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

export const localized = localizedName;

export function categoryOptions(store: Store, locale: Locale) {
  return store.categories.map((category) => ({
    value: category.id,
    label: localized(category, locale),
  }));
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
      <SearchInput
        className="search-field"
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
    <Row
      role="button"
      tabIndex={0}
      selected={selected}
      aria-pressed={selected}
      className="cursor-pointer"
      onClick={onClick}
      onKeyDown={(event) => {
        if (event.key === "Enter" || event.key === " ") {
          event.preventDefault();
          onClick();
        }
      }}
      leading={<ItemAvatar item={item} />}
      trailing={
        <div className="flex items-center gap-3">
          {source && balanceVisible && (
            <span className="balance-value text-end">
              <strong className="block text-sm">
                {formatNumber(itemBalance(store, item.id, source), locale)}
              </strong>
              <small className="block text-xs text-muted-foreground">
                {t(item.unit)}
              </small>
            </span>
          )}
          {selected && (
            <span className="text-primary flex items-center justify-center">
              <Icon name="check" className="size-4" />
            </span>
          )}
        </div>
      }
    >
      <div className="min-w-0 space-y-0.5">
        <strong className="block truncate text-sm font-semibold">
          {localized(item, locale)}
        </strong>
        <small className="block truncate text-xs text-muted-foreground">
          {localized(category, locale)}
        </small>
        {counted && (
          <small className="block text-xs font-semibold text-success-ink">
            {t("counted")}
          </small>
        )}
      </div>
    </Row>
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
  // State is read a render late, so a second call in the same tick would still
  // see `pending` as false. The ref is set synchronously and blocks it.
  const inFlight = useRef(false);
  const [error, setError] = useState("");
  // A storage mismatch only clears with another destination, so the wizard
  // also offers the way back to the details step while it is showing.
  const [storageMismatch, setStorageMismatch] = useState(false);
  const run = useCallback(
    async (action: () => Promise<void>) => {
      if (inFlight.current) return false;
      inFlight.current = true;
      setPending(true);
      setError("");
      setStorageMismatch(false);
      try {
        await action();
        return true;
      } catch (failure) {
        setStorageMismatch(isStorageMismatch(failure));
        setError(
          describeSubmitError(failure, {
            online: getOnlineSnapshot(),
            networkError: t("networkError"),
            offlineError: t("offlineError"),
            actionFailedFallback: t("actionFailedFallback"),
            storageError: t("storageMismatch"),
            insufficientStock: t("insufficientStock"),
            subscriptionSuspended: t("subscriptionSuspendedError"),
            subscriptionExpired: t("subscriptionExpiredError"),
            planLimitReached: t("planLimitReached"),
          }),
        );
        return false;
      } finally {
        inFlight.current = false;
        setPending(false);
      }
    },
    [t],
  );
  const reset = useCallback(() => {
    setError("");
    setStorageMismatch(false);
  }, []);
  return { pending, error, storageMismatch, run, reset };
}
