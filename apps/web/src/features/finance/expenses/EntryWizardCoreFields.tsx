"use client";

import { Field } from "@manovaspace/ui";
import { PickerTrigger } from "@manovaspace/ui/experimental";
import Icon from "../../../components/Icon";
import { OptionalWheelDatePicker } from "../../../components/OptionalWheelDatePicker";
import type { EntryCoreFieldVisibility } from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";

export function EntryWizardCoreFields({
  vis,
  personLabel,
  personRequired,
  onOpenPersonPicker,
  periodFrom,
  periodTo,
  onPeriodFromChange,
  onPeriodToChange,
  periodError,
}: {
  vis: EntryCoreFieldVisibility;
  personLabel?: string;
  personRequired: boolean;
  onOpenPersonPicker: () => void;
  periodFrom: string;
  periodTo: string;
  onPeriodFromChange: (day: string) => void;
  onPeriodToChange: (day: string) => void;
  periodError?: string;
}) {
  const { t } = useI18n();
  return (
    <>
      {vis.person !== "hidden" && (
        <Field
          label={t("entryPersonLabel")}
          htmlFor="wizard-entry-person"
          required={personRequired}
        >
          <PickerTrigger
            id="wizard-entry-person"
            size="touch"
            icon={<Icon name="user" className="size-3" />}
            label={personLabel}
            placeholder={t("selectPerson")}
            changeLabel={t("change")}
            aria-required={personRequired || undefined}
            onClick={onOpenPersonPicker}
          />
        </Field>
      )}
      {vis.period !== "hidden" && (
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
          <Field
            label={t("entryPeriodFrom")}
            required={vis.period === "required"}
            error={periodError}
          >
            <OptionalWheelDatePicker
              placeholder={t("entryPeriodFrom")}
              value={periodFrom}
              onChange={onPeriodFromChange}
            />
          </Field>
          <Field label={t("entryPeriodTo")}>
            <OptionalWheelDatePicker
              placeholder={t("entryPeriodTo")}
              value={periodTo}
              onChange={onPeriodToChange}
            />
          </Field>
        </div>
      )}
    </>
  );
}
