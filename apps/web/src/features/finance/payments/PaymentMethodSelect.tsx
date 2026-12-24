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

/** Shared payment-method dropdown used by transaction, wizard, and standalone payment sheets. */
export function PaymentMethodSelect<
  T extends ClosedPaymentMethod = ClosedPaymentMethod,
>({
  id,
  value,
  options,
  onChange,
}: {
  id: string;
  value: T;
  options?: readonly T[];
  onChange: (next: T) => void;
}) {
  const { t } = useI18n();
  const list: readonly ClosedPaymentMethod[] =
    options ?? GENERAL_PAYMENT_METHODS;
  return (
    <Field label={t("paymentMethod")} htmlFor={id}>
      <Select value={value} onValueChange={(next) => onChange(next as T)}>
        <SelectTrigger id={id} className="w-full">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {list.map((option) => (
            <SelectItem key={option} value={option}>
              {t(paymentMethodLabelKeys[option])}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </Field>
  );
}
