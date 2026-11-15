"use client";

import { Button, Checkbox, Row, RowList, SearchInput } from "@manovaspace/ui";
import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useMemo, useState } from "react";
import { ItemPickerSkeleton } from "../../../../../components/loading/Skeletons";
import {
  dropUnknownItemIds,
  parseActivityQuery,
  serializeActivityQuery,
} from "../../../../../lib/activity-filter-url";
import { useI18n } from "../../../../../lib/i18n";
import {
  addAllMatching,
  matchesItemQuery,
  toggleSelection,
} from "../../../../../lib/item-picker";
import { ALL_FILTER_VALUE, useStore } from "../../../../../lib/store";
import { useAdaptiveList } from "../../../../../lib/useAdaptiveList";

function ItemPickerContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { store } = useStore();
  const { locale, t, localizeDigits } = useI18n();
  const paramsString = searchParams.toString();
  const query = useMemo(
    () => parseActivityQuery(new URLSearchParams(paramsString)),
    [paramsString],
  );
  const initialIds = useMemo(
    () => dropUnknownItemIds(query.filter.itemIds, store.items),
    [query.filter.itemIds, store.items],
  );
  const [draft, setDraft] = useState<string[] | null>(null);
  const selected = draft ?? initialIds;

  const categoryId = query.filter.categoryId;
  const candidateItems = useMemo(
    () =>
      store.items.filter(
        (item) =>
          !categoryId ||
          categoryId === ALL_FILTER_VALUE ||
          item.categoryId === categoryId,
      ),
    [store.items, categoryId],
  );

  const {
    query: searchQuery,
    setQuery,
    visibleItems,
    hasMore,
    loadMore,
    remainingCount,
    totalMatching,
  } = useAdaptiveList(candidateItems, {
    chunkSize: 12,
    filter: (item, value) => matchesItemQuery(item, value, locale),
  });

  const matchingIds = useMemo(
    () =>
      candidateItems
        .filter((item) => matchesItemQuery(item, searchQuery, locale))
        .map((item) => item.id),
    [candidateItems, searchQuery, locale],
  );

  const commit = () => {
    const next = serializeActivityQuery({
      filter: { ...query.filter, itemIds: selected },
      dateRange: query.dateRange,
    });
    router.replace(`/inventory/history${next ? `?${next}` : ""}`);
  };

  return (
    <div className="page flex min-h-dvh flex-col gap-4 px-4 py-4">
      <header className="flex items-center gap-2 border-b border-border pb-3">
        <Button
          type="button"
          variant="ghost"
          size="sm"
          className="min-h-11"
          onClick={() => router.back()}
        >
          {t("back")}
        </Button>
        <h1
          id="item-picker-title"
          className="text-base font-semibold text-foreground"
        >
          {t("filterByItem")}
        </h1>
      </header>

      <SearchInput
        className="search-field"
        value={searchQuery}
        onChange={(event) => setQuery(event.target.value)}
        placeholder={t("filterByItem")}
        aria-label={t("filterByItem")}
      />

      <div className="flex gap-2">
        <Button
          type="button"
          variant="outline"
          size="sm"
          className="min-h-11"
          onClick={() => setDraft(addAllMatching(selected, matchingIds))}
        >
          {t("selectAll")}
        </Button>
        <Button
          type="button"
          variant="ghost"
          size="sm"
          className="min-h-11"
          onClick={() => setDraft([])}
        >
          {t("clearSelection")}
        </Button>
      </div>

      <p className="sr-only" aria-live="polite">
        {localizeDigits(String(selected.length))} {t("itemsSelected")}
      </p>

      {totalMatching === 0 ? (
        <p className="text-sm text-muted-foreground">{t("noItemsFound")}</p>
      ) : (
        <fieldset
          aria-labelledby="item-picker-title"
          className="m-0 border-0 p-0 pb-4"
        >
          <RowList variant="flush">
            {visibleItems.map((item) => {
              const category = store.categories.find(
                (entry) => entry.id === item.categoryId,
              );
              const checked = selected.includes(item.id);
              const checkboxId = `activity-item-${item.id}`;
              return (
                <Row
                  key={item.id}
                  selected={checked}
                  className="cursor-pointer"
                  onClick={() => setDraft(toggleSelection(selected, item.id))}
                  leading={
                    <Checkbox
                      id={checkboxId}
                      aria-label={item.name[locale]}
                      checked={checked}
                      onCheckedChange={() =>
                        setDraft(toggleSelection(selected, item.id))
                      }
                    />
                  }
                >
                  <label
                    htmlFor={checkboxId}
                    className="min-w-0 flex-1 cursor-pointer"
                  >
                    <span className="block text-sm text-foreground">
                      {item.name[locale]}
                    </span>
                    {category ? (
                      <span className="block text-xs text-muted-foreground">
                        {category.name[locale]}
                      </span>
                    ) : null}
                  </label>
                </Row>
              );
            })}
          </RowList>
        </fieldset>
      )}

      {hasMore ? (
        <Button
          type="button"
          variant="outline"
          size="sm"
          className="min-h-11"
          onClick={loadMore}
        >
          {t("showMore")} (+{localizeDigits(String(remainingCount))})
        </Button>
      ) : null}

      {/* Pinned above the phone bottom dock (56px + safe area); from lg there is no dock. */}
      <div className="sticky bottom-[calc(3.5rem+env(safe-area-inset-bottom,0px))] z-10 -mx-4 mt-auto border-t border-border bg-card px-4 py-3 lg:bottom-0">
        <Button type="button" className="min-h-11 w-full" onClick={commit}>
          {t("done")} ({localizeDigits(String(selected.length))})
        </Button>
      </div>
    </div>
  );
}

export default function ActivityItemsPage() {
  return (
    <Suspense fallback={<ItemPickerSkeleton />}>
      <ItemPickerContent />
    </Suspense>
  );
}
