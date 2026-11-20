"use client";

import {
  cn,
  EntityPagination,
  Popover,
  PopoverContent,
  PopoverTrigger,
  Row,
  SearchInput,
} from "@manovaspace/ui";
import { useCallback, useRef, useState } from "react";
import { useInventoryLocationsPage } from "../../lib/data/inventory";
import { describeSubmitError, isStorageMismatch } from "../../lib/errors";
import { formatNumber } from "../../lib/format";
import { useI18n } from "../../lib/i18n";
import { defaultInventoryListState } from "../../lib/inventory-list";
import { localizedName } from "../../lib/localized-name";
import type { Item } from "../../lib/store";
import { getOnlineSnapshot } from "../../lib/use-online";
import Icon, { type IconName } from "../Icon";
import { InlineLoadError } from "../InlineLoadError";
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

/** Rows per page of a location picker. */
const LOCATION_PAGE_SIZE = 10;

/** Previous and next controls with "page x of y", for server-paged pickers. */
export function PickerPagination({
  page,
  total,
  pageSize,
  onPageChange,
}: {
  page: number;
  total: number;
  pageSize: number;
  onPageChange: (page: number) => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const totalPages = Math.max(1, Math.ceil(total / pageSize));
  if (totalPages <= 1) return null;
  return (
    <EntityPagination
      page={Math.min(Math.max(1, page), totalPages)}
      totalPages={totalPages}
      prevLabel={t("paginationPrevious")}
      nextLabel={t("paginationNext")}
      pageOf={({ page: p, total: tot }) =>
        t("pageOf")
          .replace("{page}", localizeDigits(String(p)))
          .replace("{total}", localizeDigits(String(tot)))
      }
      onPageChange={onPageChange}
      locale={locale === "fa" ? "fa-IR" : "en-US"}
    />
  );
}

/**
 * Source location picker. Search and paging run on the server; the cards are
 * the current page only.
 */
export function LocationSelector({
  value,
  onChange,
}: {
  value: string;
  onChange: (id: string) => void;
}) {
  const { locale, t } = useI18n();
  const [query, setQuery] = useState("");
  const [page, setPage] = useState(1);
  const locations = useInventoryLocationsPage(
    {
      ...defaultInventoryListState,
      q: query.trim(),
      page,
      size: LOCATION_PAGE_SIZE,
    },
    true,
  );

  return (
    <>
      <SearchInput
        className="search-field"
        value={query}
        onChange={(event) => {
          setQuery(event.target.value);
          setPage(1);
        }}
        placeholder={t("searchLocations")}
      />
      {locations.status === "error" ? (
        <InlineLoadError
          message={t("listLoadFailed")}
          onRetry={locations.retry}
        />
      ) : (
        <div className="location-grid">
          {locations.items.map((location) => (
            <button
              type="button"
              key={location.id}
              className={
                value === location.id
                  ? "location-card is-selected"
                  : "location-card"
              }
              aria-pressed={value === location.id}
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
      )}
      <PickerPagination
        page={page}
        total={locations.total}
        pageSize={LOCATION_PAGE_SIZE}
        onPageChange={setPage}
      />
    </>
  );
}

/**
 * Compact location picker in a popover, searched on the server while open.
 * `exclude` hides ids that cannot be chosen (the source, taken destinations).
 */
export function LocationSearchSelect({
  value,
  valueLabel,
  onChange,
  exclude,
  placeholder,
  className,
}: {
  value: string;
  /** Localized name of `value`, shown on the trigger. */
  valueLabel: string;
  onChange: (id: string) => void;
  exclude: readonly string[];
  placeholder: string;
  className?: string;
}) {
  const { locale, t } = useI18n();
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const locations = useInventoryLocationsPage(
    {
      ...defaultInventoryListState,
      q: query.trim(),
      page: 1,
      size: LOCATION_PAGE_SIZE,
    },
    open,
  );
  const options = locations.items.filter(
    (location) => !exclude.includes(location.id),
  );

  return (
    <Popover
      open={open}
      onOpenChange={(next: boolean) => {
        setOpen(next);
        if (!next) setQuery("");
      }}
    >
      <PopoverTrigger asChild>
        <button
          type="button"
          role="combobox"
          aria-expanded={open}
          className={cn(
            "flex w-full cursor-pointer items-center justify-between gap-2 rounded-lg border border-border bg-card px-3 text-sm text-foreground shadow-xs outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50",
            className ?? "h-10",
          )}
        >
          <span
            className={cn("truncate", !valueLabel && "text-muted-foreground")}
          >
            {valueLabel || placeholder}
          </span>
          <Icon
            name="chevron"
            className="size-4 shrink-0 rotate-90 opacity-50"
          />
        </button>
      </PopoverTrigger>
      <PopoverContent
        align="start"
        className="w-[var(--radix-popover-trigger-width)] min-w-[220px] p-2 rounded-xl border border-border bg-card shadow-lg z-50 flex flex-col gap-2"
      >
        <SearchInput
          placeholder={t("searchLocations")}
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          autoFocus
        />
        {locations.status === "error" ? (
          <InlineLoadError
            message={t("listLoadFailed")}
            onRetry={locations.retry}
          />
        ) : (
          <div className="overflow-y-auto max-h-48 flex flex-col gap-0.5">
            {options.length === 0 ? (
              <div className="py-3 text-center text-xs text-muted-foreground">
                {t("noResults")}
              </div>
            ) : (
              options.map((location) => (
                <button
                  key={location.id}
                  type="button"
                  onClick={() => {
                    onChange(location.id);
                    setOpen(false);
                    setQuery("");
                  }}
                  className={cn(
                    "flex items-center justify-between w-full px-2.5 py-1.5 text-sm rounded-md text-start transition-colors cursor-pointer hover:bg-muted/50",
                    location.id === value &&
                      "bg-muted font-medium text-foreground",
                  )}
                >
                  <span className="truncate">
                    {localized(location, locale)}
                  </span>
                </button>
              ))
            )}
          </div>
        )}
      </PopoverContent>
    </Popover>
  );
}

export function ItemSelectCard({
  item,
  categoryName,
  selected,
  counted = false,
  showStock = false,
  onClick,
}: {
  item: Item;
  /** Localized category name, from the category list. */
  categoryName: string;
  selected: boolean;
  counted?: boolean;
  /** True when this flow shows stock; the card needs item.stock for it. */
  showStock?: boolean;
  onClick: () => void;
}) {
  const { locale, t } = useI18n();
  return (
    <Row
      selected={selected}
      className="cursor-pointer"
      onPress={onClick}
      leading={<ItemAvatar item={item} />}
      trailing={
        <div className="flex items-center gap-3">
          {showStock && item.stock !== undefined && (
            <span className="balance-value text-end">
              <strong className="block text-sm">
                {formatNumber(item.stock, locale)}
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
          {categoryName}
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
