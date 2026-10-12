"use client";

import type {
  Item,
  Location,
  Movement,
  MovementSource,
  SessionRole,
  UsagePurposeCode,
} from "@fryto/ops-core";
import {
  DataValue,
  DecimalInput,
  SelectableOptionCard,
  toLatinDigits,
} from "@manovaspace/ui";
import * as React from "react";
import { useLocale } from "@/components/i18n/locale-provider";
import {
  LookupControls,
  useInventoryLookups,
} from "@/components/ops/inventory-lookups";
import { StorageBadge } from "../storage-badge";
import { WizardContainer } from "../wizard-container";

export interface UsageWizardProps {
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

export function UsageWizard({
  loadItemBalances,
  actorRole,
  actorLabel,
  onSuccess,
  onClose,
}: UsageWizardProps) {
  const { t, locale } = useLocale();

  const [step, setStep] = React.useState(1);
  const [selectedItemId, setSelectedItemId] = React.useState<string>("");
  const [selectedLocationId, setSelectedLocationId] =
    React.useState<string>("");
  const [qty, setQty] = React.useState<string>("");
  const [purpose, setPurpose] =
    React.useState<UsagePurposeCode>("production_order");
  const [searchQuery, setSearchQuery] = React.useState("");
  const [itemTypeFilter, setItemTypeFilter] = React.useState<
    "all" | "food" | "supplies"
  >("all");
  const [isSubmitting, setIsSubmitting] = React.useState(false);
  const [balances, setBalances] = React.useState(
    () => new Map<string, number>(),
  );
  const [loadingBalances, setLoadingBalances] = React.useState(false);
  const [balanceError, setBalanceError] = React.useState<string | null>(null);

  const lookups = useInventoryLookups({
    itemQuery: searchQuery,
    itemId: selectedItemId,
    locationIds: [selectedLocationId],
    itemsEnabled: step === 1,
    locationsEnabled: step === 2,
  });
  const items = lookups.items;
  const locations = lookups.locations;
  const [submitError, setSubmitError] = React.useState<string | null>(null);

  React.useEffect(() => {
    let active = true;
    setBalances(new Map());
    setBalanceError(null);
    if (!selectedItemId) return;
    setLoadingBalances(true);
    void loadItemBalances(
      selectedItemId,
      locations.map((row) => row.id),
    )
      .then((result) => {
        if (active) setBalances(result);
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
  const selectedLocation = locations.find((l) => l.id === selectedLocationId);

  // Filter items based on type & query
  const filteredItems = React.useMemo(() => {
    return items.filter((item) => {
      if (!item.active) return false;

      const isFood = [
        "protein",
        "seafood",
        "produce",
        "dairy_eggs",
        "bakery",
        "dry_goods",
        "condiments",
        "spices",
        "beverages",
      ].includes(item.categorySlug);

      if (itemTypeFilter === "food" && !isFood) return false;
      if (itemTypeFilter === "supplies" && isFood) return false;

      return true;
    });
  }, [items, itemTypeFilter]);

  // Active locations
  const activeLocations = React.useMemo(() => {
    return locations.filter((l) => l.active);
  }, [locations]);

  // Step validation
  const canGoNext = React.useMemo(() => {
    if (step === 1) return Boolean(selectedItemId);
    if (step === 2) return Boolean(selectedLocationId);
    if (step === 3) {
      const num = Number(toLatinDigits(qty));
      return Number.isFinite(num) && num > 0;
    }
    if (step === 4) return Boolean(purpose);
    if (step === 5) return true;
    return false;
  }, [step, selectedItemId, selectedLocationId, qty, purpose]);

  const stepTitles = [
    t("wizard.stepItem"),
    t("wizard.stepLocation"),
    t("wizard.stepQuantity"),
    t("wizard.stepPurpose"),
    t("wizard.stepReview"),
  ];

  const handleNext = () => {
    if (step < 5) {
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
    if (!selectedItem || !selectedLocation) return;
    if (isSubmitting) return;
    setSubmitError(null);
    setIsSubmitting(true);

    const parsedQty = Number(toLatinDigits(qty));

    const movement: Movement = {
      id: `mov-${Date.now()}`,
      type: "usage",
      itemId: selectedItem.id,
      qty: parsedQty,
      fromLocationId: selectedLocation.id,
      usagePurpose: purpose,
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
      title={t("wizard.usageTitle")}
      icon="🍳"
      currentStep={step}
      totalSteps={5}
      stepTitle={stepTitles[step - 1] ?? ""}
      canGoNext={canGoNext}
      onNext={handleNext}
      onBack={handleBack}
      onClose={onClose}
      isLastStep={step === 5}
      nextLabel={step === 5 ? t("wizard.confirmUsage") : undefined}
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
      {step === 2 ? (
        <LookupControls
          lookup={lookups.locationLookup}
          search={lookups.locationQuery}
          onSearch={lookups.setLocationQuery}
          label={t("wizard.stepLocation")}
        />
      ) : null}
      {/* STEP 1: Select Item */}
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

          {/* Quick Item Type Filter */}
          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={() => setItemTypeFilter("all")}
              className={`flex-1 py-2 text-xs font-bold rounded-xl transition-all ${
                itemTypeFilter === "all"
                  ? "bg-[#B82132] text-white shadow-xs"
                  : "bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400"
              }`}
            >
              {t("wizard.filterAll")}
            </button>
            <button
              type="button"
              onClick={() => setItemTypeFilter("food")}
              className={`flex-1 py-2 text-xs font-bold rounded-xl transition-all ${
                itemTypeFilter === "food"
                  ? "bg-[#B82132] text-white shadow-xs"
                  : "bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400"
              }`}
            >
              🍔 {t("wizard.filterFood")}
            </button>
            <button
              type="button"
              onClick={() => setItemTypeFilter("supplies")}
              className={`flex-1 py-2 text-xs font-bold rounded-xl transition-all ${
                itemTypeFilter === "supplies"
                  ? "bg-[#B82132] text-white shadow-xs"
                  : "bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400"
              }`}
            >
              📦 {t("wizard.filterSupplies")}
            </button>
          </div>

          <div className="space-y-2 max-h-[48vh] overflow-y-auto pt-1">
            {filteredItems.map((item) => {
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
                      <span className="text-[11px] text-slate-400 font-mono">
                        {item.unit}
                      </span>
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

      {/* STEP 2: Station / Department */}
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
            {activeLocations.map((loc) => {
              const isSelected = loc.id === selectedLocationId;
              const curBal = balances.get(`${selectedItem.id}:${loc.id}`) ?? 0;
              return (
                <button
                  key={loc.id}
                  type="button"
                  onClick={() => setSelectedLocationId(loc.id)}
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
                    {curBal > 0 && (
                      <span className="text-xs font-mono font-bold text-slate-500 block mt-1">
                        {t("wizard.inStock")}:{" "}
                        <DataValue
                          value={curBal}
                          unit={selectedItem.unit}
                          locale={locale === "fa" ? "fa-IR" : "en-US"}
                        />
                      </span>
                    )}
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

      {/* STEP 3: Quantity */}
      {step === 3 && selectedItem && (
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
            <span className="text-xs font-mono font-bold text-slate-600 dark:text-slate-300 bg-white dark:bg-slate-800 px-2.5 py-1 rounded-md border border-slate-200 dark:border-slate-700">
              {selectedItem.unit}
            </span>
          </div>

          <div className="space-y-2">
            <span className="text-xs font-bold text-slate-700 dark:text-slate-300 block">
              {t("wizard.enterQuantity")} ({selectedItem.unit}) *
            </span>
            <DecimalInput
              value={qty}
              onValueChange={setQty}
              unitLabel={selectedItem.unit}
              placeholder="0.0"
            />

            <div className="flex items-center gap-2 pt-1">
              {[0.5, 1, 2, 5].map((val) => (
                <button
                  key={val}
                  type="button"
                  onClick={() => {
                    const current = Number(toLatinDigits(qty)) || 0;
                    setQty(String(current + val));
                  }}
                  className="px-3 py-1.5 bg-slate-100 hover:bg-slate-200 dark:bg-slate-800 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-300 text-xs font-bold font-mono rounded-lg border border-slate-200 dark:border-slate-700"
                >
                  +{val}
                </button>
              ))}
            </div>
          </div>
        </div>
      )}

      {/* STEP 4: Purpose Selection */}
      {step === 4 && (
        <div className="space-y-3">
          <p className="text-xs font-bold text-slate-600 dark:text-slate-400">
            {t("wizard.usagePurposeTitle")}
          </p>

          <div className="grid grid-cols-1 gap-2.5">
            <SelectableOptionCard
              name="usagePurpose"
              value="production_order"
              selected={purpose === "production_order"}
              onSelect={() => setPurpose("production_order")}
              icon={<span className="text-xl">🍔</span>}
              label={t("wizard.usageProduction")}
              description={t("wizard.usageProductionDesc")}
            />

            <SelectableOptionCard
              name="usagePurpose"
              value="recipe_batch"
              selected={purpose === "recipe_batch"}
              onSelect={() => setPurpose("recipe_batch")}
              icon={<span className="text-xl">🍲</span>}
              label={t("wizard.usageRecipe")}
              description={t("wizard.usageRecipeDesc")}
            />

            <SelectableOptionCard
              name="usagePurpose"
              value="sanitation_cleaning"
              selected={purpose === "sanitation_cleaning"}
              onSelect={() => setPurpose("sanitation_cleaning")}
              icon={<span className="text-xl">🧼</span>}
              label={t("wizard.usageSanitation")}
              description={t("wizard.usageSanitationDesc")}
            />

            <SelectableOptionCard
              name="usagePurpose"
              value="packaging_service"
              selected={purpose === "packaging_service"}
              onSelect={() => setPurpose("packaging_service")}
              icon={<span className="text-xl">📦</span>}
              label={t("wizard.usagePackaging")}
              description={t("wizard.usagePackagingDesc")}
            />

            <SelectableOptionCard
              name="usagePurpose"
              value="other"
              selected={purpose === "other"}
              onSelect={() => setPurpose("other")}
              icon={<span className="text-xl">🔧</span>}
              label={t("wizard.usageOther")}
              description={t("wizard.usageOtherDesc")}
            />
          </div>
        </div>
      )}

      {/* STEP 5: Review & Confirm */}
      {step === 5 && selectedItem && selectedLocation && (
        <div className="space-y-4">
          <div className="p-4 bg-slate-50 dark:bg-slate-900/60 rounded-2xl border border-slate-200 dark:border-slate-800 space-y-3">
            <div className="flex items-center justify-between pb-3 border-b border-slate-200 dark:border-slate-800">
              <span className="text-xs text-slate-500 font-bold">
                {t("wizard.stepItem")}
              </span>
              <span className="text-sm font-bold text-slate-900 dark:text-slate-100">
                {selectedItem.name}
              </span>
            </div>

            <div className="flex items-center justify-between pb-3 border-b border-slate-200 dark:border-slate-800">
              <span className="text-xs text-slate-500 font-bold">
                {t("wizard.sourceLocation")}
              </span>
              <span className="text-sm font-bold text-slate-800 dark:text-slate-200">
                {selectedLocation.name}
              </span>
            </div>

            <div className="flex items-center justify-between pb-3 border-b border-slate-200 dark:border-slate-800">
              <span className="text-xs text-slate-500 font-bold">
                {t("wizard.stepQuantity")}
              </span>
              <div className="text-base font-bold text-blue-600 dark:text-blue-400">
                -
                <DataValue
                  value={qty}
                  unit={selectedItem.unit}
                  locale={locale === "fa" ? "fa-IR" : "en-US"}
                />
              </div>
            </div>

            <div className="flex items-center justify-between pt-1">
              <span className="text-xs text-slate-500 font-bold">
                {t("wizard.stepPurpose")}
              </span>
              <span className="text-xs font-bold px-2.5 py-1 rounded-full bg-blue-100 text-blue-800 dark:bg-blue-950 dark:text-blue-300">
                {purpose.replace("_", " ")}
              </span>
            </div>
          </div>
        </div>
      )}
    </WizardContainer>
  );
}
