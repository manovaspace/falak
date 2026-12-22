"use client";

import {
  Alert,
  AlertDescription,
  Button,
  DecimalInput,
  Field,
} from "@manovaspace/ui";
import { PickerTrigger } from "@manovaspace/ui/experimental";
import { useEffect, useState } from "react";
import Icon from "../../../components/Icon";
import ResponsiveSheet from "../../../components/Sheet";
import { EntityPickerSheet } from "../../../components/wizards/EntityPicker";
import type { TransactionLine } from "../../../lib/api-types";
import { useI18n } from "../../../lib/i18n";
import { defaultInventoryListState } from "../../../lib/inventory-list";
import { apiErrorMessageKey } from "../../../shared/errors";
import { useInventoryLocationsPage } from "../../inventory";
import { useCorrectReceiveAllocations } from "../api/entries";
import {
  parsePositiveDecimal,
  shortUuidLabel,
  validateAllocationCorrection,
} from "../model/purchase-linking";

export type CorrectReceiveAllocationsSheetProps = {
  open: boolean;
  onClose: () => void;
  entryId: string;
  line: TransactionLine | null;
  canReadCatalog: boolean;
  resolveLocationName: (locationId: string) => string | undefined;
};

type EditableAllocation = {
  locationId: string;
  quantity: string;
};

/**
 * Bottom sheet for correcting failed bill-first receive allocations on a line.
 * Preserves the exact allocation count required by PUT .../receive-allocations.
 */
export function CorrectReceiveAllocationsSheet({
  open,
  onClose,
  entryId,
  line,
  canReadCatalog,
  resolveLocationName,
}: CorrectReceiveAllocationsSheetProps) {
  const { locale, t, localizeDigits } = useI18n();
  const correctMutation = useCorrectReceiveAllocations();
  const [rows, setRows] = useState<EditableAllocation[]>([]);
  const [pickedNames, setPickedNames] = useState<Record<string, string>>({});
  const [pickerIndex, setPickerIndex] = useState<number | null>(null);
  const [locationQuery, setLocationQuery] = useState("");
  const [submitError, setSubmitError] = useState<string | null>(null);
  const [showErrors, setShowErrors] = useState(false);

  const initialAllocs = line?.receive_allocations ?? [];
  const expectedCount = initialAllocs.length;

  useEffect(() => {
    if (!open || !line) return;
    setRows(
      (line.receive_allocations ?? []).map((alloc) => ({
        locationId: alloc.location_id,
        quantity: String(alloc.quantity),
      })),
    );
    setSubmitError(null);
    setShowErrors(false);
    setPickerIndex(null);
  }, [open, line]);

  const locationsPage = useInventoryLocationsPage(
    { ...defaultInventoryListState, q: locationQuery },
    open && pickerIndex !== null && canReadCatalog,
    true,
  );

  const validation = validateAllocationCorrection(rows, expectedCount);

  async function handleSave() {
    if (!line) return;
    setShowErrors(true);
    setSubmitError(null);
    if (!validation.valid) {
      if (validation.formError) {
        setSubmitError(t(validation.formError));
      }
      return;
    }
    try {
      await correctMutation.mutateAsync({
        entryId,
        lineId: line.id,
        allocations: rows.map((row) => ({
          location_id: row.locationId.trim(),
          quantity: parsePositiveDecimal(row.quantity) ?? 0,
        })),
      });
      onClose();
    } catch (failure) {
      setSubmitError(t(apiErrorMessageKey(failure)));
    }
  }

  return (
    <>
      <ResponsiveSheet
        variant="bottom"
        pinned
        open={open}
        onClose={onClose}
        title={t("purchaseAllocCorrectTitle")}
        footer={
          <>
            <Button
              type="button"
              variant="secondary"
              size="touch"
              onClick={onClose}
              disabled={correctMutation.isPending}
            >
              {t("cancel")}
            </Button>
            <Button
              type="button"
              size="touch"
              onClick={() => void handleSave()}
              disabled={correctMutation.isPending}
            >
              {t("purchaseAllocCorrectSave")}
            </Button>
          </>
        }
      >
        <div className="space-y-3">
          <p className="m-0 text-xs text-muted-foreground">
            {t("purchaseAllocCorrectHint").replace(
              "{n}",
              localizeDigits(String(expectedCount)),
            )}
          </p>

          {submitError && (
            <Alert variant="destructive" role="alert">
              <AlertDescription>{submitError}</AlertDescription>
            </Alert>
          )}

          {rows.map((row, index) => {
            const rowErr = showErrors ? validation.rowErrors[index] : undefined;
            const locLabel =
              pickedNames[row.locationId] ??
              resolveLocationName(row.locationId) ??
              (row.locationId ? shortUuidLabel(row.locationId) : undefined);
            return (
              <div
                key={`${line?.id ?? "line"}-${index}`}
                className="flex flex-col gap-2 rounded-xl border border-border bg-muted/20 p-3 sm:flex-row sm:items-end"
              >
                <div className="min-w-0 flex-1">
                  <Field
                    label={t("purchaseAllocationLocationLabel")}
                    htmlFor={`correct-alloc-loc-${index}`}
                    required
                    error={
                      rowErr?.locationId ? t(rowErr.locationId) : undefined
                    }
                  >
                    <PickerTrigger
                      id={`correct-alloc-loc-${index}`}
                      size="touch"
                      icon={<Icon name="location" className="size-3" />}
                      label={locLabel}
                      placeholder={t("purchaseAllocationLocationPlaceholder")}
                      changeLabel={t("change")}
                      onClick={() => {
                        setLocationQuery("");
                        setPickerIndex(index);
                      }}
                    />
                  </Field>
                </div>

                <div className="sm:w-36">
                  <Field
                    label={t("purchaseAllocationQtyLabel")}
                    htmlFor={`correct-alloc-qty-${index}`}
                    required
                    error={rowErr?.quantity ? t(rowErr.quantity) : undefined}
                  >
                    <DecimalInput
                      id={`correct-alloc-qty-${index}`}
                      value={row.quantity}
                      onValueChange={(nextQty) =>
                        setRows((prev) =>
                          prev.map((item, idx) =>
                            idx === index
                              ? { ...item, quantity: nextQty }
                              : item,
                          ),
                        )
                      }
                      locale={locale === "fa" ? "fa-IR" : "en-US"}
                    />
                  </Field>
                </div>
              </div>
            );
          })}
        </div>
      </ResponsiveSheet>

      <EntityPickerSheet
        open={pickerIndex !== null}
        onClose={() => setPickerIndex(null)}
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
        selectedId={
          pickerIndex !== null ? (rows[pickerIndex]?.locationId ?? null) : null
        }
        isLoading={locationsPage.status === "loading"}
        isError={locationsPage.status === "error"}
        onRetry={locationsPage.retry}
        onSelect={(pickedId) => {
          if (pickerIndex === null || !pickedId) {
            setPickerIndex(null);
            return;
          }
          const picked = locationsPage.items.find((l) => l.id === pickedId);
          const pickedName = picked
            ? locale === "fa"
              ? picked.name.fa
              : picked.name.en
            : "";
          if (pickedName) {
            setPickedNames((prev) => ({ ...prev, [pickedId]: pickedName }));
          }
          setRows((prev) =>
            prev.map((item, idx) =>
              idx === pickerIndex ? { ...item, locationId: pickedId } : item,
            ),
          );
          setPickerIndex(null);
        }}
      />
    </>
  );
}
