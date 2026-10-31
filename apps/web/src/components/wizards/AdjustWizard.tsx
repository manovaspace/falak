"use client";

import { Button, DecimalInput, ProgressiveDialog } from "@manovaspace/ui";
import { useMemo, useRef, useState } from "react";
import { formatNumber } from "../../lib/format";
import { useI18n } from "../../lib/i18n";
import {
  type ItemPickerState,
  initialItemPickerState,
  type PickerRow,
} from "../../lib/item-picker";
import {
  type MovementRequestKey,
  requestKeyFor,
  stableSignature,
} from "../../lib/movements/request-key";
import { type Item, itemBalance, type Store, type User } from "../../lib/store";
import { ItemPicker } from "./ItemPicker";
import { StepSection, SuccessContent } from "./StepContent";
import {
  categoryOptions,
  ItemSelectCard,
  LocationSelector,
  localized,
  useSubmitState,
} from "./WizardComponents";

export interface AdjustWizardProps {
  store: Store;
  user: User;
  onSubmit: (
    requestId: string,
    itemId: string,
    locationId: string,
    actual: number,
  ) => Promise<void>;
  onClose: () => void;
}

type CountRow = PickerRow & { item: Item };

const STEP_IDS = ["location", "item", "count"] as const;

export function AdjustWizard({ store, onSubmit, onClose }: AdjustWizardProps) {
  const { locale, t, localizeDigits } = useI18n();
  const [step, setStep] = useState(0);
  const [location, setLocation] = useState("");
  const [item, setItem] = useState("");
  const [actual, setActual] = useState("");
  const [complete, setComplete] = useState(false);
  // Kept across "audit next item" and back-navigation, so the count keeps its place.
  const [picker, setPicker] = useState<ItemPickerState>({
    ...initialItemPickerState,
    sort: "stockFirst",
  });
  // Item ids counted in this session, per location.
  const [countedAt, setCountedAt] = useState<Record<string, string[]>>({});
  // One idempotency key per count, so retrying the same count replays instead
  // of applying a second adjustment.
  const countKey = useRef<MovementRequestKey | null>(null);
  const submitState = useSubmitState();

  const expected = item && location ? itemBalance(store, item, location) : 0;
  const hasActual = actual.trim() !== "";
  const numericActual = hasActual ? Number(actual) : 0;
  const validActual =
    hasActual && Number.isFinite(numericActual) && numericActual >= 0;
  const difference = hasActual ? numericActual - expected : 0;

  const dialogSteps = [
    { id: STEP_IDS[0], label: t("chooseLocation") },
    { id: STEP_IDS[1], label: t("chooseItem") },
    { id: STEP_IDS[2], label: t("actualCount") },
  ];
  const labels = {
    close: t("close"),
    back: t("back"),
    steps: t("wizardSteps"),
  };

  const rows = useMemo<CountRow[]>(
    () =>
      store.items.map((entry) => ({
        id: entry.id,
        name: entry.name,
        categoryId: entry.categoryId,
        balance: itemBalance(store, entry.id, location),
        counted: (countedAt[location] ?? []).includes(entry.id),
        item: entry,
      })),
    [store, location, countedAt],
  );
  const countedCount = rows.filter((row) => row.counted).length;
  const categories = categoryOptions(store, locale);

  const submit = async () => {
    const count = Number(actual);
    const key = requestKeyFor(
      countKey.current,
      stableSignature({ itemId: item, locationId: location, actual: count }),
    );
    countKey.current = key;
    const ok = await submitState.run(() =>
      onSubmit(key.id, item, location, count),
    );
    if (!ok) return;
    // The count is recorded; a later count of the same item must be a new
    // request, not a replay of this one. Failures keep the key for retrying.
    countKey.current = null;
    setCountedAt((current) => {
      const counted = current[location] ?? [];
      return counted.includes(item)
        ? current
        : { ...current, [location]: [...counted, item] };
    });
    setComplete(true);
  };

  if (complete)
    return (
      <ProgressiveDialog
        open
        onClose={onClose}
        title={t("adjust")}
        steps={dialogSteps}
        stepIndex={STEP_IDS.length - 1}
        progress="segments"
        primaryAction={{ label: t("returnHome"), onClick: onClose }}
        labels={labels}
      >
        <SuccessContent
          icon="adjust"
          title={t("adjustSuccess")}
          message={t("done")}
          action={
            <Button
              variant="secondary"
              onClick={() => {
                setItem("");
                setActual("");
                setStep(1);
                setComplete(false);
              }}
            >
              {t("auditNextItem")}
            </Button>
          }
        />
      </ProgressiveDialog>
    );

  const primaryAction =
    step === 2
      ? {
          label: t("submit"),
          onClick: submit,
          disabled: !validActual,
          pending: submitState.pending,
        }
      : {
          label: t("continue"),
          onClick: () => setStep(step + 1),
          disabled: step === 0 ? !location : !item,
        };

  return (
    <ProgressiveDialog
      open
      onClose={onClose}
      title={t("adjust")}
      steps={dialogSteps}
      stepIndex={step}
      progress="segments"
      onBack={() => setStep(step - 1)}
      primaryAction={primaryAction}
      error={submitState.error}
      errorAction={{
        label: t("retry"),
        onClick: submit,
        pending: submitState.pending,
      }}
      labels={labels}
    >
      {step === 0 && (
        <StepSection title={t("chooseLocation")}>
          <LocationSelector
            store={store}
            value={location}
            onChange={setLocation}
          />
        </StepSection>
      )}
      {step === 1 && (
        <StepSection
          title={t("chooseItem")}
          subtitle={localized(
            store.locations.find((entry) => entry.id === location)!,
            locale,
          )}
        >
          <div>
            <p className="text-sm font-semibold text-foreground">
              {t("countProgress")
                .replace("{counted}", localizeDigits(String(countedCount)))
                .replace("{total}", localizeDigits(String(rows.length)))}
            </p>
            <progress
              className="mt-2 h-2 w-full accent-primary"
              value={countedCount}
              max={rows.length || 1}
              aria-label={t("countStatus")}
            />
          </div>
          <ItemPicker
            id="adjust-items"
            rows={rows}
            state={picker}
            onChange={setPicker}
            sorts={["stockFirst", "nameAsc", "stockHigh"]}
            categories={categories}
            showStock
            showCount
            renderItem={(row) => (
              <ItemSelectCard
                item={row.item}
                store={store}
                source={location}
                selected={item === row.id}
                counted={row.counted}
                onClick={() => setItem(row.id)}
              />
            )}
          />
        </StepSection>
      )}
      {step === 2 && (
        <StepSection title={t("actualCount")}>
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
              className="h-10 text-sm rounded-lg border-border bg-card text-foreground font-semibold"
            />
            <div className="difference-row">
              <span>{t("difference")}</span>
              {!hasActual ? (
                <span className="text-muted-foreground">—</span>
              ) : difference === 0 ? (
                <strong className="text-success-ink">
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
          </div>
        </StepSection>
      )}
    </ProgressiveDialog>
  );
}

export default AdjustWizard;
