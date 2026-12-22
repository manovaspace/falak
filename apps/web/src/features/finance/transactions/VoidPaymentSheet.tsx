"use client";

import { Button, Field, FieldMessage } from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import { useCallback, useReducer, useRef, useState } from "react";
import { LoadingSpinner } from "../../../components/loading/LoadingSpinner";
import { PriceValue } from "../../../components/PriceValue";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import type { TransactionPayment } from "../../../lib/store";
import {
  canClose,
  canSubmit as canSubmitPhase,
  reduceSubmit,
  type SubmitEvent,
  type SubmitPhase,
} from "../../../lib/submit-phase";
import { formatTransactionDate } from "../../../lib/transaction-payments";
import { apiErrorKind } from "../../../shared/errors";

export type VoidPaymentSheetProps = {
  payment: TransactionPayment;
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
            variant="destructive"
            disabled={!canSubmit}
            aria-busy={phase.kind === "submitting" || undefined}
            onClick={handleSubmit}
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
          <span className="text-xs text-muted-foreground tabular-nums">
            {formatTransactionDate(payment.paidAt, locale)}
          </span>
          <span className="text-sm font-bold tabular-nums text-foreground">
            <PriceValue amount={payment.amount} locale={locale} />{" "}
            <span className="text-xs font-normal text-muted-foreground">
              {t("toman")}
            </span>
          </span>
        </div>

        <Field
          label={t("voidReason")}
          htmlFor="void-payment-reason"
          required
          hint={t("voidReasonTooShort")}
        >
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
          />
        </Field>

        {error && <FieldMessage variant="error">{error}</FieldMessage>}
      </div>
    </ResponsiveSheet>
  );
}
