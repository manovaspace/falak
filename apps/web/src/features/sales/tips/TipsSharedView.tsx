"use client";

import type {
  TipBalances,
  TipPayout,
  TipSplitPreview,
} from "@falak/core/api/generated";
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
import { useMemo, useRef, useState } from "react";
import { PriceValue } from "../../../components/PriceValue";
import { SheetFooterSlot } from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import { minorUnitsToToman } from "../../../lib/payment-rules";
import { currentJalaliPeriodKey } from "../../../lib/people/jalali-period";
import { usePartyLookup } from "../../finance";
import { useCreateTipPayout, usePreviewTipSplit } from "../api/tips";
import { tipsErrorMessageKey, tipsPeriodOptions } from "./tips-helpers";

type TipBalancePerson = TipBalances["persons"][number];
export type TipRecipientOption = { id: string; name: string };

/**
 * In-sheet view to split the shared tip pool equally or by logged work hours.
 * Loads active parties via `GET /api/v1/parties/lookup` and merges with any
 * balance persons so shared-only sites can still pay out.
 */
export function TipsSharedView({
  siteId,
  sharedMinor,
  persons,
  onCancel,
  onSuccess,
}: {
  siteId: string;
  sharedMinor: number;
  persons: TipBalancePerson[];
  onCancel: () => void;
  onSuccess: (payout: TipPayout, names: Map<string, string>) => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const payout = useCreateTipPayout();
  const previewMutation = usePreviewTipSplit();
  const idempotencyKey = useRef("");
  const partyLookup = usePartyLookup({ limit: 100 });

  const recipients = useMemo<TipRecipientOption[]>(() => {
    const byId = new Map<string, string>();
    for (const p of partyLookup.parties) {
      if (!p.isActive) continue;
      byId.set(p.id, p.displayName.trim() || t("tipsNoNameFallback"));
    }
    for (const p of persons) {
      if (!byId.has(p.party_id)) {
        byId.set(
          p.party_id,
          (p.party_name ?? "").trim() || t("tipsNoNameFallback"),
        );
      }
    }
    return Array.from(byId.entries()).map(([id, name]) => ({ id, name }));
  }, [partyLookup.parties, persons, t]);

  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const [splitMode, setSplitMode] = useState<"equal" | "hours">("equal");
  const [period, setPeriod] = useState(() => currentJalaliPeriodKey());
  const [preview, setPreview] = useState<TipSplitPreview | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const resetAttempt = () => {
    idempotencyKey.current = "";
    setPreview(null);
    setErrorMsg(null);
  };

  const periodOptions = useMemo(
    () => tipsPeriodOptions(currentJalaliPeriodKey(), 24),
    [],
  );

  const nameById = useMemo(
    () => new Map(recipients.map((r) => [r.id, r.name])),
    [recipients],
  );

  const toggleRecipient = (id: string) => {
    resetAttempt();
    setSelectedIds((prev) =>
      prev.includes(id) ? prev.filter((item) => item !== id) : [...prev, id],
    );
  };

  const handlePreview = async () => {
    if (
      !siteId ||
      selectedIds.length === 0 ||
      sharedMinor <= 0 ||
      previewMutation.isPending ||
      payout.isPending
    ) {
      return;
    }
    setErrorMsg(null);
    try {
      const res = await previewMutation.mutateAsync({
        site_id: siteId,
        total_minor: sharedMinor,
        split_mode: splitMode,
        ...(splitMode === "hours" ? { period } : {}),
        recipient_party_ids: selectedIds,
      });
      setPreview(res);
    } catch (err) {
      setPreview(null);
      setErrorMsg(t(tipsErrorMessageKey(err)));
    }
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
      onSuccess(res, nameById);
    } catch (err) {
      setErrorMsg(t(tipsErrorMessageKey(err)));
    }
  };

  return (
    <div className="flex flex-col gap-4">
      <div className="flex items-center justify-between rounded-lg border border-border p-3 text-sm">
        <span className="text-muted-foreground">{t("tipsShared")}</span>
        <span className="inline-flex items-baseline gap-1">
          <PriceValue
            amount={minorUnitsToToman(String(sharedMinor))}
            locale={locale}
          />
          <span className="text-xs text-muted-foreground">{t("toman")}</span>
        </span>
      </div>

      {errorMsg && (
        <Alert variant="destructive">
          <AlertDescription>{errorMsg}</AlertDescription>
        </Alert>
      )}

      <div className="flex flex-col gap-2">
        <div className="text-sm font-medium">{t("tipsRecipients")}</div>
        {partyLookup.isPending && recipients.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            {t("tipsRecipientsLoading")}
          </p>
        ) : recipients.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            {t("tipsRecipientsEmpty")}
          </p>
        ) : (
          <div className="flex flex-col gap-2 rounded-lg border border-border p-3">
            {recipients.map((person) => {
              const checked = selectedIds.includes(person.id);
              const checkboxId = `tips-recipient-${person.id}`;
              return (
                <label
                  key={person.id}
                  htmlFor={checkboxId}
                  className="flex min-h-11 cursor-pointer items-center gap-2 text-sm"
                >
                  <Checkbox
                    id={checkboxId}
                    checked={checked}
                    onCheckedChange={() => toggleRecipient(person.id)}
                  />
                  <span>{person.name}</span>
                </label>
              );
            })}
          </div>
        )}
      </div>

      <Field label={t("tipsSplit")}>
        <SegmentedControl
          aria-label={t("tipsSplit")}
          value={splitMode}
          onChange={(v) => {
            resetAttempt();
            setSplitMode(v === "hours" ? "hours" : "equal");
          }}
          options={[
            { value: "equal", label: t("tipsSplitEqual") },
            { value: "hours", label: t("tipsSplitHours") },
          ]}
        />
      </Field>

      {splitMode === "hours" && (
        <>
          <Field label={t("tipsPeriod")} htmlFor="tips-hours-period">
            <Select
              value={period}
              onValueChange={(v) => {
                resetAttempt();
                setPeriod(v);
              }}
            >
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

      {preview && (
        <div className="flex flex-col gap-2">
          <div className="text-sm font-medium">{t("tipsPreviewTitle")}</div>
          <ul className="divide-y divide-border rounded-lg border border-border">
            {preview.allocations.map((line) => (
              <li
                key={line.recipient_party_id}
                className="flex items-center justify-between px-3 py-2 text-sm"
              >
                <span className="flex flex-col gap-0.5">
                  <span>
                    {(line.party_name ?? "").trim() ||
                      nameById.get(line.recipient_party_id) ||
                      t("tipsNoNameFallback")}
                  </span>
                  {typeof line.minutes === "number" && (
                    <span className="text-xs text-muted-foreground">
                      {localizeDigits(
                        t("tipsPreviewMinutes").replace(
                          "{m}",
                          String(line.minutes),
                        ),
                      )}
                    </span>
                  )}
                </span>
                <span className="inline-flex items-baseline gap-1">
                  <PriceValue
                    amount={minorUnitsToToman(String(line.amount_minor))}
                    locale={locale}
                  />
                  <span className="text-xs text-muted-foreground">
                    {t("toman")}
                  </span>
                </span>
              </li>
            ))}
          </ul>
        </div>
      )}

      <SheetFooterSlot>
        <Button
          type="button"
          size="touch"
          variant="outline"
          disabled={payout.isPending}
          onClick={onCancel}
        >
          {t("cancel")}
        </Button>
        <Button
          type="button"
          size="touch"
          variant="outline"
          disabled={
            previewMutation.isPending ||
            payout.isPending ||
            selectedIds.length === 0 ||
            sharedMinor <= 0
          }
          onClick={() => void handlePreview()}
        >
          {t("tipsPreview")}
        </Button>
        <Button
          type="button"
          size="touch"
          disabled={
            payout.isPending || selectedIds.length === 0 || sharedMinor <= 0
          }
          onClick={() => void handleSubmit()}
        >
          {t("tipsSubmit")}
        </Button>
      </SheetFooterSlot>
    </div>
  );
}
