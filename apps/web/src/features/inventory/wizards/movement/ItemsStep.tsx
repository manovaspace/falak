"use client";

import { Button, EmptyState } from "@manovaspace/ui";
import { useMemo } from "react";
import { StepSection } from "../../../../components/wizards/StepContent";
import {
  ItemSelectCard,
  localized,
} from "../../../../components/wizards/WizardComponents";
import { countLabel } from "../../../../lib/count-label";
import { useI18n } from "../../../../lib/i18n";
import {
  categoryFilterOptions,
  type ItemPickerState,
  itemPickerRequest,
} from "../../../../lib/item-picker";
import type { MovementKind } from "../../../../lib/movements/rules";
import { useCategories, useLocation } from "../../api/lookups";
import { useWizardItemsPage } from "../../api/wizard-queries";
import { ItemPicker } from "../ItemPicker";

export function ItemsStep({
  balancesVisible,
  canManageCatalog = true,
  type,
  source,
  picker,
  onPickerChange,
  selected,
  onToggle,
  onClear,
  onAnotherLocation,
}: {
  /** False when this role cannot read stock; the server then sends no stock. */
  balancesVisible: boolean;
  canManageCatalog?: boolean;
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
  // A movement that leaves a location offers only items with stock there,
  // which the server applies; without stock reads the flow lists every item
  // and the server enforces the limit.
  const filtersByStock = needsSource && balancesVisible;
  const page = useWizardItemsPage(
    itemPickerRequest(picker, {
      locationId: needsSource ? source : undefined,
      canReadStock: balancesVisible,
      inStockOnly: filtersByStock,
      activeOnly: true,
    }),
  );
  const categories = useCategories();
  const categoryOptions = categoryFilterOptions(
    categories.data ?? [],
    locale,
    t("allItems"),
  );
  const categoryNames = useMemo(
    () =>
      new Map(
        (categories.data ?? []).map((category) => [
          category.id,
          localized(category, locale),
        ]),
      ),
    [categories.data, locale],
  );
  const sourceLocation = useLocation(source);

  return (
    <StepSection
      title={t("chooseItems")}
      subtitle={
        needsSource && sourceLocation.data
          ? localized(sourceLocation.data, locale)
          : undefined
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
        page={page}
        state={picker}
        onChange={onPickerChange}
        sorts={filtersByStock ? ["nameAsc", "stockHigh"] : ["nameAsc"]}
        categories={categoryOptions}
        renderItem={(item) => (
          <ItemSelectCard
            item={item}
            categoryName={categoryNames.get(item.categoryId) ?? ""}
            showStock={filtersByStock}
            selected={selected.includes(item.id)}
            onClick={() => onToggle(item.id)}
          />
        )}
        emptyState={
          picker.query || picker.categoryId ? (
            <EmptyState
              title={t("noItemsFound")}
              description={t("noItemsFoundHint")}
            />
          ) : filtersByStock ? (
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
              description={
                canManageCatalog
                  ? t("noItemsYetHint")
                  : t("noItemsYetHintReadOnly")
              }
            />
          )
        }
      />
    </StepSection>
  );
}
