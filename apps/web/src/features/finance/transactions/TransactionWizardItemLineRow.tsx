"use client";

import {
  AmountInput,
  Button,
  DecimalInput,
  Field,
  Input,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { PickerTrigger } from "@manovaspace/ui/experimental";
import Icon from "../../../components/Icon";
import { useI18n } from "../../../lib/i18n";
import type { Item } from "../../../lib/store";
import { units, useItemUnitConversions } from "../../inventory";
import type {
  WizardItemLineDraft,
  WizardItemLineError,
} from "../model/purchase-linking";

export type TransactionWizardItemLineRowProps = {
  line: WizardItemLineDraft;
  index: number;
  error: WizardItemLineError | undefined;
  canQueryCatalog: boolean;
  inventoryEnabled: boolean;
  itemNames: Readonly<Record<string, string>>;
  itemUnits: Readonly<Record<string, Item["unit"]>>;
  locationNames: Readonly<Record<string, string>>;
  onRemoveLine: () => void;
  onOpenItemPicker: () => void;
  onUpdateDescription: (description: string) => void;
  onUpdateQuantity: (quantity: string) => void;
  onUpdateSupplierUnit: (supplierUnit: string) => void;
  onUpdateUnitPrice: (unitPrice: string) => void;
  onAddAllocation: () => void;
  onOpenLocationPicker: (allocId: string) => void;
  onUpdateAllocationQty: (allocId: string, quantity: string) => void;
  onRemoveAllocation: (allocId: string) => void;
};

/** One bill item line card inside TransactionWizard with optional receive allocations. */
export function TransactionWizardItemLineRow({
  line,
  index,
  error,
  canQueryCatalog,
  inventoryEnabled,
  itemNames,
  itemUnits,
  locationNames,
  onRemoveLine,
  onOpenItemPicker,
  onUpdateDescription,
  onUpdateQuantity,
  onUpdateSupplierUnit,
  onUpdateUnitPrice,
  onAddAllocation,
  onOpenLocationPicker,
  onUpdateAllocationQty,
  onRemoveAllocation,
}: TransactionWizardItemLineRowProps) {
  const { locale, t, localizeDigits } = useI18n();
  const conversionsQuery = useItemUnitConversions(
    canQueryCatalog ? line.itemId : "",
  );
  const stockUnit = line.itemId ? itemUnits[line.itemId] : undefined;
  const stockUnitLabel = stockUnit ? t(stockUnit) : undefined;
  const unitOptions = stockUnit
    ? Array.from(
        new Set<string>([
          stockUnit,
          ...(conversionsQuery.data?.items
            .map((conv) => conv.supplier_unit.trim())
            .filter(Boolean) ?? []),
          ...units,
        ]),
      )
    : [];

  return (
    <div className="space-y-3 rounded-xl border border-border bg-card p-3">
      <div className="flex items-center justify-between gap-2">
        <span className="text-xs font-semibold text-muted-foreground tabular-nums">
          {t("purchaseLineHeading").replace(
            "{n}",
            localizeDigits(String(index + 1)),
          )}
        </span>
        <Button
          type="button"
          variant="ghost"
          size="icon-touch"
          aria-label={t("purchaseLineRemove")}
          onClick={onRemoveLine}
        >
          <Icon name="waste" className="size-4 text-muted-foreground" />
        </Button>
      </div>

      {canQueryCatalog && (
        <Field label={t("purchaseLineItemLabel")} htmlFor={`${line.id}-item`}>
          <PickerTrigger
            id={`${line.id}-item`}
            size="touch"
            icon={<Icon name="box" className="size-3" />}
            label={
              line.itemId ? itemNames[line.itemId] : t("purchaseLineNoItem")
            }
            placeholder={t("purchaseLineItemPlaceholder")}
            changeLabel={t("change")}
            onClick={onOpenItemPicker}
          />
          {!line.itemId && (
            <p className="mt-1 text-xs text-muted-foreground">
              {t("purchaseLineNoItemHint")}
            </p>
          )}
        </Field>
      )}

      <Field
        label={t("purchaseLineDescLabel")}
        htmlFor={`${line.id}-desc`}
        required
        error={error?.description ? t(error.description) : undefined}
      >
        <Input
          id={`${line.id}-desc`}
          size="touch"
          value={line.description}
          onChange={(event) => onUpdateDescription(event.target.value)}
          placeholder={t("purchaseLineDescPlaceholder")}
        />
      </Field>

      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <Field
          label={t("purchaseLineQtyLabel")}
          htmlFor={`${line.id}-qty`}
          required
          error={error?.quantity ? t(error.quantity) : undefined}
        >
          <div className="flex items-center gap-2">
            <div className="min-w-0 flex-1">
              <DecimalInput
                id={`${line.id}-qty`}
                value={line.quantity}
                onValueChange={onUpdateQuantity}
                locale={locale === "fa" ? "fa-IR" : "en-US"}
                placeholder={localizeDigits("1")}
              />
            </div>
            {(line.supplierUnit?.trim() || stockUnitLabel) && (
              <span className="shrink-0 text-xs text-muted-foreground">
                {line.supplierUnit?.trim() || stockUnitLabel}
              </span>
            )}
          </div>
        </Field>

        <Field
          label={t("purchaseLineUnitPriceLabel")}
          htmlFor={`${line.id}-price`}
          error={error?.unitPrice ? t(error.unitPrice) : undefined}
        >
          <AmountInput
            id={`${line.id}-price`}
            mode="digits"
            value={line.unitPrice}
            onValueChange={onUpdateUnitPrice}
            unit={t("toman")}
            locale={locale === "fa" ? "fa-IR" : "en-US"}
            words={false}
            size="touch"
            placeholder={localizeDigits("0")}
          />
        </Field>
      </div>

      {inventoryEnabled && line.itemId && stockUnit && (
        <Field
          label={t("purchaseLineSupplierUnitLabel")}
          htmlFor={`${line.id}-supplier-unit`}
        >
          <Select
            value={line.supplierUnit?.trim() || stockUnit}
            onValueChange={(next) =>
              onUpdateSupplierUnit(next === stockUnit ? "" : next)
            }
          >
            <SelectTrigger
              id={`${line.id}-supplier-unit`}
              size="touch"
              className="w-full"
            >
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {unitOptions.map((unitOpt) => (
                <SelectItem key={unitOpt} value={unitOpt}>
                  {unitOpt === stockUnit
                    ? `${t(unitOpt as never) || unitOpt} ${t("purchaseLineStockUnitSuffix")}`
                    : t(unitOpt as never) || unitOpt}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </Field>
      )}

      {inventoryEnabled && line.itemId && (
        <div className="space-y-2 border-t border-border pt-2.5">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span className="text-xs font-medium text-muted-foreground">
              {t("purchaseAllocationsTitle")}
            </span>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={onAddAllocation}
              className="gap-1"
            >
              <Icon name="plus" className="size-3.5" />
              <span>{t("purchaseAllocationAdd")}</span>
            </Button>
          </div>

          {line.receiveAllocations.map((alloc) => {
            const allocErr = error?.allocations[alloc.id];
            return (
              <div
                key={alloc.id}
                className="flex flex-col gap-2 rounded-lg bg-muted/30 p-2.5 sm:flex-row sm:items-end"
              >
                <div className="min-w-0 flex-1">
                  <Field
                    label={t("purchaseAllocationLocationLabel")}
                    htmlFor={`${alloc.id}-loc`}
                    required
                    error={
                      allocErr?.locationId ? t(allocErr.locationId) : undefined
                    }
                  >
                    <PickerTrigger
                      id={`${alloc.id}-loc`}
                      size="touch"
                      icon={<Icon name="location" className="size-3" />}
                      label={
                        alloc.locationId
                          ? locationNames[alloc.locationId]
                          : undefined
                      }
                      placeholder={t("purchaseAllocationLocationPlaceholder")}
                      changeLabel={t("change")}
                      onClick={() => onOpenLocationPicker(alloc.id)}
                    />
                  </Field>
                </div>

                <div className="sm:w-36">
                  <Field
                    label={t("purchaseAllocationQtyLabel")}
                    htmlFor={`${alloc.id}-qty`}
                    required
                    error={
                      allocErr?.quantity ? t(allocErr.quantity) : undefined
                    }
                  >
                    <DecimalInput
                      id={`${alloc.id}-qty`}
                      value={alloc.quantity}
                      onValueChange={(nextQty) =>
                        onUpdateAllocationQty(alloc.id, nextQty)
                      }
                      locale={locale === "fa" ? "fa-IR" : "en-US"}
                      placeholder={localizeDigits("1")}
                    />
                  </Field>
                </div>

                <Button
                  type="button"
                  variant="ghost"
                  size="icon-touch"
                  aria-label={t("purchaseAllocationRemove")}
                  onClick={() => onRemoveAllocation(alloc.id)}
                >
                  <Icon name="close" className="size-4 text-muted-foreground" />
                </Button>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
