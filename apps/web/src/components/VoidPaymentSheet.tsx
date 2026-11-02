"use client";

import { Button, FieldMessage, Label } from "@manovaspace/ui";
import { useState } from "react";
import { apiErrorKind } from "../lib/errors";
import { useI18n } from "../lib/i18n";
import { formatReceiptDate } from "../lib/receipt-payments";
import type { ReceiptPayment } from "../lib/store";
import { LoadingSpinner } from "./loading/LoadingSpinner";
import { PriceValue } from "./PriceValue";
import ResponsiveSheet from "./Sheet";

export type VoidPaymentSheetProps = {
  payment: ReceiptPayment;
  onClose: () => void;
  /** Voids the payment with the given reason; a rejection shows inline. */
  onSubmit: (reason: string) => Promise<void>;
};

const MIN_REASON_LENGTH = 3;

const voidErrorKeys = {
  conflict: "voidConflict",
  invalid: "voidInvalid",
  failed: "voidFailed",
} as const;

/** Confirmation form for voiding one ledger entry; the reason is required. */
export function VoidPaymentSheet({
  payment,
  onClose,
  onSubmit,
}: VoidPaymentSheetProps) {
  const { locale, t } = useI18n();
  const [reason, setReason] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);

  const trimmed = reason.trim();
  const valid = trimmed.length >= MIN_REASON_LENGTH;
  const canSubmit = valid && !pending;

  async function handleSubmit() {
    if (!canSubmit) return;
    setPending(true);
    setError(null);
    try {
      await onSubmit(trimmed);
      onClose();
    } catch (failure) {
      setError(t(voidErrorKeys[apiErrorKind(failure)]));
    } finally {
      setPending(false);
    }
  }

  return (
    <ResponsiveSheet
      variant="modal"
      title={t("voidPaymentTitle")}
      subtitle={t("voidPaymentSubtitle")}
      onClose={onClose}
    >
      <div className="flex flex-col gap-4">
        <div className="flex items-center justify-between gap-3 rounded-lg border border-border bg-muted/30 p-2.5">
          <span className="text-[11px] text-muted-foreground tabular-nums">
            {formatReceiptDate(payment.paidAt, locale)}
          </span>
          <span className="text-sm font-bold tabular-nums text-foreground">
            <PriceValue amount={payment.amount} locale={locale} />{" "}
            <span className="text-[10px] font-normal text-muted-foreground">
              {t("toman")}
            </span>
          </span>
        </div>

        <div className="flex flex-col gap-1.5">
          <Label htmlFor="void-payment-reason">
            {t("voidReason")}
            <span className="ms-1 text-destructive">*</span>
          </Label>
          <textarea
            id="void-payment-reason"
            rows={3}
            value={reason}
            onChange={(event) => {
              setReason(event.target.value);
              setError(null);
            }}
            placeholder={t("voidReasonPlaceholder")}
            aria-invalid={!valid && reason !== "" ? true : undefined}
            aria-required="true"
            aria-describedby="void-payment-reason-hint"
            className="w-full p-2.5 text-xs sm:text-sm rounded-lg border border-border bg-card text-foreground placeholder:text-muted-foreground focus:outline-none focus:border-primary resize-none"
          />
          <p
            id="void-payment-reason-hint"
            className="m-0 text-[11px] text-muted-foreground"
          >
            {t("voidReasonTooShort")}
          </p>
        </div>

        {error && <FieldMessage variant="error">{error}</FieldMessage>}
      </div>

      <div className="mt-4 flex items-center justify-end gap-2 border-t border-border pt-3">
        <Button type="button" variant="secondary" onClick={onClose}>
          {t("cancel")}
        </Button>
        <Button
          type="button"
          disabled={!canSubmit}
          aria-busy={pending || undefined}
          onClick={handleSubmit}
          className="bg-destructive text-white hover:bg-destructive-hover"
        >
          {pending && <LoadingSpinner size="sm" tone="inverse" />}
          <span>{t("voidPayment")}</span>
        </Button>
      </div>
    </ResponsiveSheet>
  );
}
