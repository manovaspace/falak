"use client";

import {
  DecimalInput,
  Label,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useState } from "react";
import { useI18n } from "../../lib/i18n";
import { itemBalance, type Store, type User } from "../../lib/store";
import { useAdaptiveList } from "../../lib/useAdaptiveList";
import { Button, SearchField } from "../ui";
import {
  formatNumber,
  ItemSelectCard,
  LocationSelector,
  localized,
  SuccessPage,
  WizardFooter,
  WizardSection,
  WizardShell,
} from "./WizardComponents";

export interface AdjustWizardProps {
  store: Store;
  user: User;
  onSubmit: (
    userId: string,
    itemId: string,
    locationId: string,
    actual: number,
    reason?: string,
  ) => void;
  onClose: () => void;
}

export function AdjustWizard({
  store,
  user,
  onSubmit,
  onClose,
}: AdjustWizardProps) {
  const { locale, t, localizeDigits } = useI18n();
  const [step, setStep] = useState(0);
  const [location, setLocation] = useState("");
  const [item, setItem] = useState("");
  const [actual, setActual] = useState("");
  const [reasonId, setReasonId] = useState("");
  const [complete, setComplete] = useState(false);

  const expected = item && location ? itemBalance(store, item, location) : 0;
  const hasActual = actual.trim() !== "";
  const numericActual = hasActual ? Number(actual) : 0;
  const difference = hasActual ? numericActual - expected : 0;
  const hasVariance = hasActual && Math.abs(difference) > 0.0001;

  const stepLabels = [t("chooseLocation"), t("chooseItem"), t("actualCount")];

  const adjustReasons = store.reasons.filter(
    (entry) => entry.type === "adjust" && entry.active !== false,
  );

  const {
    query: itemQuery,
    setQuery: setItemQuery,
    shouldShowSearch: shouldShowItemSearch,
    visibleItems: filteredItems,
    hasMore: hasMoreItems,
    loadMore: loadMoreItems,
    remainingCount: remainingItemsCount,
  } = useAdaptiveList(store.items, {
    filter: (entry, q) =>
      localized(entry, locale).toLowerCase().includes(q.toLowerCase()),
    threshold: 6,
    chunkSize: 12,
  });

  if (complete)
    return (
      <SuccessPage
        title={t("adjustSuccess")}
        icon="adjust"
        onClose={onClose}
        extraAction={
          <Button
            variant="secondary"
            className="w-full sm:w-auto"
            onClick={() => {
              setItem("");
              setActual("");
              setReasonId("");
              setItemQuery("");
              setStep(1);
              setComplete(false);
            }}
          >
            {t("auditNextItem")}
          </Button>
        }
      />
    );

  return (
    <WizardShell
      title={t("adjust")}
      step={step}
      total={3}
      stepLabels={stepLabels}
      onBack={step ? () => setStep(step - 1) : onClose}
      onClose={onClose}
    >
      {step === 0 && (
        <WizardSection title={t("chooseLocation")}>
          <LocationSelector
            store={store}
            value={location}
            onChange={(locationId) => {
              setLocation(locationId);
              setStep(1);
            }}
          />
        </WizardSection>
      )}
      {step === 1 && (
        <WizardSection
          title={t("chooseItem")}
          subtitle={localized(
            store.locations.find((entry) => entry.id === location)!,
            locale,
          )}
        >
          {shouldShowItemSearch && (
            <SearchField
              value={itemQuery}
              onChange={(event) => setItemQuery(event.target.value)}
              placeholder={t("searchItems")}
              autoFocus
            />
          )}
          <div className="entity-list selection-list">
            {filteredItems.map((entry) => (
              <ItemSelectCard
                key={entry.id}
                item={entry}
                store={store}
                source={location}
                selected={item === entry.id}
                onClick={() => {
                  setItem(entry.id);
                  setStep(2);
                }}
              />
            ))}
          </div>
          {hasMoreItems && (
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={loadMoreItems}
              className="w-full mt-2 text-xs"
            >
              {t("showMore")} (+{remainingItemsCount})
            </Button>
          )}
        </WizardSection>
      )}
      {step === 2 && (
        <WizardSection title={t("actualCount")}>
          <div className="count-panel">
            <div>
              <span>{t("expected")}</span>
              <strong>
                {formatNumber(expected, locale)}{" "}
                {item &&
                  t(store.items.find((entry) => entry.id === item)!.unit)}
              </strong>
            </div>
            <DecimalInput
              value={actual}
              onValueChange={setActual}
              unitLabel={
                item
                  ? t(store.items.find((entry) => entry.id === item)!.unit)
                  : undefined
              }
              locale={locale === "fa" ? "fa-IR" : "en-US"}
              placeholder={localizeDigits("0")}
              className="h-10 text-sm rounded-lg border-border bg-card text-foreground"
              autoFocus
            />
            <div className="difference-row">
              <span>{t("difference")}</span>
              {!hasActual ? (
                <span className="text-muted-foreground">—</span>
              ) : difference === 0 ? (
                <strong className="text-emerald-600 dark:text-emerald-400">
                  0 ({t("balancedCount")})
                </strong>
              ) : difference < 0 ? (
                <strong className="text-rose-600 dark:text-rose-400">
                  {formatNumber(difference, locale)} ({t("shortage")})
                </strong>
              ) : (
                <strong className="text-blue-600 dark:text-blue-400">
                  +{formatNumber(difference, locale)} ({t("surplus")})
                </strong>
              )}
            </div>

            {hasVariance && adjustReasons.length > 0 && (
              <div className="flex flex-col gap-1 w-full min-w-0 mt-3 pt-3 border-t border-border">
                <Label className="text-xs font-semibold text-foreground">
                  {t("varianceReason")}
                </Label>
                <Select
                  value={reasonId || undefined}
                  onValueChange={setReasonId}
                >
                  <SelectTrigger className="w-full h-10 text-sm rounded-lg border-border bg-card text-foreground">
                    <SelectValue placeholder={t("chooseReason")} />
                  </SelectTrigger>
                  <SelectContent className="rounded-xl border border-border bg-card shadow-lg z-50 max-h-60">
                    {adjustReasons.map((r) => (
                      <SelectItem key={r.id} value={r.id} className="text-sm">
                        {localized(r, locale)}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            )}
          </div>
        </WizardSection>
      )}
      {step === 2 && (
        <WizardFooter>
          <Button
            className="button--wide"
            disabled={!hasActual}
            onClick={() => {
              onSubmit(
                user.id,
                item,
                location,
                Number(actual),
                reasonId || undefined,
              );
              setComplete(true);
            }}
          >
            {t("submit")}
          </Button>
        </WizardFooter>
      )}
    </WizardShell>
  );
}

export default AdjustWizard;
