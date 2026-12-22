"use client";

import type { ClosedPaymentMethod } from "@falak/core/api/generated";
import { Button, Field, Input } from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import type { Dispatch, SetStateAction } from "react";
import { useI18n } from "../../../lib/i18n";
import { GENERAL_PAYMENT_METHODS } from "../../../lib/payment-rules";
import { paymentMethodLabelKeys } from "../../../lib/transaction-payments";

export type PaymentMethodFieldsProps = {
  method: ClosedPaymentMethod;
  setMethod: Dispatch<SetStateAction<ClosedPaymentMethod>>;
  reference: string;
  setReference: Dispatch<SetStateAction<string>>;
  note: string;
  setNote: Dispatch<SetStateAction<string>>;
};

/** Payment method pills, then the reference and note fields. */
export function PaymentMethodFields({
  method,
  setMethod,
  reference,
  setReference,
  note,
  setNote,
}: PaymentMethodFieldsProps) {
  const { t } = useI18n();
  return (
    <>
      <fieldset className="flex flex-col gap-1.5 border-0 p-0 m-0">
        <legend className="mb-1.5 p-0 text-xs font-semibold text-foreground">
          {t("paymentMethod")}
        </legend>
        <div className="flex flex-wrap items-center gap-1.5">
          {GENERAL_PAYMENT_METHODS.map((option) => (
            <Button
              key={option}
              type="button"
              variant={method === option ? "default" : "secondary"}
              size="touch"
              aria-pressed={method === option}
              onClick={() => setMethod(option)}
            >
              {t(paymentMethodLabelKeys[option])}
            </Button>
          ))}
        </div>
      </fieldset>

      <Field label={t("paymentReference")} htmlFor="payment-reference">
        <Input
          id="payment-reference"
          type="text"
          size="touch"
          value={reference}
          onChange={(event) => setReference(event.target.value)}
          placeholder={t("paymentReferencePlaceholder")}
        />
      </Field>

      <Field label={t("paymentNote")} htmlFor="payment-note">
        <Textarea
          id="payment-note"
          rows={2}
          value={note}
          onChange={(event) => setNote(event.target.value)}
          placeholder={t("paymentNotePlaceholder")}
        />
      </Field>
    </>
  );
}
