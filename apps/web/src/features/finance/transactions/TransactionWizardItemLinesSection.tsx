"use client";

import {
  Button,
  FieldMessage,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useId, useState } from "react";
import Icon from "../../../components/Icon";
import { PriceValue } from "../../../components/PriceValue";
import { EntityPickerSheet } from "../../../components/wizards/EntityPicker";
import { useI18n } from "../../../lib/i18n";
import { defaultInventoryListState } from "../../../lib/inventory-list";
import type { Item } from "../../../lib/store";
import {
  useCategories,
  useInventoryItemsPage,
  useInventoryLocationsPage,
} from "../../inventory";
import {
  createEmptyReceiveAllocation,
  createEmptyWizardItemLine,
  type WizardItemLineDraft,
  type WizardItemLinesValidation,
  wizardLinesTotal,
} from "../model/purchase-linking";
import { TransactionWizardItemLineRow } from "./TransactionWizardItemLineRow";

export type TransactionWizardItemLinesSectionProps = {
  lines: readonly WizardItemLineDraft[];
  onChange: (next: WizardItemLineDraft[]) => void;
  validation: WizardItemLinesValidation;
  inventoryEnabled: boolean;
  canReadCatalog: boolean;
  itemLinesRequired: boolean;
  onApplyLinesTotal: (total: number) => void;
};

/**
 * Optional (or category-required) bill lines for `out` entries in TransactionWizard.
 * When the `inventory` module is enabled and an item is chosen, callers may
 * attach bill-first `receive_allocations` (location + quantity > 0).
 */
