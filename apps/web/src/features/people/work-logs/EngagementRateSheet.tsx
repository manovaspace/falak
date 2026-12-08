"use client";

import {
  Alert,
  AlertDescription,
  Button,
  EmptyState,
  Field,
  Input,
} from "@manovaspace/ui";
import { WheelDatePicker } from "@manovaspace/ui/experimental";
import { useState } from "react";
import { PriceValue } from "../../../components/PriceValue";
import ResponsiveSheet from "../../../components/Sheet";
import { ToneBadge } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import { minorUnitsToToman } from "../../../lib/payment-rules";
import { currentJalaliMonthRange } from "../../../lib/people/jalali-period";
import { useCan } from "../../../shared/capabilities";
import { apiErrorMessageKey } from "../../../shared/errors";
import { useEngagementRates, useRecordEngagementRate } from "../api/work-logs";
import {
  parseWholeTomanToMinorUnits,
  workLogErrorKey,
} from "./model/work-log-helpers";

/** Owner-only sheet (`people.manage` & `people.payroll.read`) to view rate history and set a new rate. */
export function EngagementRateSheet({
  open,
  onClose,
  engagementId,
  engagementType,
}: {
  open: boolean;
  onClose: () => void;
  engagementId: string;
  engagementType: "hourly" | "daily" | string;
}) {
  if (!open) return null;
  return (
    <EngagementRateBody
      onClose={onClose}
      engagementId={engagementId}
      engagementType={engagementType}
    />
  );
}

function EngagementRateBody({
  onClose,
  engagementId,
  engagementType,
}: {
  onClose: () => void;
  engagementId: string;
  engagementType: string;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const can = useCan();
  const canSetRate = can("people.manage") && can("people.payroll.read");
  const isHourlyOrDaily =
    engagementType === "hourly" || engagementType === "daily";

  const ratesQuery = useEngagementRates(
    engagementId,
    canSetRate && isHourlyOrDaily,
  );
  const recordRate = useRecordEngagementRate(engagementId);

  const [rateToman, setRateToman] = useState("");
  const [effectiveFrom, setEffectiveFrom] = useState(
    () => currentJalaliMonthRange().from,
  );
  const [fieldError, setFieldError] = useState<string | null>(null);
  const [submitError, setSubmitError] = useState<string | null>(null);

  if (!canSetRate) {
    return (
      <ResponsiveSheet open onClose={onClose} title={t("workLogSetRate")}>
        <EmptyState title={t("peopleStaffDenied")} />
      </ResponsiveSheet>
    );
  }

  if (!isHourlyOrDaily) {
    return (
      <ResponsiveSheet open onClose={onClose} title={t("workLogSetRate")}>
        <EmptyState title={t("workLogRateNotHourlyOrDaily")} />
      </ResponsiveSheet>
    );
  }

  const handleSave = async () => {
    setFieldError(null);
    setSubmitError(null);
    const minorUnits = parseWholeTomanToMinorUnits(rateToman);
    if (minorUnits === null) {
      setFieldError(t("workLogRateInvalid"));
      return;
    }
    try {
      await recordRate.mutateAsync({
        engagement_id: engagementId,
        effective_from: effectiveFrom,
        rate_minor_units: minorUnits,
      });
      setRateToman("");
    } catch (err) {
      const key = workLogErrorKey(err);
      setSubmitError(key ? t(key) : t(apiErrorMessageKey(err)));
    }
  };

  const unitLabel =
    engagementType === "hourly"
      ? t("workLogRateUnitHour")
      : t("workLogRateUnitShift");

  const inEffect = ratesQuery.data?.rate_in_effect;
  const history = ratesQuery.data?.history ?? [];

  return (
    <ResponsiveSheet open onClose={onClose} title={t("workLogSetRate")}>
      <div className="flex flex-col gap-4">
        <div className="flex items-center gap-2">
          <ToneBadge tone="neutral">
            {engagementType === "hourly"
              ? t("workLogHourly")
              : t("workLogDaily")}
          </ToneBadge>
        </div>

        {submitError && (
          <Alert variant="destructive">
            <AlertDescription>{submitError}</AlertDescription>
          </Alert>
        )}

        <Field
          label={unitLabel}
          htmlFor="rate-toman-input"
          error={fieldError ?? undefined}
        >
          <Input
            id="rate-toman-input"
            size="touch"
            inputMode="decimal"
            value={rateToman}
            onChange={(e) => setRateToman(e.target.value)}
          />
        </Field>

        <Field label={t("workLogRateEffective")} htmlFor="rate-effective-from">
          <WheelDatePicker
            value={effectiveFrom}
            onValueChange={setEffectiveFrom}
            locale={locale === "fa" ? "fa" : undefined}
            className="w-full"
          />
        </Field>

        <Alert>
          <AlertDescription>{t("workLogRateNote")}</AlertDescription>
        </Alert>

        <div className="flex items-center justify-end gap-2 border-t border-border pt-3">
          <Button
            type="button"
            size="touch"
            variant="outline"
            disabled={recordRate.isPending}
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            size="touch"
            disabled={recordRate.isPending}
            onClick={() => void handleSave()}
          >
            {t("workLogSaveRate")}
          </Button>
        </div>

        <div className="flex flex-col gap-2 border-t border-border pt-3">
          {inEffect && (
            <div className="flex items-center justify-between text-sm">
              <span className="text-muted-foreground">
                {t("workLogRateInEffect")}
              </span>
              <PriceValue
                amount={minorUnitsToToman(inEffect.rate_minor_units)}
                locale={locale}
              />
            </div>
          )}
          <div className="text-xs font-medium text-muted-foreground">
            {t("workLogRateHistory")}
          </div>
          {history.length === 0 ? (
            <p className="text-xs text-muted-foreground">
              {t("workLogRateNoHistory")}
            </p>
          ) : (
            <ul className="divide-y divide-border rounded-lg border border-border">
              {history.map((item) => (
                <li
                  key={item.effective_from}
                  className="flex items-center justify-between px-3 py-2 text-xs"
                >
                  <span>{localizeDigits(item.effective_from)}</span>
                  <PriceValue
                    amount={minorUnitsToToman(item.rate_minor_units)}
                    locale={locale}
                  />
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </ResponsiveSheet>
  );
}
