"use client";

import { Button } from "@manovaspace/ui";
import { useMemo } from "react";
import { useI18n } from "../../../lib/i18n";
import type { ItemPickerState, PickerRow } from "../../../lib/item-picker";
import type { MovementKind } from "../../../lib/movements/rules";
import { type Item, itemBalance, type Store } from "../../../lib/store";
import { EmptyState } from "../../ui";
import { ItemPicker } from "../ItemPicker";
import { StepSection } from "../StepContent";
import {
  categoryOptions,
  ItemSelectCard,
  localized,
} from "../WizardComponents";

type MovementRow = PickerRow & { item: Item };

export function ItemsStep({
  store,
  type,
  source,
  picker,
  onPickerChange,
  selected,
  onToggle,
  onClear,
  onAnotherLocation,
}: {
  store: Store;
  type: MovementKind;
  source: string;
  picker: ItemPickerState;
  onPickerChange: (next: ItemPickerState) => void;
  selected: string[];
  onToggle: (itemId: string) => void;
  onClear: () => void;
  onAnotherLocation: () => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const needsSource = type !== "receive";
  const candidateItems = useMemo(
    () =>
      store.items.filter(
        (item) =>
          item.active !== false &&
          (!needsSource || itemBalance(store, item.id, source) > 0),
      ),
    [store, needsSource, source],
  );
  const rows = useMemo<MovementRow[]>(
    () =>
      candidateItems.map((item) => ({
        id: item.id,
        name: item.name,
        categoryId: item.categoryId,
        balance: itemBalance(store, item.id, source),
        counted: false,
        item,
      })),
    [candidateItems, store, source],
  );
  const categories = categoryOptions(store, locale);
  const sourceLocation = store.locations.find((entry) => entry.id === source);

  return (
    <StepSection
      title={t("chooseItems")}
      subtitle={
        sourceLocation
          ? localized(sourceLocation, locale)
          : t(`${type}Hint` as "receiveHint")
      }
    >
      {/* One stable row: the count and clear action never push the list down. */}
      <div className="flex min-h-9 items-center justify-between gap-2 text-sm">
        <span className="min-w-0 truncate">
          {selected.length > 0 ? (
            <span className="font-semibold text-foreground">
              {localizeDigits(String(selected.length))} {t("selected")}
            </span>
          ) : (
            <span className="text-muted-foreground">
              {t("noItemsSelected")}
            </span>
          )}
        </span>
        {selected.length > 0 && (
          <Button variant="outline" size="sm" onClick={onClear}>
            {t("clearSelection")}
          </Button>
        )}
      </div>
      <ItemPicker
        id="movement-items"
        rows={rows}
        state={picker}
        onChange={onPickerChange}
        sorts={needsSource ? ["nameAsc", "stockHigh"] : ["nameAsc"]}
        categories={categories}
        renderItem={(row) => (
          <ItemSelectCard
            item={row.item}
            store={store}
            source={source}
            selected={selected.includes(row.id)}
            onClick={() => onToggle(row.id)}
          />
        )}
        emptyState={
          picker.query ? (
            <EmptyState
              title={t("noItemsFound")}
              description={t("noItemsFoundHint")}
            />
          ) : needsSource ? (
            <EmptyState
              title={t("noStockInLocation")}
              description={t("noStockForOperation")}
              action={
                <Button variant="outline" size="sm" onClick={onAnotherLocation}>
                  {t("chooseAnotherLocation")}
                </Button>
              }
            />
          ) : (
            <EmptyState
              title={t("noItemsYet")}
              description={t("noItemsYetHint")}
            />
          )
        }
      />
    </StepSection>
  );
}
