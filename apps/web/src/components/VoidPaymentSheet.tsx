"use client";

import { Button, FieldMessage, Label } from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import { useCallback, useReducer, useRef, useState } from "react";
import { apiErrorKind } from "../lib/errors";
import { formatExpenseDate } from "../lib/expense-payments";
import { useI18n } from "../lib/i18n";
import type { ExpensePayment } from "../lib/store";
import {
  canClose,
  canSubmit as canSubmitPhase,
  reduceSubmit,
  type SubmitEvent,
  type SubmitPhase,
} from "../lib/submit-phase";
import { LoadingSpinner } from "./loading/LoadingSpinner";
import { PriceValue } from "./PriceValue";
import ResponsiveSheet from "./Sheet";

export type VoidPaymentSheetProps = {
  payment: ExpensePayment;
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

const IDLE_PHASE: SubmitPhase = { kind: "idle" };

/** Confirmation form for voiding one ledger entry; the reason is required. */
export function VoidPaymentSheet({
  payment,
  onClose,
  onSubmit,
}: VoidPaymentSheetProps) {
  const { locale, t } = useI18n();
  const [reason, setReason] = useState("");
  const [phase, dispatch] = useReducer(reduceSubmit, IDLE_PHASE);
  // Read synchronously so a second click in the same tick cannot send twice.
  const phaseRef = useRef<SubmitPhase>(IDLE_PHASE);
  const error = phase.kind === "failed" ? phase.error : null;

  const send = useCallback((event: SubmitEvent) => {
    phaseRef.current = reduceSubmit(phaseRef.current, event);
    dispatch(event);
  }, []);

  const trimmed = reason.trim();
  const valid = trimmed.length >= MIN_REASON_LENGTH;
  const canSubmit = valid && canSubmitPhase(phase);

  // Closing is refused while a request is in flight, so its outcome always
  // lands on a sheet the operator can still see.
  function requestClose() {
    if (canClose(phaseRef.current)) onClose();
  }

  async function handleSubmit() {
    if (!canSubmit || !canSubmitPhase(phaseRef.current)) return;
    send({ type: "submit" });
    try {
      await onSubmit(trimmed);
      send({ type: "succeeded" });
      onClose();
    } catch (failure) {
      send({ type: "failed", error: t(voidErrorKeys[apiErrorKind(failure)]) });
    }
  }

  return (
    <ResponsiveSheet
      variant="full"
      title={t("voidPaymentTitle")}
      subtitle={t("voidPaymentSubtitle")}
      onClose={requestClose}
      footer={
        <>
          <Button
            type="button"
            variant="secondary"
            disabled={!canClose(phase)}
            onClick={requestClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            disabled={!canSubmit}
            aria-busy={phase.kind === "submitting" || undefined}
            onClick={handleSubmit}
            className="bg-destructive text-white hover:bg-destructive-hover"
          >
            {phase.kind === "submitting" && (
              <LoadingSpinner size="sm" tone="inverse" />
            )}
            <span>{t("voidPayment")}</span>
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        <div className="flex items-center justify-between gap-3 rounded-lg border border-border bg-muted/30 p-2.5">
          <span className="text-[11px] text-muted-foreground tabular-nums">
            {formatExpenseDate(payment.paidAt, locale)}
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
          <Textarea
            id="void-payment-reason"
            rows={3}
            value={reason}
            onChange={(event) => {
              setReason(event.target.value);
              send({ type: "edited" });
            }}
            placeholder={t("voidReasonPlaceholder")}
            aria-invalid={!valid && reason !== "" ? true : undefined}
            aria-required="true"
            aria-describedby="void-payment-reason-hint"
            className="w-full p-2.5 text-xs sm:text-sm rounded-lg border border-border bg-card text-foreground focus:outline-none focus:border-primary resize-none"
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
    </ResponsiveSheet>
  );
}
