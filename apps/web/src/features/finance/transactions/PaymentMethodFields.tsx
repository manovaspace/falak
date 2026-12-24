"use client";

import type { ClosedPaymentMethod } from "@falak/core/api/generated";
import { Field, Input } from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import type { Dispatch, SetStateAction } from "react";
import { useI18n } from "../../../lib/i18n";
import { PaymentMethodSelect } from "../payments/PaymentMethodSelect";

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
      <PaymentMethodSelect
        id="payment-method"
        value={method}
        onChange={setMethod}
      />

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
