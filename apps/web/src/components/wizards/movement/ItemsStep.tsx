"use client";

import { Button } from "@manovaspace/ui";
import { useMemo } from "react";
import { countLabel } from "../../../lib/count-label";
import type { SourceBalancesStatus } from "../../../lib/data/inventory";
import { useI18n } from "../../../lib/i18n";
import type { ItemPickerState, PickerRow } from "../../../lib/item-picker";
import type { MovementKind } from "../../../lib/movements/rules";
import { type Item, itemBalance, type Store } from "../../../lib/store";
import { ClocheEmptyState } from "../../ui";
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
  balanceStatus,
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
  /** Whether the source location's balances are known yet. */
  balanceStatus: SourceBalancesStatus;
  onToggle: (itemId: string) => void;
  onClear: () => void;
  onAnotherLocation: () => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const needsSource = type !== "receive";
  const balancesReady = balanceStatus === "ready";
  // Without balances the flow must not hide items it cannot measure; the
  // server still rejects a draw larger than the stock it holds.
  const filtersByStock = needsSource && balancesReady;
  const candidateItems = useMemo(
    () =>
      store.items.filter(
        (item) =>
          item.active !== false &&
          (!filtersByStock || itemBalance(store, item.id, source) > 0),
      ),
    [store, filtersByStock, source],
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
              {localizeDigits(String(selected.length))}{" "}
              {countLabel("item", selected.length, t)}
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
        sorts={filtersByStock ? ["nameAsc", "stockHigh"] : ["nameAsc"]}
        categories={categories}
        renderItem={(row) => (
          <ItemSelectCard
            item={row.item}
            store={store}
            source={source}
            balanceVisible={balancesReady}
            selected={selected.includes(row.id)}
            onClick={() => onToggle(row.id)}
          />
        )}
        emptyState={
          picker.query ? (
            <ClocheEmptyState
              title={t("noItemsFound")}
              description={t("noItemsFoundHint")}
            />
          ) : needsSource && balanceStatus === "loading" ? (
            <ClocheEmptyState title={t("readingStock")} />
          ) : needsSource && balancesReady ? (
            <ClocheEmptyState
              title={t("noStockInLocation")}
              description={t("noStockForOperation")}
              action={
                <Button variant="outline" size="sm" onClick={onAnotherLocation}>
                  {t("chooseAnotherLocation")}
                </Button>
              }
            />
          ) : (
            <ClocheEmptyState
              title={t("noItemsYet")}
              description={t("noItemsYetHint")}
            />
          )
        }
      />
    </StepSection>
  );
}