export function TransactionWizardItemLinesSection({
  lines,
  onChange,
  validation,
  inventoryEnabled,
  canReadCatalog,
  itemLinesRequired,
  onApplyLinesTotal,
}: TransactionWizardItemLinesSectionProps) {
  const { locale, t } = useI18n();
  const baseId = useId();
  const [seq, setSeq] = useState(1);
  const [itemNames, setItemNames] = useState<Record<string, string>>({});
  const [itemUnits, setItemUnits] = useState<Record<string, Item["unit"]>>({});
  const [locationNames, setLocationNames] = useState<Record<string, string>>(
    {},
  );
  const [itemPickerLineId, setItemPickerLineId] = useState<string | null>(null);
  const [itemQuery, setItemQuery] = useState("");
  const [itemCategoryId, setItemCategoryId] = useState("");
  const [locationPickerTarget, setLocationPickerTarget] = useState<{
    lineId: string;
    allocId: string;
  } | null>(null);
  const [locationQuery, setLocationQuery] = useState("");

  const canQueryCatalog = inventoryEnabled && canReadCatalog;
  const inventoryCategories = useCategories(
    itemPickerLineId !== null && canQueryCatalog,
  );
  const activeItemCategories = (inventoryCategories.data ?? []).filter(
    (category) => category.active !== false,
  );
  const itemsPage = useInventoryItemsPage(
    { ...defaultInventoryListState, q: itemQuery },
    itemPickerLineId !== null && canQueryCatalog,
    false,
    true,
    itemCategoryId || undefined,
  );
  const locationsPage = useInventoryLocationsPage(
    { ...defaultInventoryListState, q: locationQuery },
    locationPickerTarget !== null && canQueryCatalog,
    true,
  );

  function nextUid(prefix: string) {
    const id = `${baseId}-${prefix}-${seq}`;
    setSeq((n) => n + 1);
    return id;
  }

  function updateLine(
    lineId: string,
    updater: (line: WizardItemLineDraft) => WizardItemLineDraft,
  ) {
    onChange(lines.map((line) => (line.id === lineId ? updater(line) : line)));
  }

  const linesTotal = wizardLinesTotal(lines);
  const activeItemLine = lines.find((l) => l.id === itemPickerLineId);
  const activeAlloc = locationPickerTarget
    ? lines
        .find((l) => l.id === locationPickerTarget.lineId)
        ?.receiveAllocations.find((a) => a.id === locationPickerTarget.allocId)
    : undefined;

  return (
    <div className="space-y-3 rounded-xl border border-border bg-muted/20 p-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="text-xs font-semibold text-foreground">
          {t("purchaseLinesTitle")}
          {itemLinesRequired ? " *" : ""}
        </span>
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={() =>
            onChange([...lines, createEmptyWizardItemLine(nextUid("line"))])
          }
          className="gap-1.5"
        >
          <Icon name="plus" className="size-3.5" />
          <span>{t("purchaseLinesAdd")}</span>
        </Button>
      </div>

      {validation.requiredError && (
        <FieldMessage variant="error">
          {t(validation.requiredError)}
        </FieldMessage>
      )}

      {lines.length > 0 && linesTotal > 0 && (
        <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-card px-3 py-2 text-xs border border-border">
          <span className="text-muted-foreground tabular-nums">
            {t("purchaseLineTotalLabel")}:{" "}
            <strong className="text-foreground">
              <PriceValue amount={linesTotal} locale={locale} /> {t("toman")}
            </strong>
          </span>
          <Button
            type="button"
            variant="link"
            size="sm"
            onClick={() => onApplyLinesTotal(linesTotal)}
          >
            {t("purchaseLinesUseTotal")}
          </Button>
        </div>
      )}

      {lines.map((line, index) => (
        <TransactionWizardItemLineRow
          key={line.id}
          line={line}
          index={index}
          error={validation.byLineId[line.id]}
          canQueryCatalog={canQueryCatalog}
          inventoryEnabled={inventoryEnabled}
          itemNames={itemNames}
          itemUnits={itemUnits}
          locationNames={locationNames}
          onRemoveLine={() =>
            onChange(lines.filter((candidate) => candidate.id !== line.id))
          }
          onOpenItemPicker={() => {
            setItemQuery("");
            setItemPickerLineId(line.id);
          }}
          onUpdateDescription={(description) =>
            updateLine(line.id, (prev) => ({ ...prev, description }))
          }
          onUpdateQuantity={(quantity) =>
            updateLine(line.id, (prev) => ({ ...prev, quantity }))
          }
          onUpdateSupplierUnit={(supplierUnit) =>
            updateLine(line.id, (prev) => ({ ...prev, supplierUnit }))
          }
          onUpdateUnitPrice={(unitPrice) =>
            updateLine(line.id, (prev) => ({ ...prev, unitPrice }))
          }
          onAddAllocation={() =>
            updateLine(line.id, (prev) => ({
              ...prev,
              receiveAllocations: [
                ...prev.receiveAllocations,
                createEmptyReceiveAllocation(nextUid("alloc")),
              ],
            }))
          }
          onOpenLocationPicker={(allocId) => {
            setLocationQuery("");
            setLocationPickerTarget({ lineId: line.id, allocId });
          }}
          onUpdateAllocationQty={(allocId, quantity) =>
            updateLine(line.id, (prev) => ({
              ...prev,
              receiveAllocations: prev.receiveAllocations.map((item) =>
                item.id === allocId ? { ...item, quantity } : item,
              ),
            }))
          }
          onRemoveAllocation={(allocId) =>
            updateLine(line.id, (prev) => ({
              ...prev,
              receiveAllocations: prev.receiveAllocations.filter(
                (item) => item.id !== allocId,
              ),
            }))
          }
        />
      ))}

      <EntityPickerSheet
        open={itemPickerLineId !== null}
        onClose={() => setItemPickerLineId(null)}
        title={t("purchaseLineItemLabel")}
        searchPlaceholder={t("purchaseLineSearchItems")}
        query={itemQuery}
        onQueryChange={setItemQuery}
        subheaderExtra={
          activeItemCategories.length > 0 ? (
            <Select
              value={itemCategoryId || "__all__"}
              onValueChange={(value) =>
                setItemCategoryId(value === "__all__" ? "" : value)
              }
            >
              <SelectTrigger
                aria-label={t("category")}
                size="touch"
                className="w-full"
              >
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="__all__">{t("allCategories")}</SelectItem>
                {activeItemCategories.map((category) => (
                  <SelectItem key={category.id} value={category.id}>
                    {locale === "fa" ? category.name.fa : category.name.en}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          ) : undefined
        }
        options={itemsPage.items.map((item) => ({
          id: item.id,
          label: locale === "fa" ? item.name.fa : item.name.en,
          description: locale === "fa" ? item.name.en : item.name.fa,
          icon: "box",
        }))}
        selectedId={activeItemLine?.itemId || null}
        noneOption={{ label: t("purchaseLineNoItem") }}
        isLoading={itemsPage.status === "loading"}
        isError={itemsPage.status === "error"}
        onRetry={itemsPage.retry}
        onSelect={(pickedId) => {
          if (!itemPickerLineId) return;
          if (!pickedId) {
            updateLine(itemPickerLineId, (prev) => ({
              ...prev,
              itemId: "",
              supplierUnit: "",
              receiveAllocations: [],
            }));
            setItemPickerLineId(null);
            return;
          }
          const picked = itemsPage.items.find((it) => it.id === pickedId);
          const pickedName = picked
            ? locale === "fa"
              ? picked.name.fa
              : picked.name.en
            : "";
          if (pickedName) {
            setItemNames((prev) => ({ ...prev, [pickedId]: pickedName }));
          }
          if (picked?.unit) {
            setItemUnits((prev) => ({ ...prev, [pickedId]: picked.unit }));
          }
          updateLine(itemPickerLineId, (prev) => {
            const prevAutoName = prev.itemId
              ? itemNames[prev.itemId]
              : undefined;
            const shouldAutoFill =
              !prev.description.trim() ||
              (Boolean(prevAutoName) && prev.description === prevAutoName);
            return {
              ...prev,
              itemId: pickedId,
              supplierUnit: prev.itemId === pickedId ? prev.supplierUnit : "",
              description: shouldAutoFill ? pickedName : prev.description,
            };
          });
          setItemPickerLineId(null);
        }}
      />

      <EntityPickerSheet
        open={locationPickerTarget !== null}
        onClose={() => setLocationPickerTarget(null)}
        title={t("purchaseAllocationLocationLabel")}
        searchPlaceholder={t("purchaseAllocationSearchLocations")}
        query={locationQuery}
        onQueryChange={setLocationQuery}
        options={locationsPage.items.map((loc) => ({
          id: loc.id,
          label: locale === "fa" ? loc.name.fa : loc.name.en,
          description: locale === "fa" ? loc.name.en : loc.name.fa,
          icon: "location",
        }))}
        selectedId={activeAlloc?.locationId || null}
        isLoading={locationsPage.status === "loading"}
        isError={locationsPage.status === "error"}
        onRetry={locationsPage.retry}
        onSelect={(pickedId) => {
          if (!locationPickerTarget || !pickedId) {
            setLocationPickerTarget(null);
            return;
          }
          const picked = locationsPage.items.find((l) => l.id === pickedId);
          const pickedName = picked
            ? locale === "fa"
              ? picked.name.fa
              : picked.name.en
            : "";
          if (pickedName) {
            setLocationNames((prev) => ({ ...prev, [pickedId]: pickedName }));
          }
          updateLine(locationPickerTarget.lineId, (prev) => ({
            ...prev,
            receiveAllocations: prev.receiveAllocations.map((item) =>
              item.id === locationPickerTarget.allocId
                ? { ...item, locationId: pickedId }
                : item,
            ),
          }));
          setLocationPickerTarget(null);
        }}
      />
    </div>
  );
}
