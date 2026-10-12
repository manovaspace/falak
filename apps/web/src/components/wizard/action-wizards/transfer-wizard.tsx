"use client";

import type {
  Item,
  Location,
  Movement,
  MovementSource,
  SessionRole,
} from "@fryto/ops-core";
import {
  DataValue,
  DecimalInput,
  persianizeDigits,
  toLatinDigits,
} from "@manovaspace/ui";
import * as React from "react";
import { useLocale } from "@/components/i18n/locale-provider";
import {
  LookupControls,
  useInventoryLookups,
} from "@/components/ops/inventory-lookups";
import { StorageBadge, StorageMismatchNotice } from "../storage-badge";
import { WizardContainer } from "../wizard-container";

export interface TransferWizardProps {
  items: Item[];
  locations: Location[];
  loadItemBalances: (
    itemId: string,
    locationIds?: string[],
  ) => Promise<Map<string, number>>;
  actorRole: SessionRole;
  actorLabel: string;
  onSuccess: (movement: Movement) => void | Promise<void>;
  onClose: () => void;
}

export function TransferWizard({
  loadItemBalances,
  actorRole,
  actorLabel,
  onSuccess,
  onClose,
}: TransferWizardProps) {
  const { t, locale } = useLocale();

  const [step, setStep] = React.useState(1);
  const [selectedItemId, setSelectedItemId] = React.useState<string>("");
  const [sourceLocId, setSourceLocId] = React.useState<string>("");
  const [targetLocId, setTargetLocId] = React.useState<string>("");
  const [qty, setQty] = React.useState<string>("");
  const [searchQuery, setSearchQuery] = React.useState("");
  const [isSubmitting, setIsSubmitting] = React.useState(false);
  const [workflowBalances, setWorkflowBalances] = React.useState(
    () => new Map<string, number>(),
  );
  const [loadingBalances, setLoadingBalances] = React.useState(false);
  const [balanceError, setBalanceError] = React.useState<string | null>(null);

  const lookups = useInventoryLookups({
    itemQuery: searchQuery,
    itemId: selectedItemId,
    locationIds: [sourceLocId, targetLocId],
    itemsEnabled: step === 1,
    locationsEnabled: step === 2 || step === 3,
  });
  const items = lookups.items;
  const locations = lookups.locations;
  const [submitError, setSubmitError] = React.useState<string | null>(null);

  React.useEffect(() => {
    let active = true;
    setWorkflowBalances(new Map());
    setBalanceError(null);
    if (!selectedItemId) return;
    setLoadingBalances(true);
    void loadItemBalances(
      selectedItemId,
      locations.map((row) => row.id),
    )
      .then((result) => {
        if (active) setWorkflowBalances(result);
      })
      .catch((cause: unknown) => {
        if (active) {
          setBalanceError(
            cause instanceof Error ? cause.message : "Unable to load balances",
          );
        }
      })
      .finally(() => {
        if (active) setLoadingBalances(false);
      });
    return () => {
      active = false;
    };
  }, [selectedItemId, loadItemBalances, locations]);

  const selectedItem = items.find((i) => i.id === selectedItemId);
  const sourceLocation = locations.find((l) => l.id === sourceLocId);
  const targetLocation = locations.find((l) => l.id === targetLocId);

  // Compute total available stock per item
  const itemTotalStock = React.useCallback(
    (itemId: string) => {
      let total = 0;
      for (const loc of locations) {
        const bal = workflowBalances.get(`${itemId}:${loc.id}`) ?? 0;
        if (bal > 0) total += bal;
      }
      return total;
    },
    [locations, workflowBalances],
  );

  // Items with positive stock balance
  const availableItems = React.useMemo(() => {
    return items
      .filter((item) => {
        if (!item.active) return false;
        return true;
      })
      .map((item) => ({
        ...item,
        totalStock: itemTotalStock(item.id),
      }));
  }, [items, itemTotalStock]);

  // Locations holding positive balance of selected item
  const sourceLocations = React.useMemo(() => {
    if (!selectedItemId) return [];
    return locations
      .map((loc) => ({
        location: loc,
        available: workflowBalances.get(`${selectedItemId}:${loc.id}`) ?? 0,
      }))
      .filter((entry) => entry.available > 0 && entry.location.active);
  }, [selectedItemId, locations, workflowBalances]);

  // Available balance in selected source location
  const sourceBalance = React.useMemo(() => {
    if (!selectedItemId || !sourceLocId) return 0;
    return workflowBalances.get(`${selectedItemId}:${sourceLocId}`) ?? 0;
  }, [selectedItemId, sourceLocId, workflowBalances]);

  // Target locations (excluding source)
  const targetLocations = React.useMemo(() => {
    return locations.filter((l) => l.active && l.id !== sourceLocId);
  }, [locations, sourceLocId]);

  // Step validation
  const canGoNext = React.useMemo(() => {
    if (step === 1) return Boolean(selectedItemId);
    if (step === 2) return !loadingBalances && Boolean(sourceLocId);
    if (step === 3) return Boolean(targetLocId);
    if (step === 4) {
      const num = Number(toLatinDigits(qty));
      return Number.isFinite(num) && num > 0 && num <= sourceBalance;
    }
    return false;
  }, [
    step,
    selectedItemId,
    sourceLocId,
    targetLocId,
    qty,
    sourceBalance,
    loadingBalances,
  ]);

  const stepTitles = [
    t("wizard.stepItem"),
    t("wizard.stepSource"),
    t("wizard.stepTarget"),
    t("wizard.stepQuantity"),
  ];

  const handleNext = () => {
    if (step < 4) {
      setStep((s) => s + 1);
    } else {
      void handleCommit();
    }
  };

  const handleBack = () => {
    if (step > 1) {
      setStep((s) => s - 1);
    }
  };

  const handleCommit = async () => {
    if (!selectedItem || !sourceLocation || !targetLocation) return;
    if (isSubmitting) return;
    setSubmitError(null);
    setIsSubmitting(true);

    const parsedQty = Number(toLatinDigits(qty));

    const movement: Movement = {
      id: `mov-${Date.now()}`,
      type: "transfer",
      itemId: selectedItem.id,
      qty: parsedQty,
      fromLocationId: sourceLocation.id,
      toLocationId: targetLocation.id,
      source: "manual" as MovementSource,
      actorRole,
      actorLabel,
      createdAt: new Date().toISOString(),
    };

    try {
      await onSuccess(movement);
    } catch (cause) {
      setSubmitError(
        cause instanceof Error ? cause.message : t("move.saveFailed"),
      );
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <WizardContainer
      title={t("wizard.transferTitle")}
      icon="🔄"
      currentStep={step}
      totalSteps={4}
      stepTitle={stepTitles[step - 1] ?? ""}
      canGoNext={canGoNext}
      onNext={handleNext}
      onBack={handleBack}
      onClose={onClose}
      isLastStep={step === 4}
      nextLabel={step === 4 ? t("wizard.confirmTransfer") : undefined}
      isLoading={isSubmitting}
    >
      {submitError ? (
        <p className="text-sm text-destructive" role="alert">
          {submitError}
        </p>
      ) : null}
      {step === 1 ? (
        <LookupControls
          lookup={lookups.itemLookup}
          label={t("wizard.stepItem")}
        />
      ) : null}
      {step === 2 || step === 3 ? (
        <LookupControls
          lookup={lookups.locationLookup}
          search={lookups.locationQuery}
          onSearch={lookups.setLocationQuery}
          label={t("wizard.stepLocation")}
        />
      ) : null}
      {/* STEP 1: Select Item to Move */}
      {step === 1 && (
        <div className="space-y-3">
          <div className="relative">
            <input
              type="text"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder={t("wizard.searchPlaceholder")}
              className="w-full h-12 px-4 rounded-xl border border-slate-300 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-slate-900 dark:text-slate-100 text-sm focus:outline-none focus:ring-2 focus:ring-[#B82132]/30"
            />
            {searchQuery && (
              <button
                type="button"
                onClick={() => setSearchQuery("")}
                className="absolute end-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 text-sm"
              >
                ✕
              </button>
            )}
          </div>

          <div className="space-y-2 max-h-[50vh] overflow-y-auto pt-1">
            {availableItems.length === 0 ? (
              <p className="text-center py-8 text-xs text-slate-400">
                {t("wizard.noStockAvailable")}
              </p>
            ) : (
              availableItems.map((item) => {
                const isSelected = item.id === selectedItemId;
                return (
                  <button
                    key={item.id}
                    type="button"
                    onClick={() => setSelectedItemId(item.id)}
                    className={`w-full p-3.5 rounded-2xl border text-start flex items-center justify-between transition-all ${
                      isSelected
                        ? "border-[#B82132] bg-[#B82132]/5 ring-2 ring-[#B82132]/20 shadow-xs"
                        : "border-slate-200 dark:border-slate-800 hover:border-slate-300 dark:hover:border-slate-700 bg-white dark:bg-slate-900"
                    }`}
                  >
                    <div className="flex-1 min-w-0 me-3">
                      <p className="text-sm font-bold text-slate-900 dark:text-slate-100 truncate">
                        {item.name}
                      </p>
                      <div className="flex items-center gap-2 mt-1">
                        <StorageBadge requirement={item.storageRequirement} />
                        {isSelected ? (
                          <span className="text-xs font-mono font-bold text-emerald-600 dark:text-emerald-400">
                            {t("wizard.totalStock")}:{" "}
                            <DataValue
                              value={item.totalStock}
                              unit={item.unit}
                              locale={locale === "fa" ? "fa-IR" : "en-US"}
                            />
                          </span>
                        ) : null}
                      </div>
                    </div>

                    <div
                      className={`w-6 h-6 rounded-full border flex items-center justify-center text-xs font-bold shrink-0 transition-all ${
                        isSelected
                          ? "bg-[#B82132] border-[#B82132] text-white"
                          : "border-slate-300 dark:border-slate-700 text-transparent"
                      }`}
                    >
                      ✓
                    </div>
                  </button>
                );
              })
            )}
          </div>
        </div>
      )}

      {/* STEP 2: Select Source Location */}
      {step === 2 && selectedItem && (
        <div className="space-y-4">
          <div className="p-3 bg-slate-100 dark:bg-slate-900 rounded-xl flex items-center justify-between">
            <div>
              <span className="text-xs text-slate-500 block">
                {t("wizard.stepItem")}
              </span>
              <span className="text-sm font-bold text-slate-900 dark:text-slate-100">
                {selectedItem.name}
              </span>
            </div>
            <StorageBadge requirement={selectedItem.storageRequirement} />
          </div>

          <p className="text-xs font-bold text-slate-600 dark:text-slate-400">
            {t("wizard.sourceLocation")}
          </p>
          {balanceError ? (
            <p className="text-sm text-destructive" role="alert">
              {balanceError}
            </p>
          ) : loadingBalances ? (
            <p className="text-sm text-muted-foreground" role="status">
              {t("common.loading")}
            </p>
          ) : null}

          <div className="space-y-2 max-h-[45vh] overflow-y-auto">
            {sourceLocations.map(({ location: loc, available }) => {
              const isSelected = loc.id === sourceLocId;
              return (
                <button
                  key={loc.id}
                  type="button"
                  onClick={() => setSourceLocId(loc.id)}
                  className={`w-full p-3.5 rounded-2xl border text-start flex items-center justify-between transition-all ${
                    isSelected
                      ? "border-[#B82132] bg-[#B82132]/5 ring-2 ring-[#B82132]/20 shadow-xs"
                      : "border-slate-200 dark:border-slate-800 hover:border-slate-300 dark:hover:border-slate-700 bg-white dark:bg-slate-900"
                  }`}
                >
                  <div className="flex-1 min-w-0 me-3">
                    <p className="text-sm font-bold text-slate-900 dark:text-slate-100">
                      {loc.name}
                    </p>
                    <p className="text-[11px] text-slate-400 font-mono mt-0.5">
                      {loc.path || `/${loc.id}`}
                    </p>
                    <div className="text-xs font-bold text-emerald-600 dark:text-emerald-400 mt-1">
                      {t("wizard.availableAt")}:{" "}
                      <DataValue
                        value={available}
                        unit={selectedItem.unit}
                        locale={locale === "fa" ? "fa-IR" : "en-US"}
                      />
                    </div>
                  </div>

                  <div
                    className={`w-6 h-6 rounded-full border flex items-center justify-center text-xs font-bold shrink-0 transition-all ${
                      isSelected
                        ? "bg-[#B82132] border-[#B82132] text-white"
                        : "border-slate-300 dark:border-slate-700 text-transparent"
                    }`}
                  >
                    ✓
                  </div>
                </button>
              );
            })}
          </div>
        </div>
      )}

      {/* STEP 3: Select Target Location */}
      {step === 3 && selectedItem && sourceLocation && (
        <div className="space-y-4">
          <div className="p-3 bg-slate-100 dark:bg-slate-900 rounded-xl flex items-center justify-between">
            <div>
              <span className="text-xs text-slate-500 block">
                {t("wizard.sourceLocation")}
              </span>
              <span className="text-sm font-bold text-slate-900 dark:text-slate-100">
                {sourceLocation.name}
              </span>
            </div>
            <div className="text-xs font-mono font-bold text-emerald-600">
              <DataValue
                value={sourceBalance}
                unit={selectedItem.unit}
                locale={locale === "fa" ? "fa-IR" : "en-US"}
              />
            </div>
          </div>

          <p className="text-xs font-bold text-slate-600 dark:text-slate-400">
            {t("wizard.targetLocation")}
          </p>

          <div className="space-y-2 max-h-[45vh] overflow-y-auto">
            {targetLocations.map((loc) => {
              const isSelected = loc.id === targetLocId;
              return (
                <button
                  key={loc.id}
                  type="button"
                  onClick={() => setTargetLocId(loc.id)}
                  className={`w-full p-3.5 rounded-2xl border text-start flex items-center justify-between transition-all ${
                    isSelected
                      ? "border-[#B82132] bg-[#B82132]/5 ring-2 ring-[#B82132]/20 shadow-xs"
                      : "border-slate-200 dark:border-slate-800 hover:border-slate-300 dark:hover:border-slate-700 bg-white dark:bg-slate-900"
                  }`}
                >
                  <div className="flex-1 min-w-0 me-3">
                    <p className="text-sm font-bold text-slate-900 dark:text-slate-100">
                      {loc.name}
                    </p>
                    <div className="flex items-center gap-2 mt-1">
                      <span className="text-[11px] text-slate-400 font-mono">
                        {loc.path || `/${loc.id}`}
                      </span>
                      {loc.storageCapability && (
                        <StorageBadge requirement={loc.storageCapability} />
                      )}
                    </div>
                  </div>

                  <div
                    className={`w-6 h-6 rounded-full border flex items-center justify-center text-xs font-bold shrink-0 transition-all ${
                      isSelected
                        ? "bg-[#B82132] border-[#B82132] text-white"
                        : "border-slate-300 dark:border-slate-700 text-transparent"
                    }`}
                  >
                    ✓
                  </div>
                </button>
              );
            })}
          </div>

          {targetLocation && (
            <StorageMismatchNotice
              required={selectedItem.storageRequirement}
              actual={targetLocation.storageCapability}
            />
          )}
        </div>
      )}

      {/* STEP 4: Quantity & Flow Preview */}
      {step === 4 && selectedItem && sourceLocation && targetLocation && (
        <div className="space-y-4">
          {/* Transfer Flow Diagram */}
          <div className="p-4 bg-slate-50 dark:bg-slate-900/60 rounded-2xl border border-slate-200 dark:border-slate-800 flex items-center justify-between text-center">
            <div className="flex-1">
              <span className="text-[11px] text-slate-400 block">
                {t("wizard.sourceLocation")}
              </span>
              <p className="text-sm font-bold text-slate-800 dark:text-slate-200 truncate">
                {sourceLocation.name}
              </p>
              <span className="text-xs font-mono text-slate-500">
                <DataValue
                  value={sourceBalance}
                  unit={selectedItem.unit}
                  locale={locale === "fa" ? "fa-IR" : "en-US"}
                />
              </span>
            </div>

            <div className="px-3 text-slate-400 font-bold text-xl">⇄</div>

            <div className="flex-1">
              <span className="text-[11px] text-slate-400 block">
                {t("wizard.targetLocation")}
              </span>
              <p className="text-sm font-bold text-slate-800 dark:text-slate-200 truncate">
                {targetLocation.name}
              </p>
              <StorageBadge requirement={targetLocation.storageCapability} />
            </div>
          </div>

          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <span className="text-xs font-bold text-slate-700 dark:text-slate-300">
                {t("wizard.enterQuantity")} ({selectedItem.unit}) *
              </span>
              <span className="text-xs text-slate-400 font-mono">
                {t("wizard.maxAvailable", {
                  max:
                    locale === "fa"
                      ? persianizeDigits(sourceBalance)
                      : String(sourceBalance),
                  unit: selectedItem.unit,
                })}
              </span>
            </div>

            <DecimalInput
              value={qty}
              onValueChange={setQty}
              unitLabel={selectedItem.unit}
              placeholder="0.0"
              autoFocus
            />

            {/* Quick Cap Buttons: [25%], [50%], [All] */}
            <div className="grid grid-cols-3 gap-2 pt-1">
              <button
                type="button"
                onClick={() => {
                  const val = (sourceBalance * 0.25)
                    .toFixed(2)
                    .replace(/\.00$/, "");
                  setQty(val);
                }}
                className="py-2 bg-slate-100 hover:bg-slate-200 dark:bg-slate-800 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-300 text-xs font-bold rounded-xl border border-slate-200 dark:border-slate-700"
              >
                {t("wizard.transferCap25")}
              </button>
              <button
                type="button"
                onClick={() => {
                  const val = (sourceBalance * 0.5)
                    .toFixed(2)
                    .replace(/\.00$/, "");
                  setQty(val);
                }}
                className="py-2 bg-slate-100 hover:bg-slate-200 dark:bg-slate-800 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-300 text-xs font-bold rounded-xl border border-slate-200 dark:border-slate-700"
              >
                {t("wizard.transferCap50")}
              </button>
              <button
                type="button"
                onClick={() => setQty(String(sourceBalance))}
                className="py-2 bg-[#B82132]/10 hover:bg-[#B82132]/20 text-[#B82132] text-xs font-bold rounded-xl border border-[#B82132]/30 font-mono"
              >
                {t("wizard.transferCapAll", {
                  max:
                    locale === "fa"
                      ? persianizeDigits(sourceBalance)
                      : String(sourceBalance),
                })}
              </button>
            </div>
          </div>

          <StorageMismatchNotice
            required={selectedItem.storageRequirement}
            actual={targetLocation.storageCapability}
          />
        </div>
      )}
    </WizardContainer>
  );
}
