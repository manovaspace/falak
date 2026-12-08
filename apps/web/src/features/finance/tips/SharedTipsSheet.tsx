"use client";

import type { TipBalances, TipPayout } from "@falak/core/api/generated";

type TipBalancePerson = TipBalances["persons"][number];

import {
  Alert,
  AlertDescription,
  Button,
  Checkbox,
  Field,
  SegmentedControl,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useEffect, useMemo, useRef, useState } from "react";
import { PriceValue } from "../../../components/PriceValue";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import { minorUnitsToToman } from "../../../lib/payment-rules";
import { currentJalaliPeriodKey } from "../../../lib/people/jalali-period";
import { useCreateTipPayout } from "../api/tips";
import { tipsErrorMessageKey, tipsPeriodOptions } from "./model/tips-helpers";

/** Sheet to split the shared tip pool equally or by logged work hours. */
export function SharedTipsSheet({
  open,
  onClose,
  siteId,
  sharedMinor,
  persons,
}: {
  open: boolean;
  onClose: () => void;
  siteId: string;
  sharedMinor: number;
  persons: TipBalancePerson[];
}) {
  if (!open) return null;
  return (
    <SharedTipsBody
      onClose={onClose}
      siteId={siteId}
      sharedMinor={sharedMinor}
      persons={persons}
    />
  );
}

function SharedTipsBody({
  onClose,
  siteId,
  sharedMinor,
  persons,
}: {
  onClose: () => void;
  siteId: string;
  sharedMinor: number;
  persons: TipBalancePerson[];
}) {
  const { locale, t, localizeDigits } = useI18n();
  const payout = useCreateTipPayout();
  const idempotencyKey = useRef("");

  const [selectedIds, setSelectedIds] = useState<string[]>(() =>
    persons.map((p) => p.party_id),
  );
  const [splitMode, setSplitMode] = useState<"equal" | "hours">("equal");
  const [period, setPeriod] = useState(() => currentJalaliPeriodKey());
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [result, setResult] = useState<TipPayout | null>(null);

  useEffect(() => {
    idempotencyKey.current = "";
    setErrorMsg(null);
  }, [siteId, splitMode, period, selectedIds]);

  const periodOptions = useMemo(
    () => tipsPeriodOptions(currentJalaliPeriodKey(), 24),
    [],
  );

  const nameById = useMemo(
    () =>
      new Map(
        persons.map((p) => [
          p.party_id,
          (p.party_name ?? "").trim() || t("tipsNoNameFallback"),
        ]),
      ),
    [persons, t],
  );

  const toggleRecipient = (id: string) => {
    setSelectedIds((prev) =>
      prev.includes(id) ? prev.filter((item) => item !== id) : [...prev, id],
    );
  };

  const handleSubmit = async () => {
    if (!siteId || selectedIds.length === 0 || payout.isPending) return;
    if (!idempotencyKey.current) idempotencyKey.current = crypto.randomUUID();
    setErrorMsg(null);
    try {
      const res = await payout.mutateAsync({
        site_id: siteId,
        pool: "shared",
        recipient_party_ids: selectedIds,
        split_mode: splitMode,
        ...(splitMode === "hours" ? { period } : {}),
        idempotency_key: idempotencyKey.current,
      });
      idempotencyKey.current = "";
      setResult(res);
    } catch (err) {
      setErrorMsg(t(tipsErrorMessageKey(err)));
    }
  };

  return (
    <ResponsiveSheet open onClose={onClose} title={t("tipsPayShared")}>
      <div className="flex flex-col gap-4">
        <div className="flex items-center justify-between rounded-lg border border-border p-3 text-sm">
          <span className="text-muted-foreground">{t("tipsShared")}</span>
          <PriceValue
            amount={minorUnitsToToman(String(sharedMinor))}
            locale={locale}
          />
        </div>

        {errorMsg && (
          <Alert variant="destructive">
            <AlertDescription>{errorMsg}</AlertDescription>
          </Alert>
        )}

        {result ? (
          <div className="flex flex-col gap-3">
            <Alert>
              <AlertDescription>{t("tipsResultTitle")}</AlertDescription>
            </Alert>
            <ul className="divide-y divide-border rounded-lg border border-border">
              {result.lines.map((line) => (
                <li
                  key={line.recipient_party_id}
                  className="flex items-center justify-between px-3 py-2 text-sm"
                >
                  <span>
                    {nameById.get(line.recipient_party_id) ??
                      t("tipsNoNameFallback")}
                  </span>
                  <PriceValue
                    amount={minorUnitsToToman(String(line.amount_minor))}
                    locale={locale}
                  />
                </li>
              ))}
            </ul>
            <div className="flex justify-end">
              <Button type="button" size="touch" onClick={onClose}>
                {t("close")}
              </Button>
            </div>
          </div>
        ) : (
          <>
            <div className="flex flex-col gap-2">
              <div className="text-sm font-medium">{t("tipsRecipients")}</div>
              <div className="flex flex-col gap-2 rounded-lg border border-border p-3">
                {persons.map((person) => {
                  const checked = selectedIds.includes(person.party_id);
                  const label =
                    (person.party_name ?? "").trim() || t("tipsNoNameFallback");
                  const checkboxId = `tips-recipient-${person.party_id}`;
                  return (
                    <label
                      key={person.party_id}
                      htmlFor={checkboxId}
                      className="flex min-h-11 cursor-pointer items-center gap-2 text-sm"
                    >
                      <Checkbox
                        id={checkboxId}
                        checked={checked}
                        onCheckedChange={() => toggleRecipient(person.party_id)}
                      />
                      <span>{label}</span>
                    </label>
                  );
                })}
              </div>
            </div>

            <Field label={t("tipsSplit")}>
              <SegmentedControl
                aria-label={t("tipsSplit")}
                value={splitMode}
                onChange={(v) =>
                  setSplitMode(v === "hours" ? "hours" : "equal")
                }
                options={[
                  { value: "equal", label: t("tipsSplitEqual") },
                  { value: "hours", label: t("tipsSplitHours") },
                ]}
              />
            </Field>

            {splitMode === "hours" && (
              <>
                <Field label={t("tipsPeriod")} htmlFor="tips-hours-period">
                  <Select value={period} onValueChange={setPeriod}>
                    <SelectTrigger id="tips-hours-period">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {periodOptions.map((opt) => (
                        <SelectItem key={opt.value} value={opt.value}>
                          {localizeDigits(`${t(opt.monthKey)} ${opt.year}`)}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </Field>
                <Alert>
                  <AlertDescription>{t("tipsHoursHint")}</AlertDescription>
                </Alert>
              </>
            )}

            <div className="flex items-center justify-end gap-2 border-t border-border pt-3">
              <Button
                type="button"
                size="touch"
                variant="outline"
                disabled={payout.isPending}
                onClick={onClose}
              >
                {t("cancel")}
              </Button>
              <Button
                type="button"
                size="touch"
                disabled={
                  payout.isPending ||
                  selectedIds.length === 0 ||
                  sharedMinor <= 0
                }
                onClick={() => void handleSubmit()}
              >
                {t("tipsSubmit")}
              </Button>
            </div>
          </>
        )}
      </div>
    </ResponsiveSheet>
  );
}
