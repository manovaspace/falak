"use client";

import { apiErrorCode } from "@falak/core";
import { Button, cn, FieldMessage, Label } from "@manovaspace/ui";
import { useCallback, useEffect, useReducer, useRef, useState } from "react";
import type { PaymentInput } from "../lib/data/receipts";
import { getTodayDateString } from "../lib/date-filter";
import { apiErrorKind } from "../lib/errors";
import { useI18n } from "../lib/i18n";
import { paymentMethodLabelKeys } from "../lib/receipt-payments";
import type { PaymentMethod, Receipt } from "../lib/store";
import {
  canClose,
  canSubmit as canSubmitPhase,
  reduceSubmit,
  type SubmitEvent,
  type SubmitPhase,
} from "../lib/submit-phase";
import { LoadingSpinner } from "./loading/LoadingSpinner";
import { PriceInput } from "./PriceInput";
import { PriceValue } from "./PriceValue";
import ResponsiveSheet from "./Sheet";

const METHODS: PaymentMethod[] = [
  "cash",
  "card",
  "transfer",
  "cheque",
  "other",
];

const IDLE_PHASE: SubmitPhase = { kind: "idle" };

const PLUS_ONE_MILLION = 1_000_000;

const paymentErrorKeys = {
  conflict: "paymentConflict",
  invalid: "paymentInvalid",
  failed: "paymentFailed",
} as const;

export type PaymentSheetProps = {
  receipt: Receipt;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  /** Records the payment; a rejected promise keeps the sheet open with its message. */
  onSubmit: (input: PaymentInput) => Promise<void>;
};

const pillClass = (selected: boolean) =>
  cn(
    "px-2 py-0.5 rounded-md text-[11px] font-medium transition-all cursor-pointer",
    selected
      ? "bg-primary text-primary-foreground font-semibold shadow-xs"
      : "bg-muted/70 hover:bg-muted text-muted-foreground hover:text-foreground",
  );

