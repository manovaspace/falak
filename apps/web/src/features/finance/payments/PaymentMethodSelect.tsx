"use client";

import type { ClosedPaymentMethod } from "@falak/core/api/generated";
import {
  Field,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useI18n } from "../../../lib/i18n";
import { GENERAL_PAYMENT_METHODS } from "../../../lib/payment-rules";
import { paymentMethodLabelKeys } from "../../../lib/transaction-payments";

/** Shared payment-method dropdown used by both transaction and standalone payment sheets. */
export function PaymentMethodSelect({
  id,
  value,
  onChange,
}: {
  id: string;
  value: ClosedPaymentMethod;
  onChange: (next: ClosedPaymentMethod) => void;
}) {
  const { t } = useI18n();
  return (
    <Field label={t("paymentMethod")} htmlFor={id}>
      <Select
        value={value}
        onValueChange={(next) => onChange(next as ClosedPaymentMethod)}
      >
        <SelectTrigger id={id} className="w-full">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {GENERAL_PAYMENT_METHODS.map((option) => (
            <SelectItem key={option} value={option}>
              {t(paymentMethodLabelKeys[option])}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </Field>
  );
}
