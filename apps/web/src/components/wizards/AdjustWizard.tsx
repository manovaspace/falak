"use client";

import { DecimalInput } from "@manovaspace/ui";
import { useState } from "react";
import { useI18n } from "../../lib/i18n";
import { itemBalance, type Store, type User } from "../../lib/store";
import { Button } from "../ui";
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
  const [complete, setComplete] = useState(false);
  const expected = item && location ? itemBalance(store, item, location) : 0;
  const difference = Number(actual) - expected;

  const stepLabels = [t("chooseLocation"), t("chooseItem"), t("actualCount")];

  if (complete)
    return (
      <SuccessPage title={t("adjustSuccess")} icon="adjust" onClose={onClose} />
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
          <div className="entity-list selection-list">
            {store.items.map((entry) => (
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
              <strong>
                {difference > 0 ? "+" : ""}
                {formatNumber(difference || 0, locale)}
              </strong>
            </div>
          </div>
        </WizardSection>
      )}
      {step === 2 && (
        <WizardFooter>
          <Button
            className="button--wide"
            disabled={actual === ""}
            onClick={() => {
              onSubmit(user.id, item, location, Number(actual));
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
