"use client";

import { useMemo, useState } from "react";
import {
  type EntityPickerOption,
  EntityPickerSheet,
} from "../../components/wizards/EntityPicker";
import { useItemPickerPages } from "../../lib/data/activity-lookups";
import { useCategories } from "../../lib/data/inventory-lookups";
import { useI18n } from "../../lib/i18n";
import { addAllMatching, toggleSelection } from "../../lib/item-picker";
import { useDebouncedValue } from "../../lib/use-debounced-value";

/**
 * Item filter of the history: a bottom sheet over the filter sheet. The
 * server searches and pages the items, and the choice is committed with the
 * sticky confirm button. Mounted only while open, so the draft starts from
 * the filter's current items.
 */
export function ActivityItemPicker({
  selectedIds,
  categoryId,
  onConfirm,
  onClose,
}: {
  selectedIds: string[];
  /** The history's category filter; "all" or empty for every category. */
  categoryId: string | undefined;
  onConfirm: (ids: string[]) => void;
  onClose: () => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const [draft, setDraft] = useState<string[]>(selectedIds);
  const [search, setSearch] = useState("");
  const debouncedSearch = useDebouncedValue(search, 300);
  const picker = useItemPickerPages(debouncedSearch, categoryId);
  const categories = useCategories();
  const categoryById = useMemo(
    () => new Map((categories.data ?? []).map((entry) => [entry.id, entry])),
    [categories.data],
  );

  const options: EntityPickerOption[] = picker.items.map((item) => ({
    id: item.id,
    label: item.name[locale],
    description: categoryById.get(item.categoryId)?.name[locale],
  }));
  const remaining = Math.max(0, picker.total - picker.items.length);

  return (
    <EntityPickerSheet
      open
      onClose={onClose}
      title={t("filterByItem")}
      searchPlaceholder={t("filterByItem")}
      query={search}
      onQueryChange={setSearch}
      options={options}
      isLoading={picker.status === "loading"}
      isError={picker.status === "error"}
      errorMessage={t("listLoadFailed")}
      onRetry={picker.retry}
      multi={{
        selectedIds: draft,
        onToggle: (id) => setDraft(toggleSelection(draft, id)),
        onSelectAll: () =>
          setDraft(
            addAllMatching(
              draft,
              picker.items.map((item) => item.id),
            ),
          ),
        onClear: () => setDraft([]),
        selectAllLabel: t("selectAll"),
        clearLabel: t("clearSelection"),
        confirmLabel: `${t("done")} (${localizeDigits(String(draft.length))})`,
        onConfirm: () => onConfirm(draft),
        hasMore: picker.hasMore,
        isFetchingMore: picker.isFetchingMore,
        onLoadMore: picker.loadMore,
        loadMoreLabel: `${t("showMore")} (+${localizeDigits(String(remaining))})`,
      }}
    />
  );
}

export default ActivityItemPicker;
