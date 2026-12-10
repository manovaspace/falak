"use client";

import { Button, DecimalInput, ProgressiveDialog } from "@manovaspace/ui";
import { FormField } from "@manovaspace/ui/experimental";
import { useMemo, useRef, useState } from "react";
import { useWatch } from "react-hook-form";
import { FormValidatedField } from "../../../components/forms";
import {
  StepSection,
  SuccessContent,
} from "../../../components/wizards/StepContent";
import {
  ItemSelectCard,
  LocationSelector,
  localized,
  useSubmitState,
} from "../../../components/wizards/WizardComponents";
import { useI18n } from "../../../lib/i18n";
import {
  categoryFilterOptions,
  type ItemPickerState,
  initialItemPickerState,
  itemPickerRequest,
} from "../../../lib/item-picker";
import {
  type MovementRequestKey,
  requestKeyFor,
  stableSignature,
} from "../../../lib/movements/request-key";
import type { Store, User } from "../../../lib/store";
import { formatNumber } from "../../../shared/format";
import { applyServerErrors, useZodForm } from "../../../shared/forms";
import {
  useBalanceAt,
  useCategories,
  useItem,
  useLocation,
} from "../api/lookups";
import { useWizardItemsPage } from "../api/wizard-queries";
import {
  ADJUST_WIZARD_SERVER_ERRORS,
  type AdjustWizardFormValues,
  adjustWizardFormDefaults,
  adjustWizardFormSchema,
} from "../model/adjust-wizard-form";
import { ItemPicker } from "./ItemPicker";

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

const STEP_IDS = ["location", "item", "count"] as const;

