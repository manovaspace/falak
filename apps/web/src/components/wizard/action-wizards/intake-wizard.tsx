"use client";

import type {
  Item,
  Location,
  Movement,
  MovementSource,
  SessionRole,
} from "@fryto/ops-core";
import { DataValue, DecimalInput, toLatinDigits } from "@manovaspace/ui";
import * as React from "react";
import { useLocale } from "@/components/i18n/locale-provider";
import { StorageBadge, StorageMismatchNotice } from "../storage-badge";
import { WizardContainer } from "../wizard-container";

export interface IntakeWizardProps {
  items: Item[];
  locations: Location[];
  actorRole: SessionRole;
  actorLabel: string;
  onSuccess: (movement: Movement) => void;
  onClose: () => void;
}

export function IntakeWizard({
  items,
  locations,
  actorRole,
  actorLabel,
  onSuccess,
  onClose,
}: IntakeWizardProps) {
  const { t, locale } = useLocale();

  const [step, setStep] = React.useState(1);
  const [selectedItemId, setSelectedItemId] = React.useState<string>("");
  const [selectedLocationId, setSelectedLocationId] =
    React.useState<string>("");
  const [qty, setQty] = React.useState<string>("");
  const [unitCost, setUnitCost] = React.useState<string>("");
  const [searchQuery, setSearchQuery] = React.useState("");
  const [selectedCategory, setSelectedCategory] = React.useState<string>("all");
  const [isSubmitting, setIsSubmitting] = React.useState(false);

  const selectedItem = items.find((i) => i.id === selectedItemId);
  const selectedLocation = locations.find((l) => l.id === selectedLocationId);

  // Filter items
  const filteredItems = React.useMemo(() => {
    return items.filter((item) => {
      if (!item.active) return false;
      const matchSearch =
        !searchQuery.trim() ||
        item.name.toLowerCase().includes(searchQuery.toLowerCase());
      const matchCat =
        selectedCategory === "all" ||
        item.categorySlug === selectedCategory ||
        item.categoryId === selectedCategory;
      return matchSearch && matchCat;
    });
  }, [items, searchQuery, selectedCategory]);

  // Unique categories for pills
  const categories = React.useMemo(() => {
    const slugs = new Set(items.map((i) => i.categorySlug || "other"));
    return Array.from(slugs);
  }, [items]);

  // Active locations only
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
    if (step === 4) return true;
    return false;
  }, [step, selectedItemId, selectedLocationId, qty]);

  const stepTitles = [
    t("wizard.stepItem"),
    t("wizard.stepLocation"),
    t("wizard.stepQuantity"),
    t("wizard.stepReview"),
  ];

  const handleNext = () => {
    if (step < 4) {
      setStep((s) => s + 1);
    } else {
      handleCommit();
    }
  };

  const handleBack = () => {
    if (step > 1) {
      setStep((s) => s - 1);
    }
  };

  const handleCommit = () => {
    if (!selectedItem || !selectedLocation) return;
    setIsSubmitting(true);

    const parsedQty = Number(toLatinDigits(qty));
    const parsedCost = unitCost.trim()
      ? Number(toLatinDigits(unitCost))
      : undefined;

    const movement: Movement = {
      id: `mov-${Date.now()}`,
      type: "intake",
      itemId: selectedItem.id,
      qty: parsedQty,
      toLocationId: selectedLocation.id,
      unitPrice: parsedCost,
      lineTotal: parsedCost ? parsedCost * parsedQty : undefined,
      source: "manual" as MovementSource,
      actorRole,
      actorLabel,
      createdAt: new Date().toISOString(),
    };

    onSuccess(movement);
  };

  return (
    <WizardContainer
      title={t("wizard.intakeTitle")}
      icon="📥"
      currentStep={step}
      totalSteps={4}
      stepTitle={stepTitles[step - 1] ?? ""}
      canGoNext={canGoNext}
      onNext={handleNext}
      onBack={handleBack}
      onClose={onClose}
      isLastStep={step === 4}
      nextLabel={step === 4 ? t("wizard.confirmIntake") : undefined}
      isLoading={isSubmitting}
    >
      {/* STEP 1: Select Item */}
      {step === 1 && (
        <div className="space-y-3">
          {/* Search bar */}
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

          {/* Category Pills */}
          <div className="flex items-center gap-1.5 overflow-x-auto pb-1 no-scrollbar">
            <button
              type="button"
              onClick={() => setSelectedCategory("all")}
              className={`px-3 py-1.5 rounded-lg text-xs font-bold shrink-0 transition-all ${
                selectedCategory === "all"
                  ? "bg-[#B82132] text-white shadow-xs"
                  : "bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200"
              }`}
            >
              {t("wizard.filterAll")}
            </button>
            {categories.map((cat) => (
              <button
                key={cat}
                type="button"
                onClick={() => setSelectedCategory(cat)}
                className={`px-3 py-1.5 rounded-lg text-xs font-bold shrink-0 capitalize transition-all ${
                  selectedCategory === cat
                    ? "bg-[#B82132] text-white shadow-xs"
                    : "bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200"
                }`}
              >
                {cat.replace("_", " ")}
              </button>
            ))}
          </div>

          {/* Items List */}
          <div className="space-y-2 max-h-[50vh] overflow-y-auto pt-1">
            {filteredItems.length === 0 ? (
              <p className="text-center py-8 text-xs text-slate-400">
                {t("wizard.noItemsMatch")}
              </p>
            ) : (
              filteredItems.map((item) => {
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
              })
            )}
          </div>
        </div>
      )}

      {/* STEP 2: Select Destination Location */}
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
            {t("wizard.targetLocation")}
          </p>

          <div className="space-y-2 max-h-[45vh] overflow-y-auto">
            {activeLocations.map((loc) => {
              const isSelected = loc.id === selectedLocationId;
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

          {selectedLocation && (
            <StorageMismatchNotice
              required={selectedItem.storageRequirement}
              actual={selectedLocation.storageCapability}
            />
          )}
        </div>
      )}

      {/* STEP 3: Quantity & Unit Price */}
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
            {/* Quick increment helpers */}
            <div className="flex items-center gap-2 pt-1">
              {[1, 5, 10, 25].map((val) => (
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

          <div className="space-y-2 pt-2 border-t border-slate-100 dark:border-slate-800">
            <span className="text-xs font-bold text-slate-700 dark:text-slate-300 block">
              {t("wizard.unitCostOptional")}
            </span>
            <DecimalInput
              value={unitCost}
              onValueChange={setUnitCost}
              integer
              unitLabel="تومان"
              placeholder={
                selectedItem.unitCostToman
                  ? String(selectedItem.unitCostToman)
                  : "0"
              }
            />
          </div>
        </div>
      )}

      {/* STEP 4: Review & Confirm */}
      {step === 4 && selectedItem && selectedLocation && (
        <div className="space-y-4">
          <div className="p-4 bg-slate-50 dark:bg-slate-900/60 rounded-2xl border border-slate-200 dark:border-slate-800 space-y-3">
            <div className="flex items-center justify-between pb-3 border-b border-slate-200 dark:border-slate-800">
              <span className="text-xs text-slate-500 font-bold">
                {t("wizard.stepItem")}
              </span>
              <div className="flex items-center gap-2">
                <span className="text-sm font-bold text-slate-900 dark:text-slate-100">
                  {selectedItem.name}
                </span>
                <StorageBadge requirement={selectedItem.storageRequirement} />
              </div>
            </div>

            <div className="flex items-center justify-between pb-3 border-b border-slate-200 dark:border-slate-800">
              <span className="text-xs text-slate-500 font-bold">
                {t("wizard.targetLocation")}
              </span>
              <span className="text-sm font-bold text-slate-800 dark:text-slate-200">
                {selectedLocation.name}
              </span>
            </div>

            <div className="flex items-center justify-between pb-3 border-b border-slate-200 dark:border-slate-800">
              <span className="text-xs text-slate-500 font-bold">
                {t("wizard.stepQuantity")}
              </span>
              <div className="text-base font-bold text-emerald-600 dark:text-emerald-400">
                +
                <DataValue
                  value={qty}
                  unit={selectedItem.unit}
                  locale={locale === "fa" ? "fa-IR" : "en-US"}
                />
              </div>
            </div>

            {unitCost.trim() && (
              <div className="flex items-center justify-between pb-3 border-b border-slate-200 dark:border-slate-800">
                <span className="text-xs text-slate-500 font-bold">
                  {t("wizard.unitCostOptional")}
                </span>
                <span className="text-sm font-bold font-mono">
                  <DataValue
                    value={unitCost}
                    unit="تومان"
                    locale={locale === "fa" ? "fa-IR" : "en-US"}
                  />
                </span>
              </div>
            )}

            <div className="flex items-center justify-between pt-1">
              <span className="text-xs text-slate-500 font-bold">
                {t("audit.operator")}
              </span>
              <span className="text-xs font-semibold text-slate-700 dark:text-slate-300">
                {actorLabel}
              </span>
            </div>
          </div>

          <StorageMismatchNotice
            required={selectedItem.storageRequirement}
            actual={selectedLocation.storageCapability}
          />
        </div>
      )}
    </WizardContainer>
  );
}
