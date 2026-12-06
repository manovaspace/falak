"use client";

import type { Valuation } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Badge,
  Button,
  Field,
  Input,
} from "@manovaspace/ui";
import { useState } from "react";
import Icon from "../../../components/Icon";
import { useOverrideEntryValuation } from "../../../lib/data/expenses";
import { validateRateOverrideInput } from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";
import { apiErrorMessageKey } from "../../../shared/errors";
import { formatDateTime } from "../../../shared/format-date";

function unitLabelKey(unit: string) {
  if (unit === "USD") return "valuationUsd" as const;
  if (unit === "GOLD_18K_GRAM") return "valuationGold18k" as const;
  return null;
}

function formatEquivalent(
  unit: string,
  amount: string | null | undefined,
  localizeDigits: (s: string) => string,
  locale: "fa" | "en",
  t: (key: "valuationUsdUnit" | "valuationGramUnit") => string,
): string {
  if (!amount) return "—";
  const num = Number(amount);
  const formatted = Number.isFinite(num)
    ? new Intl.NumberFormat(locale === "fa" ? "fa-IR" : "en-US", {
        maximumFractionDigits: unit === "USD" ? 2 : 4,
      }).format(num)
    : localizeDigits(amount);
  if (unit === "USD") {
    return locale === "fa"
      ? `${formatted} ${t("valuationUsdUnit")}`
      : `${t("valuationUsdUnit")}${formatted}`;
  }
  if (unit === "GOLD_18K_GRAM") {
    return `${formatted} ${t("valuationGramUnit")}`;
  }
  return `${formatted} ${unit}`;
}

export function EntryValuationsSection({
  entryId,
  valuations,
  canOverride,
}: {
  entryId: string;
  valuations: readonly Valuation[];
  canOverride: boolean;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const override = useOverrideEntryValuation();
  const [editingUnit, setEditingUnit] = useState<string | null>(null);
  const [rateInput, setRateInput] = useState("");
  const [reason, setReason] = useState("");
  const [savedUnit, setSavedUnit] = useState<string | null>(null);
  const [submitError, setSubmitError] = useState<string | null>(null);

  if (valuations.length === 0) return null;

  async function submitOverride(unit: string) {
    const errors = validateRateOverrideInput({ rateInIrr: rateInput, reason });
    if (errors.rateInIrr || errors.reason) {
      setSubmitError(t(errors.rateInIrr ?? errors.reason ?? "errorGeneric"));
      return;
    }
    setSubmitError(null);
    try {
      await override.mutateAsync({
        entryId,
        unit,
        body: { rate_in_irr: rateInput.trim(), reason: reason.trim() },
      });
      setEditingUnit(null);
      setRateInput("");
      setReason("");
      setSavedUnit(unit);
    } catch (failure) {
      setSubmitError(t(apiErrorMessageKey(failure)));
    }
  }

  return (
    <section className="space-y-2">
      <h3 className="m-0 text-xs font-semibold text-muted-foreground">
        {t("valuationsTitle")}
      </h3>
      {savedUnit && (
        <p role="status" className="m-0 text-xs font-medium text-success-ink">
          <span className="inline-flex items-center gap-1">
            <Icon name="check" className="size-3.5" />
            {t("valuationSavedNotice")}
          </span>
        </p>
      )}
      <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
        {valuations.map((val) => {
          const key = unitLabelKey(val.unit);
          const label = key ? t(key) : val.unit;
          const isEditing = editingUnit === val.unit;
          return (
            <div
              key={val.unit}
              className="rounded-xl border border-border bg-muted/30 p-3 space-y-2"
            >
              <div className="flex items-start justify-between gap-2">
                <div className="min-w-0 space-y-0.5">
                  <div className="flex flex-wrap items-center gap-1.5">
                    <span className="text-xs font-medium text-muted-foreground">
                      {label}
                    </span>
                    {val.is_stale && (
                      <Badge variant="outline">
                        {t("valuationStaleBadge")}
                      </Badge>
                    )}
                    {val.is_manual_override && (
                      <Badge variant="secondary">
                        {t("valuationOverrideBadge")}
                      </Badge>
                    )}
                  </div>
                  <p className="m-0 text-sm font-bold text-foreground tabular-nums">
                    {val.missing
                      ? t("valuationMissing")
                      : formatEquivalent(
                          val.unit,
                          val.equivalent_amount,
                          localizeDigits,
                          locale,
                          t,
                        )}
                  </p>
                </div>
                {canOverride && !isEditing && (
                  <Button
                    type="button"
                    variant="ghost"
                    size="touch"
                    onClick={() => {
                      setEditingUnit(val.unit);
                      setRateInput(val.rate_in_irr ?? "");
                      setReason("");
                      setSubmitError(null);
                    }}
                  >
                    {t("valuationOverrideAction")}
                  </Button>
                )}
              </div>

              {!val.missing && (
                <div className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-muted-foreground tabular-nums">
                  {val.rate_in_irr && (
                    <span>
                      {t("valuationRateLabel")}:{" "}
                      {localizeDigits(
                        new Intl.NumberFormat(
                          locale === "fa" ? "fa-IR" : "en-US",
                        ).format(Math.round(Number(val.rate_in_irr) / 10)),
                      )}{" "}
                      {t("toman")}
                    </span>
                  )}
                  {val.source && (
                    <span>
                      · {t("valuationSourceLabel")}:{" "}
                      {val.is_manual_override
                        ? t("valuationSourceManual")
                        : val.source}
                    </span>
                  )}
                  {val.quoted_at && (
                    <span>· {formatDateTime(val.quoted_at, locale)}</span>
                  )}
                </div>
              )}

              {isEditing && (
                <div className="space-y-2 border-t border-border pt-2">
                  {submitError && (
                    <Alert variant="destructive" role="alert">
                      <AlertDescription>{submitError}</AlertDescription>
                    </Alert>
                  )}
                  <Field
                    label={t("valuationRateInputLabel")}
                    htmlFor={`val-rate-${val.unit}`}
                  >
                    <Input
                      id={`val-rate-${val.unit}`}
                      dir="ltr"
                      size="touch"
                      inputMode="decimal"
                      value={rateInput}
                      onChange={(e) => setRateInput(e.target.value)}
                    />
                  </Field>
                  <Field
                    label={t("valuationReasonLabel")}
                    htmlFor={`val-reason-${val.unit}`}
                  >
                    <Input
                      id={`val-reason-${val.unit}`}
                      size="touch"
                      value={reason}
                      onChange={(e) => setReason(e.target.value)}
                    />
                  </Field>
                  <div className="flex items-center justify-end gap-2">
                    <Button
                      type="button"
                      variant="secondary"
                      size="touch"
                      disabled={override.isPending}
                      onClick={() => setEditingUnit(null)}
                    >
                      {t("cancel")}
                    </Button>
                    <Button
                      type="button"
                      size="touch"
                      disabled={override.isPending}
                      onClick={() => void submitOverride(val.unit)}
                    >
                      {t("save")}
                    </Button>
                  </div>
                </div>
              )}
            </div>
          );
        })}
      </div>
    </section>
  );
}