export function AdjustWizard({ store, onSubmit, onClose }: AdjustWizardProps) {
  const { locale, t, localizeDigits } = useI18n();
  const [step, setStep] = useState(0);
  const { form, submit: handleFormSubmit } = useZodForm(
    adjustWizardFormSchema,
    {
      defaultValues: adjustWizardFormDefaults(),
      reValidateMode: "onSubmit",
    },
  );
  const { location, item, actual } = useWatch({
    control: form.control,
  }) as AdjustWizardFormValues;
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

  const countedIds = countedAt[location] ?? [];
  // The chosen item's name and unit, and its current quantity at the location.
  const selectedItem = useItem(item);
  const selectedLocation = useLocation(location);
  const balance = useBalanceAt(item, location, step === 2);
  const expectedKnown = balance.status === "ready";
  const expected = balance.quantity;
  const hasActual = actual.trim() !== "";
  const numericActual = hasActual ? Number(actual) : 0;
  const validActual =
    hasActual && Number.isFinite(numericActual) && numericActual >= 0;
  const difference =
    hasActual && expectedKnown ? numericActual - expected : null;

  const dialogSteps = [
    { id: STEP_IDS[0], label: t("location") },
    { id: STEP_IDS[1], label: t("item") },
    { id: STEP_IDS[2], label: t("actualCount") },
  ];
  const labels = {
    close: t("close"),
    back: t("back"),
    steps: t("wizardSteps"),
  };

  // The item list is the server page for the picker state. The chosen location
  // is stock-only: every item stays listed, and each row carries its stock there.
  const items = useWizardItemsPage(
    itemPickerRequest(picker, {
      stockLocationId: location,
      canReadStock: store.balancesVisible,
      activeOnly: true,
    }),
    step === 1 && location !== "",
  );
  // The catalog total is the count the progress bar shows, whatever the filters.
  const catalog = useWizardItemsPage(
    itemPickerRequest(initialItemPickerState, {
      canReadStock: store.balancesVisible,
    }),
    step === 1,
  );
  const categories = useCategories(step === 1);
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

  const submit = handleFormSubmit(async (values) => {
    const count = Number(values.actual);
    const key = requestKeyFor(
      countKey.current,
      stableSignature({
        itemId: values.item,
        locationId: values.location,
        actual: count,
      }),
    );
    countKey.current = key;
    form.clearErrors("root");
    const ok = await submitState.run(async () => {
      try {
        await onSubmit(key.id, values.item, values.location, count);
      } catch (error) {
        applyServerErrors(form, error, ADJUST_WIZARD_SERVER_ERRORS);
        throw error;
      }
    });
    if (!ok) return;
    // The count is recorded; a later count of the same item must be a new
    // request, not a replay of this one. Failures keep the key for retrying.
    countKey.current = null;
    setCountedAt((current) => {
      const counted = current[values.location] ?? [];
      return counted.includes(values.item)
        ? current
        : { ...current, [values.location]: [...counted, values.item] };
    });
    setComplete(true);
  });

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
                form.setValue("item", "");
                form.setValue("actual", "");
                form.clearErrors();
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
          <FormField
            control={form.control}
            name="location"
            render={({ field }) => (
              <LocationSelector value={field.value} onChange={field.onChange} />
            )}
          />
        </StepSection>
      )}
      {step === 1 && (
        <StepSection
          title={t("chooseItem")}
          subtitle={
            selectedLocation.data
              ? localized(selectedLocation.data, locale)
              : undefined
          }
        >
          <div>
            <p className="text-sm font-semibold text-foreground">
              {t("countProgress")
                .replace("{counted}", localizeDigits(String(countedIds.length)))
                .replace("{total}", localizeDigits(String(catalog.total)))}
            </p>
            <progress
              className="mt-2 h-2 w-full accent-primary"
              value={countedIds.length}
              max={catalog.total || 1}
              aria-label={t("countStatus")}
            />
          </div>
          <FormField
            control={form.control}
            name="item"
            render={({ field }) => (
              <ItemPicker
                id="adjust-items"
                page={items}
                state={picker}
                onChange={setPicker}
                sorts={
                  store.balancesVisible
                    ? ["stockFirst", "nameAsc"]
                    : ["nameAsc"]
                }
                categories={categoryOptions}
                showStock={store.balancesVisible}
                renderItem={(entry) => (
                  <ItemSelectCard
                    item={entry}
                    categoryName={categoryNames.get(entry.categoryId) ?? ""}
                    selected={field.value === entry.id}
                    counted={countedIds.includes(entry.id)}
                    showStock={store.balancesVisible}
                    onClick={() => field.onChange(entry.id)}
                  />
                )}
              />
            )}
          />
        </StepSection>
      )}
      {step === 2 && (
        <StepSection title={t("actualCount")}>
          <form
            noValidate
            onSubmit={(event) => {
              event.preventDefault();
              void submit(event);
            }}
          >
            <div className="max-w-lg rounded-xl border border-border bg-card p-5 shadow-sm">
              <div className="mb-5 flex items-center justify-between">
                <span className="text-xs text-muted-foreground">
                  {t("expected")}
                </span>
                <strong>
                  {expectedKnown ? formatNumber(expected, locale) : "—"}{" "}
                  {selectedItem.data && t(selectedItem.data.unit)}
                </strong>
              </div>
              <FormValidatedField
                control={form.control}
                name="actual"
                htmlFor="adjust-actual-count"
              >
                {(field) => (
                  <DecimalInput
                    ref={field.ref}
                    id="adjust-actual-count"
                    value={field.value}
                    onValueChange={field.onChange}
                    onBlur={field.onBlur}
                    unitLabel={
                      selectedItem.data ? t(selectedItem.data.unit) : undefined
                    }
                    locale={locale === "fa" ? "fa-IR" : "en-US"}
                    placeholder={localizeDigits("0")}
                    className="h-10 text-sm rounded-lg border-border bg-card text-foreground font-semibold"
                  />
                )}
              </FormValidatedField>
              <div className="mt-5 flex items-center justify-between border-t border-border pt-4">
                <span className="text-xs text-muted-foreground">
                  {t("difference")}
                </span>
                {difference === null ? (
                  <span className="text-xs text-muted-foreground">—</span>
                ) : difference === 0 ? (
                  <strong className="text-success-ink">
                    0 ({t("balancedCount")})
                  </strong>
                ) : difference < 0 ? (
                  <strong className="text-destructive">
                    {formatNumber(difference, locale)} ({t("shortage")})
                  </strong>
                ) : (
                  <strong className="text-primary">
                    +{formatNumber(difference, locale)} ({t("surplus")})
                  </strong>
                )}
              </div>
            </div>
          </form>
        </StepSection>
      )}
    </ProgressiveDialog>
  );
}

export default AdjustWizard;