/** Bottom sheet that records one payment against a receipt. */
export function PaymentSheet({
  receipt,
  open,
  onOpenChange,
  onSubmit,
}: PaymentSheetProps) {
  const { locale, t, localizeDigits } = useI18n();
  const [amount, setAmount] = useState("");
  const [paidAt, setPaidAt] = useState(() => getTodayDateString());
  const [method, setMethod] = useState<PaymentMethod>("cash");
  const [reference, setReference] = useState("");
  const [note, setNote] = useState("");
  const [touched, setTouched] = useState(false);
  const [phase, dispatch] = useReducer(reduceSubmit, IDLE_PHASE);
  // Read synchronously: state is a render late, so a second click in the same
  // tick would otherwise still see the sheet as idle and send a second payment.
  const phaseRef = useRef<SubmitPhase>(IDLE_PHASE);
  // One key per opening. A retry after a failure reuses it; a reopen after a
  // success or a dismissal gets a new one; a request in flight keeps its key.
  const idempotencyKey = useRef("");
  const wasOpen = useRef(false);

  const send = useCallback((event: SubmitEvent) => {
    phaseRef.current = reduceSubmit(phaseRef.current, event);
    dispatch(event);
  }, []);

  useEffect(() => {
    if (!open) {
      wasOpen.current = false;
      return;
    }
    if (wasOpen.current) return;
    wasOpen.current = true;
    send({ type: "reset" });
    // A reset is ignored while a request is in flight: keep the fields, the
    // phase and the key so the in-flight payment cannot be sent again.
    if (phaseRef.current.kind === "submitting") return;
    setAmount(
      receipt.remaining > 0 ? String(Math.round(receipt.remaining)) : "",
    );
    setPaidAt(getTodayDateString());
    setMethod("cash");
    setReference("");
    setNote("");
    setTouched(false);
    idempotencyKey.current = crypto.randomUUID();
  }, [open, receipt.remaining, send]);

  const error = phase.kind === "failed" ? phase.error : null;
  const value = Number(amount || "0");
  const exceeds = value > receipt.remaining;
  const empty = value <= 0;
  const canSubmit =
    canSubmitPhase(phase) &&
    !empty &&
    !exceeds &&
    Boolean(paidAt) &&
    receipt.remaining > 0;
  // The messages below the amount describe the field while they are shown.
  const amountErrorId = "payment-amount-error";
  const amountRequiredId = "payment-amount-required";
  const amountDescribedBy =
    [
      exceeds ? amountErrorId : null,
      touched && empty && !exceeds ? amountRequiredId : null,
    ]
      .filter(Boolean)
      .join(" ") || undefined;

  function applyAmount(next: number) {
    const bounded = Math.min(receipt.remaining, Math.max(0, Math.round(next)));
    setAmount(bounded > 0 ? String(bounded) : "");
    setTouched(true);
    send({ type: "edited" });
  }

  // Closing is refused while a request is in flight, so its outcome always
  // lands on a sheet the operator can still see.
  function requestClose() {
    if (canClose(phaseRef.current)) onOpenChange(false);
  }

  async function handleSubmit() {
    if (!canSubmit || !canSubmitPhase(phaseRef.current)) return;
    send({ type: "submit" });
    try {
      const trimmedReference = reference.trim();
      const trimmedNote = note.trim();
      await onSubmit({
        amount: value,
        // Noon UTC keeps the picked calendar day stable in the API timestamp.
        paidAt: new Date(`${paidAt}T12:00:00.000Z`).toISOString(),
        method,
        ...(trimmedReference ? { reference: trimmedReference } : {}),
        ...(trimmedNote ? { note: trimmedNote } : {}),
        idempotencyKey: idempotencyKey.current,
      });
      send({ type: "succeeded" });
      onOpenChange(false);
    } catch (failure) {
      // A 409 keeps the sheet open so the operator can lower the amount.
      const exceedsRemaining =
        apiErrorCode(failure) === "payment_exceeds_remaining";
      send({
        type: "failed",
        error: t(
          exceedsRemaining
            ? "paymentExceedsRemaining"
            : paymentErrorKeys[apiErrorKind(failure)],
        ),
      });
    }
  }

  return (
    <ResponsiveSheet
      variant="full"
      title={t("paymentSheetTitle")}
      subtitle={t("paymentSheetSubtitle")}
      open={open}
      onClose={requestClose}
      footer={
        <>
          <Button
            type="button"
            variant="secondary"
            className="flex-1"
            disabled={!canClose(phase)}
            onClick={requestClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            className="flex-[2]"
            disabled={!canSubmit}
            aria-busy={phase.kind === "submitting" || undefined}
            onClick={handleSubmit}
          >
            {phase.kind === "submitting" && (
              <LoadingSpinner size="sm" tone="inverse" />
            )}
            <span>
              {value > 0 ? (
                <>
                  {t("submitPayment")}{" "}
                  <PriceValue amount={value} locale={locale} /> {t("toman")}
                </>
              ) : (
                t("submitPayment")
              )}
            </span>
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="payment-amount">{t("paymentAmount")}</Label>
          <PriceInput
            id="payment-amount"
            value={amount}
            onValueChange={(next) => {
              setAmount(next);
              setTouched(true);
              send({ type: "edited" });
            }}
            unitLabel={t("toman")}
            locale={locale}
            placeholder={localizeDigits("0")}
            aria-invalid={exceeds || undefined}
            aria-describedby={amountDescribedBy}
            className="h-10 text-xs sm:text-sm rounded-lg border-border bg-card text-foreground font-semibold"
          />
          <div className="flex flex-wrap items-center gap-1.5">
            <button
              type="button"
              className={pillClass(false)}
              onClick={() => applyAmount(receipt.remaining)}
            >
              {t("paymentChipFull")}
            </button>
            <button
              type="button"
              className={pillClass(false)}
              onClick={() => applyAmount(receipt.remaining / 2)}
            >
              {t("paymentChipHalf")}
            </button>
            <button
              type="button"
              className={pillClass(false)}
              onClick={() => applyAmount(value + PLUS_ONE_MILLION)}
            >
              {t("paymentChipPlusMillion")}
            </button>
          </div>
          <p className="m-0 flex items-center justify-between gap-2 text-[11px] text-muted-foreground">
            <span>{t("paymentRemainingHint")}</span>
            <span className="font-semibold tabular-nums text-foreground">
              <PriceValue amount={receipt.remaining} locale={locale} />{" "}
              {t("toman")}
            </span>
          </p>
          {exceeds && (
            <FieldMessage variant="error" id={amountErrorId}>
              {t("paymentExceedsRemaining")}
            </FieldMessage>
          )}
          {touched && empty && !exceeds && (
            <FieldMessage variant="warning" id={amountRequiredId}>
              {t("paymentAmountRequired")}
            </FieldMessage>
          )}
          {error && <FieldMessage variant="error">{error}</FieldMessage>}
        </div>

        <div className="flex flex-col gap-1.5">
          <Label htmlFor="payment-date">{t("paymentDate")}</Label>
          <input
            id="payment-date"
            type="date"
            value={paidAt}
            onChange={(event) => setPaidAt(event.target.value)}
            className="h-10 px-3 text-xs sm:text-sm rounded-lg border border-border bg-card text-foreground focus:outline-none focus:border-primary"
          />
        </div>

        <fieldset className="flex flex-col gap-1.5 border-0 p-0 m-0">
          <legend className="mb-1.5 p-0 text-xs font-semibold text-foreground">
            {t("paymentMethod")}
          </legend>
          <div className="flex flex-wrap items-center gap-1.5">
            {METHODS.map((option) => (
              <button
                key={option}
                type="button"
                aria-pressed={method === option}
                className={pillClass(method === option)}
                onClick={() => setMethod(option)}
              >
                {t(paymentMethodLabelKeys[option])}
              </button>
            ))}
          </div>
        </fieldset>

        <div className="flex flex-col gap-1.5">
          <Label htmlFor="payment-reference">{t("paymentReference")}</Label>
          <input
            id="payment-reference"
            type="text"
            value={reference}
            onChange={(event) => setReference(event.target.value)}
            placeholder={t("paymentReferencePlaceholder")}
            className="h-10 px-3 text-xs sm:text-sm rounded-lg border border-border bg-card text-foreground placeholder:text-muted-foreground focus:outline-none focus:border-primary"
          />
        </div>

        <div className="flex flex-col gap-1.5">
          <Label htmlFor="payment-note">{t("paymentNote")}</Label>
          <textarea
            id="payment-note"
            rows={2}
            value={note}
            onChange={(event) => setNote(event.target.value)}
            placeholder={t("paymentNotePlaceholder")}
            className="w-full p-2.5 text-xs sm:text-sm rounded-lg border border-border bg-card text-foreground placeholder:text-muted-foreground focus:outline-none focus:border-primary resize-none"
          />
        </div>
      </div>
    </ResponsiveSheet>
  );
}
