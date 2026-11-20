"use client";

import {
  Button,
  Checkbox,
  Row,
  RowList,
  SearchInput,
  Skeleton,
} from "@manovaspace/ui";
import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useMemo, useState } from "react";
import { InlineLoadError } from "../../../../../components/InlineLoadError";
import { ItemPickerSkeleton } from "../../../../../components/loading/Skeletons";
import {
  parseActivityQuery,
  serializeActivityQuery,
} from "../../../../../lib/activity-filter-url";
import { useItemPickerPages } from "../../../../../lib/data/activity-lookups";
import { useCategories } from "../../../../../lib/data/inventory-lookups";
import { useI18n } from "../../../../../lib/i18n";
import {
  addAllMatching,
  toggleSelection,
} from "../../../../../lib/item-picker";
import { useShellTitle } from "../../../../../lib/shell-title";
import { useDebouncedValue } from "../../../../../lib/use-debounced-value";

function ItemPickerContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { locale, t, localizeDigits } = useI18n();
  useShellTitle(t("filterByItem"));
  const paramsString = searchParams.toString();
  const query = useMemo(
    () => parseActivityQuery(new URLSearchParams(paramsString)),
    [paramsString],
  );
  const [draft, setDraft] = useState<string[] | null>(null);
  const selected = draft ?? query.filter.itemIds;

  // The server searches and pages the items; only the loaded pages are held here.
  const [search, setSearch] = useState("");
  const debouncedSearch = useDebouncedValue(search, 300);
  const picker = useItemPickerPages(debouncedSearch, query.filter.categoryId);
  const categories = useCategories();
  const categoryById = useMemo(
    () => new Map((categories.data ?? []).map((entry) => [entry.id, entry])),
    [categories.data],
  );

  const commit = () => {
    const next = serializeActivityQuery({
      filter: { ...query.filter, itemIds: selected },
      dateRange: query.dateRange,
    });
    router.replace(`/inventory/history${next ? `?${next}` : ""}`);
  };

  const remaining = Math.max(0, picker.total - picker.items.length);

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
      </header>

      <SearchInput
        className="search-field"
        value={search}
        onChange={(event) => setSearch(event.target.value)}
        placeholder={t("filterByItem")}
        aria-label={t("filterByItem")}
      />

      <div className="flex gap-2">
        <Button
          type="button"
          variant="outline"
          size="sm"
          className="min-h-11"
          disabled={picker.items.length === 0}
          onClick={() =>
            setDraft(
              addAllMatching(
                selected,
                picker.items.map((item) => item.id),
              ),
            )
          }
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

      {picker.status === "error" ? (
        <InlineLoadError message={t("listLoadFailed")} onRetry={picker.retry} />
      ) : picker.status === "loading" ? (
        <RowList variant="flush" aria-hidden="true">
          {Array.from({ length: 6 }, (_, row) => (
            <Row
              key={row}
              leading={
                <Skeleton className="falak-skeleton size-10 shrink-0 rounded-lg" />
              }
            >
              <div className="flex-1 space-y-2">
                <Skeleton className="falak-skeleton h-3.5 w-3/5 rounded" />
                <Skeleton className="falak-skeleton h-3 w-2/5 rounded" />
              </div>
            </Row>
          ))}
        </RowList>
      ) : picker.items.length === 0 ? (
        <p className="text-sm text-muted-foreground">{t("noItemsFound")}</p>
      ) : (
        <fieldset
          aria-label={t("filterByItem")}
          className="m-0 border-0 p-0 pb-4"
        >
          <RowList variant="flush">
            {picker.items.map((item) => {
              const category = categoryById.get(item.categoryId);
              const checked = selected.includes(item.id);
              const checkboxId = `activity-item-${item.id}`;
              // The whole row is the label, so its hit area is 44 px tall; the
              // checkbox keeps its visual size.
              return (
                <Row key={item.id} asChild>
                  <label
                    htmlFor={checkboxId}
                    className="flex min-h-11 w-full cursor-pointer items-center gap-3 py-2"
                  >
                    <Checkbox
                      id={checkboxId}
                      aria-label={item.name[locale]}
                      checked={checked}
                      onCheckedChange={() =>
                        setDraft(toggleSelection(selected, item.id))
                      }
                    />
                    <span className="min-w-0 flex-1">
                      <span className="block text-sm text-foreground">
                        {item.name[locale]}
                      </span>
                      {category ? (
                        <span className="block text-xs text-muted-foreground">
                          {category.name[locale]}
                        </span>
                      ) : null}
                    </span>
                  </label>
                </Row>
              );
            })}
          </RowList>
        </fieldset>
      )}

      {picker.hasMore ? (
        <Button
          type="button"
          variant="outline"
          size="sm"
          className="min-h-11"
          disabled={picker.isFetchingMore}
          onClick={picker.loadMore}
        >
          {t("showMore")} (+{localizeDigits(String(remaining))})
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
