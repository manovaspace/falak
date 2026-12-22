"use client";

import { AmountInput, Button, Field, FieldMessage } from "@manovaspace/ui";
import type { Dispatch, SetStateAction } from "react";
import { PriceValue } from "../../../components/PriceValue";
import { useI18n } from "../../../lib/i18n";
import type { Transaction } from "../../../lib/store";
import type { SubmitEvent } from "../../../lib/submit-phase";

const PLUS_ONE_MILLION = 1_000_000;

export type PaymentAmountFieldProps = {
  transaction: Transaction;
  amount: string;
  setAmount: Dispatch<SetStateAction<string>>;
  value: number;
  exceeds: boolean;
  empty: boolean;
  touched: boolean;
  setTouched: Dispatch<SetStateAction<boolean>>;
  error: string | null;
  send: (event: SubmitEvent) => void;
  applyAmount: (next: number) => void;
  locked?: boolean;
};

/** Amount field with its quick-fill chips, the remaining hint and its messages. */
export function PaymentAmountField({
  transaction,
  amount,
  setAmount,
  value,
  exceeds,
  empty,
  touched,
  setTouched,
  error,
  send,
  applyAmount,
  locked = false,
}: PaymentAmountFieldProps) {
  const { locale, t, localizeDigits } = useI18n();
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

  return (
    <div className="flex flex-col gap-1.5">
      <Field label={t("paymentAmount")} htmlFor="payment-amount" required>
        <AmountInput
          id="payment-amount"
          mode="digits"
          value={amount}
          onValueChange={(next) => {
            setAmount(next);
            setTouched(true);
            send({ type: "edited" });
          }}
          unit={t("toman")}
          locale={locale === "fa" ? "fa-IR" : "en-US"}
          words={false}
          size="touch"
          placeholder={localizeDigits("0")}
          disabled={locked}
          aria-required="true"
          aria-invalid={exceeds || undefined}
          aria-describedby={amountDescribedBy}
        />
      </Field>
      {!locked && (
        <div className="flex flex-wrap items-center gap-1.5">
          <Button
            type="button"
            variant="secondary"
            size="touch"
            onClick={() => applyAmount(transaction.remaining)}
          >
            {t("paymentChipFull")}
          </Button>
          <Button
            type="button"
            variant="secondary"
            size="touch"
            onClick={() => applyAmount(transaction.remaining / 2)}
          >
            {t("paymentChipHalf")}
          </Button>
          <Button
            type="button"
            variant="secondary"
            size="touch"
            onClick={() => applyAmount(value + PLUS_ONE_MILLION)}
          >
            {t("paymentChipPlusMillion")}
          </Button>
        </div>
      )}
      <p className="m-0 flex items-center justify-between gap-2 text-xs text-muted-foreground">
        <span>{t("paymentRemainingHint")}</span>
        <span className="font-semibold tabular-nums text-foreground">
          <PriceValue amount={transaction.remaining} locale={locale} />{" "}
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
  );
}
